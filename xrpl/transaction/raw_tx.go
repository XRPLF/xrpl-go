package transaction

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

type validatableTx interface {
	Validate() (bool, error)
}

// RawTransaction wraps an inner transaction within a Batch.
//
// Pass a concrete transaction pointer (for example *Payment, *OfferCreate, or
// *LoanSet) so Validate runs the inner Batch envelope and sponsorship rules
// together with that transaction type's own Validate method. FlatTransaction
// (and *BaseTx) are also accepted for pre-flattened or unmodeled transactions,
// in which case Validate runs the inner Batch envelope, Account, and sponsorship
// rules (plus BaseTx validation for *BaseTx) without concrete type-specific checks.
//
// The inner transaction Fee can be absent or the string "0". SigningPubKey
// must be present and empty. Signers and TxnSignature are forbidden on inner
// transactions. LastLedgerSequence is optional and, when present, must be a
// valid uint32.
//
// MarshalJSON encodes the inner transaction's flattened wire form so inner
// Batch invariants (such as an explicit empty SigningPubKey and zero Sequence
// for ticketed transactions) round-trip through JSON. UnmarshalJSON decodes
// non-null inner objects into a FlatTransaction, clears RawTransaction to nil
// when the field is missing or null, and leaves the receiver unchanged on
// top-level null.
type RawTransaction struct {
	RawTransaction FlattenableTx `json:"RawTransaction"`
}

// Inner returns the inner transaction's flattened field map while rejecting
// nil receivers, nil inners (including typed nils and pointers to nil maps),
// and nested Batch transactions before calling Flatten.
// For FlatTransaction inners, Inner returns the underlying map without copying,
// so mutating the returned map mutates the caller's map in place.
func (r *RawTransaction) Inner() (FlatTransaction, error) {
	if r == nil || isNilFlattenableTx(r.RawTransaction) {
		return nil, types.ErrBatchRawTransactionMissing
	}
	if r.RawTransaction.TxType() == BatchTx {
		return nil, types.ErrBatchNestedTransaction
	}

	flat := r.RawTransaction.Flatten()
	if flat == nil {
		return nil, types.ErrBatchRawTransactionMissing
	}
	if flat.TxType() == BatchTx {
		return nil, types.ErrBatchNestedTransaction
	}
	return flat, nil
}

// Flatten returns the flattened map representation of the RawTransaction.
// Missing or nested-Batch inners flatten to a nil "RawTransaction" entry so
// callers never panic or recurse infinitely.
func (r *RawTransaction) Flatten() map[string]any {
	flat, err := r.Inner()
	if err != nil {
		return map[string]any{
			"RawTransaction": nil,
		}
	}

	return map[string]any{
		"RawTransaction": map[string]any(flat),
	}
}

// MarshalJSON encodes the wrapper with the inner transaction's flattened wire
// form so inner Batch fields survive JSON round-trips. Nested Batch inners are
// rejected with types.ErrBatchNestedTransaction.
func (r RawTransaction) MarshalJSON() ([]byte, error) {
	flat, err := r.Inner()
	if err != nil {
		if errors.Is(err, types.ErrBatchRawTransactionMissing) {
			return []byte(`{"RawTransaction":null}`), nil
		}
		return nil, fmt.Errorf("marshal raw transaction: %w", err)
	}

	return json.Marshal(struct {
		RawTransaction map[string]any `json:"RawTransaction"`
	}{
		RawTransaction: map[string]any(flat),
	})
}

// UnmarshalJSON decodes a RawTransaction wrapper into a FlatTransaction inner.
func (r *RawTransaction) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var wrapper struct {
		RawTransaction FlatTransaction `json:"RawTransaction"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return fmt.Errorf("unmarshal raw transaction: %w", err)
	}
	// Avoid storing a typed-nil FlatTransaction inside the interface.
	if wrapper.RawTransaction == nil {
		r.RawTransaction = nil
		return nil
	}
	r.RawTransaction = wrapper.RawTransaction
	return nil
}

// Validate checks the RawTransaction wrapper, inner Batch envelope and
// sponsorship rules on the canonical flattened payload, and—when the inner
// implements Validate() (bool, error)—that transaction's own validation rules.
func (r *RawTransaction) Validate() (bool, error) {
	flat, err := r.Inner()
	if err != nil {
		return false, err
	}

	txType := r.RawTransaction.TxType()
	if txType == "" {
		return false, ErrInvalidTransactionType
	}
	if flat.TxType() != txType {
		return false, ErrInvalidTransactionType
	}

	if err := validateBatchInnerEnvelope(flat); err != nil {
		return false, err
	}

	validatable, isValidatable := r.RawTransaction.(validatableTx)
	var flatAccountZero bool
	if !isValidatable {
		account, _ := flat["Account"].(string)
		// Defer rejecting ACCOUNT_ZERO on pseudo-transactions until after
		// validateSponsorFields so sponsored pseudo-transactions still report
		// ErrPseudoTransactionSponsorship.
		accountID, _, err := validateAccountAddress(types.Address(account), IsPseudoTransactionType(txType))
		if err != nil {
			return false, fmt.Errorf("%w: %w", types.ErrBatchInnerTransactionInvalid, err)
		}
		flatAccountZero = addresscodec.IsZeroAccountID(accountID)
	}

	sponsor, err := sponsorFieldsFromRaw(flat, true)
	if err != nil {
		return false, err
	}
	if err := validateSponsorFields(sponsor); err != nil {
		return false, err
	}

	if base, ok := r.RawTransaction.(interface{ baseTxType() TxType }); ok {
		if stored := base.baseTxType(); stored != txType {
			return false, fmt.Errorf("%w: %w", types.ErrBatchInnerTransactionInvalid, ErrInvalidTransactionType)
		}
	}

	if isValidatable {
		valid, err := validatable.Validate()
		if err != nil {
			return false, fmt.Errorf("%w: %w", types.ErrBatchInnerTransactionInvalid, err)
		}
		if !valid {
			return false, types.ErrBatchInnerTransactionInvalid
		}
		// BaseTx.Validate permits ACCOUNT_ZERO for pseudo-transactions, which
		// are never valid inside a Batch.
		if IsPseudoTransactionType(txType) {
			account, _ := flat["Account"].(string)
			if _, _, err := validateAccountAddress(types.Address(account), false); err != nil {
				return false, fmt.Errorf("%w: %w", types.ErrBatchInnerTransactionInvalid, err)
			}
		}
	} else if flatAccountZero {
		return false, fmt.Errorf("%w: %w", types.ErrBatchInnerTransactionInvalid, ErrAccountZero)
	}

	return true, nil
}

func validateBatchInnerEnvelope(rawTx FlatTransaction) error {
	if flags, ok := typecheck.ToUint32(rawTx["Flags"]); !ok || !flag.Contains(flags, types.TfInnerBatchTxn) {
		return types.ErrBatchMissingInnerFlag
	}

	if feeField, exists := rawTx["Fee"]; exists {
		if feeStr, ok := feeField.(string); !ok || feeStr != "0" {
			return fmt.Errorf("%w: Fee must be \"0\"", types.ErrBatchInnerTransactionInvalid)
		}
	}

	// SigningPubKey must be explicitly present and empty for inner transactions.
	// An absent key yields nil, which fails the string assertion.
	if signingPubKey, ok := rawTx["SigningPubKey"].(string); !ok || signingPubKey != "" {
		return fmt.Errorf("%w: SigningPubKey must be an empty string", types.ErrBatchInnerTransactionInvalid)
	}

	// LastLedgerSequence is optional on inner transactions, matching xrpld.
	if lastLedgerSequence, exists := rawTx["LastLedgerSequence"]; exists {
		if _, ok := typecheck.ToUint32(lastLedgerSequence); !ok {
			return fmt.Errorf("%w: LastLedgerSequence must be a uint32", types.ErrBatchInnerTransactionInvalid)
		}
	}
	if _, exists := rawTx["Signers"]; exists {
		return fmt.Errorf("%w: Signers is not allowed", types.ErrBatchInnerTransactionInvalid)
	}
	if _, exists := rawTx["TxnSignature"]; exists {
		return fmt.Errorf("%w: TxnSignature is not allowed", types.ErrBatchInnerTransactionInvalid)
	}

	return nil
}

func isNilFlattenableTx(tx FlattenableTx) bool {
	if tx == nil {
		return true
	}
	v := reflect.ValueOf(tx)
	switch v.Kind() { //nolint:exhaustive // Only nillable reflect kinds can hold a nil value.
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
