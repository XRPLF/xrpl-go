package client

import (
	"fmt"
	"maps"
	"reflect"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	binarycodectypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/internal/txtype"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	minBatchTransactionCount = 2
	maxBatchTransactionCount = 8
)

// SignedTransactionForm identifies the structurally valid signing form of a
// transaction. These forms do not establish cryptographic validity. rippled is
// authoritative for signature verification.
type SignedTransactionForm uint8

const (
	// UnsignedTransaction has no signing fields.
	UnsignedTransaction SignedTransactionForm = iota
	// SingleSignedTransaction has a nonempty SigningPubKey and TxnSignature.
	SingleSignedTransaction
	// MultiSignedTransaction has a nonempty, structurally complete Signers array.
	MultiSignedTransaction
	// InnerBatchTransaction is intentionally unsigned and has an empty SigningPubKey.
	InnerBatchTransaction
)

const maxBatchNestingDepth = 10

func isBatchTransactionType(value any) bool {
	txType, ok := definitions.Get().TransactionTypeName(value)
	return ok && txType == transaction.BatchTx.String()
}

// RejectPseudoTransaction returns ErrPseudoTransactionNotSubmittable when tx is
// a consensus-generated pseudo-transaction (by name or numeric transaction type code)
// or a Batch carrying a pseudo-transaction inner transaction (including nested Batches).
// For Batch transactions, malformed RawTransactions wrappers and Batch nesting beyond
// the inspection depth limit are also rejected locally in index order so a bad wrapper
// or over-nested Batch never suppresses earlier pseudo-transaction checks or triggers
// network I/O.
func RejectPseudoTransaction(tx map[string]any) error {
	return rejectPseudoTransaction(tx, "", 0)
}

func rejectPseudoTransaction(tx map[string]any, prefix string, depth int) error {
	if name, ok := txtype.PseudoName(tx["TransactionType"]); ok {
		if prefix != "" {
			return fmt.Errorf("%s: %w: %s", prefix, ErrPseudoTransactionNotSubmittable, name)
		}
		return fmt.Errorf("%w: %s", ErrPseudoTransactionNotSubmittable, name)
	}
	if !isBatchTransactionType(tx["TransactionType"]) {
		return nil
	}
	if tx["RawTransactions"] == nil {
		return nil
	}
	if depth >= maxBatchNestingDepth {
		return fmt.Errorf("%s: %w", prefix, binarycodectypes.ErrMaxNestingDepth)
	}
	var callbackErr error
	walkErr := walkRawTransactionObjects(tx["RawTransactions"], func(i int, inner map[string]any) error {
		childPrefix := fmt.Sprintf("RawTransactions[%d]", i)
		if prefix != "" {
			childPrefix = fmt.Sprintf("%s.%s", prefix, childPrefix)
		}
		callbackErr = rejectPseudoTransaction(inner, childPrefix, depth+1)
		return callbackErr
	})
	if walkErr != nil && callbackErr == nil && prefix != "" {
		return fmt.Errorf("%s: %w", prefix, walkErr)
	}
	return walkErr
}

// InspectSubmittableTransaction runs the shared local preflight for decoded
// transaction blobs before submission: it rejects consensus-generated
// pseudo-transactions (including inside Batch inner transactions), inspects
// top-level signing structure, and validates Batch inner transaction forms.
func InspectSubmittableTransaction(tx map[string]any) (SignedTransactionForm, error) {
	if err := RejectPseudoTransaction(tx); err != nil {
		return UnsignedTransaction, err
	}
	signingType, err := InspectSignedTransaction(tx, false)
	if err != nil {
		return UnsignedTransaction, err
	}
	if err := InspectSignedBatchInners(tx); err != nil {
		return UnsignedTransaction, err
	}
	return signingType, nil
}

// InspectSignedTransaction returns the transaction's structural signing form.
// It checks field presence, types, and nonempty values only. rippled remains
// authoritative for whether signatures are cryptographically valid.
//
// When allowInnerBatch is true, a transaction carrying tfInnerBatchTxn is valid
// only when SigningPubKey is explicitly empty and TxnSignature and Signers are
// absent. Inner Batch transactions must never be submitted independently.
func InspectSignedTransaction(tx map[string]any, allowInnerBatch bool) (SignedTransactionForm, error) {
	pubKeyValue, hasPubKey := tx["SigningPubKey"]
	signatureValue, hasSignature := tx["TxnSignature"]
	signersValue, hasSigners := tx["Signers"]

	if IsInnerBatchTransaction(tx) {
		if !allowInnerBatch {
			return UnsignedTransaction, invalidSignedForm("inner Batch transactions cannot be submitted independently")
		}
		pubKey, ok := pubKeyValue.(string)
		if !ok || pubKey != "" || hasSignature || hasSigners {
			return UnsignedTransaction, invalidSignedForm("inner Batch transactions require an empty SigningPubKey and no TxnSignature or Signers")
		}
		return InnerBatchTransaction, nil
	}

	if hasSigners {
		if hasSignature {
			return UnsignedTransaction, invalidSignedForm("TxnSignature and Signers cannot be mixed")
		}
		pubKey, ok := pubKeyValue.(string)
		if !hasPubKey || !ok || pubKey != "" {
			return UnsignedTransaction, invalidSignedForm("a multisigned transaction's top-level SigningPubKey must be present and empty")
		}
		if err := validateSigners(signersValue); err != nil {
			return UnsignedTransaction, err
		}
		return MultiSignedTransaction, nil
	}

	if !hasPubKey && !hasSignature {
		return UnsignedTransaction, nil
	}

	pubKey, pubKeyOK := pubKeyValue.(string)
	signature, signatureOK := signatureValue.(string)
	if !pubKeyOK || pubKey == "" || !signatureOK || signature == "" {
		return UnsignedTransaction, invalidSignedForm("single-signing requires nonempty SigningPubKey and TxnSignature strings")
	}

	return SingleSignedTransaction, nil
}

// InspectSignedBatchInners requires every inner transaction of a signed outer
// Batch to use the canonical inner Batch form. A valid outer signature must not
// let a malformed inner transaction (a non-empty TxnSignature/Signers, or a
// missing tfInnerBatchTxn/SigningPubKey) reach the network. Callers apply this
// to a decoded signed blob, after the inner transactions carry their final
// wire fields.
func InspectSignedBatchInners(tx map[string]any) error {
	if !isBatchTransactionType(tx["TransactionType"]) {
		return nil
	}
	if tx["RawTransactions"] == nil {
		return fmt.Errorf("%w: got 0", ErrBatchRawTransactionsCount)
	}
	inners, err := rawTransactionObjects(tx["RawTransactions"])
	if err != nil {
		return err
	}
	if len(inners) < minBatchTransactionCount || len(inners) > maxBatchTransactionCount {
		return fmt.Errorf("%w: got %d", ErrBatchRawTransactionsCount, len(inners))
	}
	for i, inner := range inners {
		if err := RejectPseudoTransaction(inner); err != nil {
			return err
		}
		if err := checkBatchInnerNotNested(i, inner); err != nil {
			return err
		}
		signingType, err := InspectSignedTransaction(inner, true)
		if err != nil {
			return err
		}
		if signingType != InnerBatchTransaction {
			return invalidSignedForm("Batch inner transactions must use the inner Batch form")
		}
	}
	return nil
}

func checkBatchInnerNotNested(index int, inner map[string]any) error {
	if transaction.FlatTransaction(inner).TxType() == transaction.BatchTx {
		return fmt.Errorf("RawTransactions[%d]: %w", index, types.ErrBatchNestedTransaction)
	}
	return nil
}

// walkRawTransactionObjects validates each wrapper in a Batch RawTransactions array
// (accepting both []map[string]any and []any and rejecting nil wrappers or inner maps)
// and invokes fn in index order.
func walkRawTransactionObjects(value any, fn func(index int, inner map[string]any) error) error {
	var wrappers []any
	switch typed := value.(type) {
	case []map[string]any:
		wrappers = make([]any, len(typed))
		for i := range typed {
			wrappers[i] = typed[i]
		}
	case []any:
		wrappers = typed
	default:
		return ErrRawTransactionsFieldIsNotAnArray
	}

	for i, wrapper := range wrappers {
		wrapperMap, ok := wrapper.(map[string]any)
		if !ok || wrapperMap == nil {
			return fmt.Errorf("RawTransactions[%d]: %w", i, ErrRawTransactionFieldIsNotAnObject)
		}
		inner, ok := wrapperMap["RawTransaction"].(map[string]any)
		if !ok || inner == nil {
			return fmt.Errorf("RawTransactions[%d]: %w", i, ErrRawTransactionFieldIsNotAnObject)
		}
		if err := fn(i, inner); err != nil {
			return err
		}
	}
	return nil
}

// rawTransactionObjects extracts the inner transaction maps from a Batch
// RawTransactions array, accepting both the flattened ([]map[string]any) and
// binary-decoded ([]any) representations.
func rawTransactionObjects(value any) ([]map[string]any, error) {
	var inners []map[string]any
	err := walkRawTransactionObjects(value, func(_ int, inner map[string]any) error {
		inners = append(inners, inner)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return inners, nil
}

// IsInnerBatchTransaction reports whether tx carries the TfInnerBatchTxn flag.
func IsInnerBatchTransaction(tx map[string]any) bool {
	flags, ok := typecheck.ToUint32(tx["Flags"])
	return ok && flag.Contains(flags, types.TfInnerBatchTxn)
}

func validateSigners(value any) error {
	signers, ok := signerEntries(value)
	if !ok || len(signers) == 0 {
		return invalidSignedForm("Signers must be a nonempty array")
	}

	for i, entry := range signers {
		wrapper, ok := entry.(map[string]any)
		if !ok {
			return invalidSignedForm(fmt.Sprintf("Signers[%d] must be an object", i))
		}
		signer, ok := wrapper["Signer"].(map[string]any)
		if !ok {
			return invalidSignedForm(fmt.Sprintf("Signers[%d].Signer must be an object", i))
		}
		for _, field := range []string{"Account", "SigningPubKey", "TxnSignature"} {
			value, ok := signer[field].(string)
			if !ok || value == "" {
				return invalidSignedForm(fmt.Sprintf("Signers[%d].Signer.%s must be a nonempty string", i, field))
			}
		}
	}

	return nil
}

func signerEntries(value any) ([]any, bool) {
	switch signers := value.(type) {
	case []any:
		return signers, true
	case []map[string]any:
		entries := make([]any, len(signers))
		for i := range signers {
			entries[i] = signers[i]
		}
		return entries, true
	default:
		return nil, false
	}
}

func invalidSignedForm(detail string) error {
	return fmt.Errorf("%w: %s", ErrInvalidSignedTransaction, detail)
}

// PrepareBatchRawTransactions validates the stateless rules of a Batch's
// RawTransactions array and normalizes inner Payment DeliverMax aliases in
// place on the caller's working copy. It is a no-op for non-Batch transactions.
func PrepareBatchRawTransactions(tx map[string]any) error {
	if !isBatchTransactionType(tx["TransactionType"]) {
		return nil
	}
	if err := RejectPseudoTransaction(tx); err != nil {
		return err
	}
	_, err := prepareBatchRawTransactions(tx["RawTransactions"])
	return err
}

func prepareBatchRawTransactions(rawValue any) ([]map[string]any, error) {
	rawInners, err := rawTransactionObjects(rawValue)
	if err != nil {
		return nil, err
	}
	if len(rawInners) < minBatchTransactionCount || len(rawInners) > maxBatchTransactionCount {
		return nil, fmt.Errorf("%w: got %d", ErrBatchRawTransactionsCount, len(rawInners))
	}

	for i, inner := range rawInners {
		innerFlat := transaction.FlatTransaction(inner)
		if err := innerFlat.RequireTransactionType(); err != nil {
			return nil, fmt.Errorf("RawTransactions[%d]: %w", i, err)
		}
		if err := checkBatchInnerNotNested(i, inner); err != nil {
			return nil, err
		}
		if !IsInnerBatchTransaction(inner) {
			return nil, fmt.Errorf("RawTransactions[%d]: %w", i, types.ErrBatchMissingInnerFlag)
		}
		if _, ok := typecheck.ToString(inner["Account"]); !ok {
			return nil, fmt.Errorf("RawTransactions[%d]: %w", i, ErrAccountFieldIsNotAString)
		}
		if fee, exists := inner["Fee"]; exists {
			fee, ok := fee.(string)
			if !ok || fee != "0" {
				return nil, fmt.Errorf("RawTransactions[%d]: %w", i, types.ErrBatchInnerTransactionInvalid)
			}
		}
		if signingPubKey, exists := inner["SigningPubKey"]; exists {
			signingPubKey, ok := signingPubKey.(string)
			if !ok || signingPubKey != "" {
				return nil, fmt.Errorf("RawTransactions[%d]: %w", i, ErrSigningPubKeyFieldMustBeEmpty)
			}
		}
		if lastLedgerSequence, exists := inner["LastLedgerSequence"]; exists {
			if _, ok := typecheck.ToUint32(lastLedgerSequence); !ok {
				return nil, fmt.Errorf("RawTransactions[%d] LastLedgerSequence: %w", i, types.ErrBatchInnerTransactionInvalid)
			}
		}
		if _, exists := inner["TxnSignature"]; exists {
			return nil, fmt.Errorf("RawTransactions[%d]: %w", i, ErrTxnSignatureFieldMustBeEmpty)
		}
		if _, exists := inner["Signers"]; exists {
			return nil, fmt.Errorf("RawTransactions[%d]: %w", i, ErrSignersFieldMustBeEmpty)
		}
		if err := NormalizePaymentDeliverMax(inner); err != nil {
			return nil, fmt.Errorf("RawTransactions[%d]: %w", i, err)
		}
	}

	return rawInners, nil
}

// AutofillBatchRawTransactions validates and fills the transport-independent
// fields of flattened Batch inner transactions. fetchAccountSequence supplies
// only the client-specific account_info request.
func AutofillBatchRawTransactions(
	tx map[string]any,
	fetchAccountSequence func(string) (uint32, error),
) error {
	if err := RejectPseudoTransaction(tx); err != nil {
		return err
	}
	rawInners, err := prepareBatchRawTransactions(tx["RawTransactions"])
	if err != nil {
		return err
	}

	outerAccount, _ := typecheck.ToString(tx["Account"])
	accountSequences := make(map[string]uint32, len(rawInners))
	for _, inner := range rawInners {
		if _, exists := inner["Fee"]; !exists {
			inner["Fee"] = "0"
		}
		if _, exists := inner["SigningPubKey"]; !exists {
			inner["SigningPubKey"] = ""
		}
		if inner["Sequence"] != nil || inner["TicketSequence"] != nil {
			continue
		}

		account, _ := typecheck.ToString(inner["Account"])
		sequence, cached := accountSequences[account]
		if !cached {
			var err error
			sequence, err = fetchAccountSequence(account)
			if err != nil {
				return err
			}
			if outerAccount != "" && account == outerAccount && tx["TicketSequence"] == nil {
				sequence++
			}
		}
		inner["Sequence"] = sequence
		accountSequences[account] = sequence + 1
	}

	return nil
}

// DecodeTransactionBlob decodes a transaction blob and converts malformed
// codec panics into ordinary errors at public client/hash boundaries.
func DecodeTransactionBlob(txBlob string) (map[string]any, error) {
	return decodeTransactionBlob(txBlob, binarycodec.Decode)
}

func decodeTransactionBlob(
	txBlob string,
	decode func(string) (map[string]any, error),
) (tx map[string]any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			tx = nil
			if recoveredErr, ok := recovered.(error); ok {
				err = fmt.Errorf("%w: %w", errDecodeTransactionBlob, recoveredErr)
				return
			}
			err = fmt.Errorf("%w: %v", errDecodeTransactionBlob, recovered)
		}
	}()
	return decode(txBlob)
}

// CloneTransaction recursively copies the map and JSON-like nested maps/slices
// used by flattened transactions so autofill and submission can safely mutate a
// working value without changing caller-owned data.
func CloneTransaction(tx map[string]any) map[string]any {
	if tx == nil {
		return nil
	}
	cloned := make(map[string]any, len(tx))
	for key, value := range tx {
		cloned[key] = cloneTransactionValue(value)
	}
	return cloned
}

// ReplaceTransactionContents publishes a completed working copy only after validation
// succeeds while preserving the destination map identity for existing caller aliases.
func ReplaceTransactionContents(destination, source map[string]any) {
	clear(destination)
	maps.Copy(destination, source)
}

func cloneTransactionValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return CloneTransaction(typed)
	case []any:
		cloned := make([]any, len(typed))
		for i := range typed {
			cloned[i] = cloneTransactionValue(typed[i])
		}
		return cloned
	case []string:
		cloned := make([]string, len(typed))
		copy(cloned, typed)
		return cloned
	case [][]any:
		cloned := make([][]any, len(typed))
		for i := range typed {
			cloned[i] = cloneTransactionValue(typed[i]).([]any)
		}
		return cloned
	case []map[string]any:
		cloned := make([]map[string]any, len(typed))
		for i := range typed {
			cloned[i] = CloneTransaction(typed[i])
		}
		return cloned
	default:
		return value
	}
}

// NormalizePaymentDeliverMax converts the API v2 Payment alias DeliverMax to
// the wire-compatible Amount field and removes DeliverMax when tx represents a
// Payment transaction (in string form or any numeric zero form accepted for
// TransactionType by binary-codec's UInt16 encoder). It is a no-op for
// non-Payment transactions and returns ErrAmountAndDeliverMaxMustBeIdentical
// without mutating tx when Amount and DeliverMax have different values.
func NormalizePaymentDeliverMax(tx map[string]any) error {
	if !isPaymentTransaction(tx) {
		return nil
	}
	deliverMax, present := tx["DeliverMax"]
	if !present {
		return nil
	}
	if amount, hasAmount := tx["Amount"]; hasAmount {
		if !reflect.DeepEqual(amount, deliverMax) {
			return ErrAmountAndDeliverMaxMustBeIdentical
		}
	} else {
		tx["Amount"] = deliverMax
	}
	delete(tx, "DeliverMax")
	return nil
}

// isPaymentTransaction reports whether tx represents a Payment transaction in
// either string form ("Payment", including named string types) or any numeric
// zero form accepted for TransactionType by binary-codec's UInt16 encoder.
func isPaymentTransaction(tx map[string]any) bool {
	txType, ok := definitions.Get().TransactionTypeName(tx["TransactionType"])
	return ok && txType == "Payment"
}

// SubmissionFailHard forces fail_hard for AccountDelete, as recommended by
// XRPL guidance to reduce the risk of paying its high transaction cost on failure.
func SubmissionFailHard(tx map[string]any, requested bool) bool {
	txType, _ := definitions.Get().TransactionTypeName(tx["TransactionType"])
	return requested || txType == "AccountDelete"
}
