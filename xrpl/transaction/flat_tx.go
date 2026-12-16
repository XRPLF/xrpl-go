package transaction

import (
	"encoding/json"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

var _ FlattenableTx = FlatTransaction(nil)

// FlatTransaction is a flattened transaction represented as a map from field names to any values.
// It satisfies the Tx and FlattenableTx interfaces for generic transaction handling.
type FlatTransaction map[string]any

// Flatten returns the flattened transaction map itself without copying.
// Mutating the returned map mutates the receiver.
func (f FlatTransaction) Flatten() FlatTransaction {
	return f
}

// NormalizeFlags defaults a missing Flags field to uint32(0). When Flags is
// present it is coerced to a uint32 from any integer or whole-number floating
// point representation (including json.Number), provided the exact value fits
// in the [0, 4294967295] range. ErrInvalidFlagsValue is returned otherwise.
//
// TODO: Add support for converting named boolean flag maps (e.g.
// {"tfPartialPayment": true}) into a numeric bitmask for transactions that
// carry tf flags (AccountSet, AMMClawback, AMMDeposit, AMMWithdraw, Batch,
// LoanManage, LoanPay, LoanSet, MPTokenAuthorize, MPTokenIssuanceCreate,
// MPTokenIssuanceSet, NFTokenCreateOffer, NFTokenMint, OfferCreate, Payment,
// PaymentChannelClaim, TrustSet, VaultCreate).
func (f FlatTransaction) NormalizeFlags() error {
	raw, present := f["Flags"]
	if !present {
		f["Flags"] = uint32(0)
		return nil
	}
	flags, ok := typecheck.ToUint32(raw)
	if !ok {
		return ErrInvalidFlagsValue
	}
	f["Flags"] = flags
	return nil
}

// RequireTransactionType returns ErrTransactionTypeMissing when the
// flattened transaction has no valid TransactionType set (either a recognized
// transaction type name or its numeric code in definitions.json).
func (f FlatTransaction) RequireTransactionType() error {
	if f.TxType() == "" {
		return ErrTransactionTypeMissing
	}
	return nil
}

// TxType returns the canonical transaction type of the flattened transaction,
// resolving recognized transaction type names and numeric codes via definitions.
func (f FlatTransaction) TxType() TxType {
	txType, ok := definitions.Get().TransactionTypeName(f["TransactionType"])
	if !ok {
		return TxType("")
	}
	return TxType(txType)
}

// Sequence returns the sequence number of the flattened transaction.
func (f FlatTransaction) Sequence() uint32 {
	sequence, ok := f["Sequence"].(json.Number)
	if ok {
		sequenceInt, err := sequence.Float64()
		if err != nil {
			return 0
		}
		return uint32(sequenceInt)
	}

	// Handle float64 case (when JSON is parsed as float64 instead of json.Number)
	if sequenceFloat, ok := f["Sequence"].(float64); ok {
		return uint32(sequenceFloat)
	}

	// Handle uint32 case (direct integer)
	if sequenceInt, ok := f["Sequence"].(uint32); ok {
		return sequenceInt
	}

	// Handle int case
	if sequenceInt, ok := f["Sequence"].(int); ok {
		if sequenceInt >= 0 && sequenceInt <= int(^uint32(0)) {
			return uint32(sequenceInt)
		}
	}

	return 0
}
