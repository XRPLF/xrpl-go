package client

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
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
		if err := ValidateSigners(signersValue); err != nil {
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
// let a malformed inner transaction (a non-empty TxnSignature/Signers, forbidden
// nested CounterpartySignature/SponsorSignature fields, or a missing
// tfInnerBatchTxn/SigningPubKey) reach the network. Callers apply this to a
// decoded signed blob, after the inner transactions carry their final wire fields.
func InspectSignedBatchInners(tx map[string]any) error {
	txType, _ := definitions.Get().TransactionTypeName(tx["TransactionType"])
	if txType != "Batch" {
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
		if err := checkBatchInnerNotNested(i, inner); err != nil {
			return err
		}
		signingType, err := InspectSignedTransaction(inner, true)
		if err != nil {
			return fmt.Errorf("RawTransactions[%d]: %w", i, err)
		}
		if signingType != InnerBatchTransaction {
			return fmt.Errorf("RawTransactions[%d]: %w", i, invalidSignedForm("Batch inner transactions must use the inner Batch form"))
		}
		if err := inspectInnerRoleSignatures(inner); err != nil {
			return fmt.Errorf("RawTransactions[%d]: %w", i, err)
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

// InspectBatchInnerRoleSignatures rejects forbidden CounterpartySignature or
// SponsorSignature fields on inner Batch transactions before autofill, signing,
// or encoding runs on a flat transaction map.
func InspectBatchInnerRoleSignatures(tx map[string]any) error {
	txType, _ := definitions.Get().TransactionTypeName(tx["TransactionType"])
	if txType != "Batch" {
		return nil
	}
	rawVal, present := tx["RawTransactions"]
	if !present || rawVal == nil {
		return nil
	}
	inners, err := rawTransactionObjects(rawVal)
	if err != nil {
		return err
	}
	for i, inner := range inners {
		if err := inspectInnerRoleSignatures(inner); err != nil {
			return fmt.Errorf("RawTransactions[%d]: %w", i, err)
		}
	}
	return nil
}

func inspectInnerRoleSignatures(inner map[string]any) error {
	for _, field := range []string{"CounterpartySignature", "SponsorSignature"} {
		if err := inspectInnerRoleSignature(inner, field); err != nil {
			return err
		}
	}
	return nil
}

// inspectInnerRoleSignature mirrors Batch.cpp checkSignatureFields: an inner
// Batch role signature object may be absent, {}, or {"SigningPubKey": ""}, but
// must not contain TxnSignature (even ""), Signers (even []), a non-empty
// SigningPubKey, or unexpected fields.
func inspectInnerRoleSignature(inner map[string]any, field string) error {
	raw, present := inner[field]
	if !present {
		return nil
	}
	sigObj, ok := raw.(map[string]any)
	if !ok {
		return invalidSignedForm(fmt.Sprintf("inner Batch %s must be an object", field))
	}
	for key := range sigObj {
		if key != "SigningPubKey" && key != "TxnSignature" && key != "Signers" {
			return invalidSignedForm(fmt.Sprintf("inner Batch %s contains unexpected field %q", field, key))
		}
	}
	if _, hasSig := sigObj["TxnSignature"]; hasSig {
		return invalidSignedForm(fmt.Sprintf("inner Batch %s cannot include TxnSignature", field))
	}
	if _, hasSigners := sigObj["Signers"]; hasSigners {
		return invalidSignedForm(fmt.Sprintf("inner Batch %s cannot include Signers", field))
	}
	if pubKeyVal, hasPubKey := sigObj["SigningPubKey"]; hasPubKey {
		pubKey, ok := pubKeyVal.(string)
		if !ok || pubKey != "" {
			return invalidSignedForm(fmt.Sprintf("inner Batch %s SigningPubKey must be empty when present", field))
		}
	}
	return nil
}

// InspectLoanSetCounterpartySignature rejects a standalone LoanSet transaction
// that does not carry a structurally complete CounterpartySignature. Inner Batch
// LoanSet transactions authorize via BatchSigners and are not subject to this check.
func InspectLoanSetCounterpartySignature(tx map[string]any) error {
	txType, _ := definitions.Get().TransactionTypeName(tx["TransactionType"])
	if txType != "LoanSet" || IsInnerBatchTransaction(tx) {
		return nil
	}

	raw, present := tx["CounterpartySignature"]
	if !present || raw == nil {
		return ErrLoanSetMissingCounterpartySignature
	}

	cs, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("%w: %w", ErrLoanSetMissingCounterpartySignature, invalidSignedForm("CounterpartySignature must be an object"))
	}
	if len(cs) == 0 {
		return ErrLoanSetMissingCounterpartySignature
	}

	if _, hasSigners := cs["Signers"]; hasSigners {
		if _, err := validateMultisignedCounterpartySignature(cs, true); err != nil {
			return fmt.Errorf("%w: %w", ErrLoanSetMissingCounterpartySignature, err)
		}
		return nil
	}

	if err := checkCounterpartySignatureKeys(cs); err != nil {
		return fmt.Errorf("%w: %w", ErrLoanSetMissingCounterpartySignature, err)
	}

	pubKeyVal, hasPubKey := cs["SigningPubKey"]
	sigVal, hasSig := cs["TxnSignature"]
	pubKey, pubKeyOK := pubKeyVal.(string)
	sig, sigOK := sigVal.(string)
	if !hasPubKey || !pubKeyOK || pubKey == "" || !hasSig || !sigOK || sig == "" {
		return fmt.Errorf("%w: %w", ErrLoanSetMissingCounterpartySignature, invalidSignedForm("single-signed CounterpartySignature requires nonempty SigningPubKey and TxnSignature strings"))
	}

	return nil
}

// ExtractMultisignedCounterpartySigners validates that tx carries a structurally
// valid multisigned CounterpartySignature (no conflicting TxnSignature, no
// non-empty SigningPubKey, no unexpected keys, and 1..32 well-formed signer
// entries with valid non-zero classic Account addresses) and returns its normalized
// signer entries.
func ExtractMultisignedCounterpartySigners(tx map[string]any) ([]any, error) {
	raw, present := tx["CounterpartySignature"]
	if !present || raw == nil {
		return nil, invalidSignedForm("CounterpartySignature must be an object with Signers")
	}
	cs, ok := raw.(map[string]any)
	if !ok {
		return nil, invalidSignedForm("CounterpartySignature must be an object with Signers")
	}
	return validateMultisignedCounterpartySignature(cs, false)
}

func checkCounterpartySignatureKeys(cs map[string]any) error {
	for key := range cs {
		if key != "SigningPubKey" && key != "TxnSignature" && key != "Signers" {
			return invalidSignedForm(fmt.Sprintf("CounterpartySignature contains unexpected field %q", key))
		}
	}
	return nil
}

func validateMultisignedCounterpartySignature(cs map[string]any, requireStrictOrder bool) ([]any, error) {
	if err := checkCounterpartySignatureKeys(cs); err != nil {
		return nil, err
	}
	if _, hasSig := cs["TxnSignature"]; hasSig {
		return nil, invalidSignedForm("CounterpartySignature cannot mix TxnSignature and Signers")
	}
	if pubKeyVal, hasPubKey := cs["SigningPubKey"]; hasPubKey {
		pubKey, ok := pubKeyVal.(string)
		if !ok || pubKey != "" {
			return nil, invalidSignedForm("multisigned CounterpartySignature SigningPubKey must be empty when present")
		}
	}
	signersVal, hasSigners := cs["Signers"]
	if !hasSigners {
		return nil, invalidSignedForm("CounterpartySignature must include Signers")
	}
	return validateSignerEntries(signersVal, requireStrictOrder)
}

// rawTransactionObjects extracts the inner transaction maps from a Batch
// RawTransactions array, accepting both the flattened ([]map[string]any) and
// binary-decoded ([]any) representations and rejecting nil wrappers or inner maps.
func rawTransactionObjects(value any) ([]map[string]any, error) {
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
		return nil, ErrRawTransactionsFieldIsNotAnArray
	}

	inners := make([]map[string]any, 0, len(wrappers))
	for _, wrapper := range wrappers {
		wrapperMap, ok := wrapper.(map[string]any)
		if !ok || wrapperMap == nil {
			return nil, ErrRawTransactionFieldIsNotAnObject
		}
		inner, ok := wrapperMap["RawTransaction"].(map[string]any)
		if !ok || inner == nil {
			return nil, ErrRawTransactionFieldIsNotAnObject
		}
		inners = append(inners, inner)
	}
	return inners, nil
}

// IsInnerBatchTransaction reports whether tx carries the TfInnerBatchTxn flag.
func IsInnerBatchTransaction(tx map[string]any) bool {
	flags, ok := typecheck.ToUint32(tx["Flags"])
	return ok && flag.Contains(flags, types.TfInnerBatchTxn)
}

// ValidateSigners enforces the canonical XRPL multisigner list rules (STTx.cpp):
// 1 to types.MaxTransactionSigners (32) entries, each with a valid non-zero classic
// Account, non-empty SigningPubKey and TxnSignature, no unexpected wrapper or
// signer fields, unique accounts, and strict ascending decoded AccountID byte order.
func ValidateSigners(value any) error {
	_, err := validateSignerEntries(value, true)
	return err
}

func validateSignerEntries(value any, requireStrictOrder bool) ([]any, error) {
	signers, ok := SignerEntries(value)
	if !ok || len(signers) == 0 {
		return nil, invalidSignedForm("Signers must be a nonempty array")
	}
	if len(signers) > types.MaxTransactionSigners {
		return nil, invalidSignedForm(fmt.Sprintf("Signers cannot contain more than %d entries", types.MaxTransactionSigners))
	}

	var previous []byte
	for i, entry := range signers {
		wrapper, ok := entry.(map[string]any)
		if !ok {
			return nil, invalidSignedForm(fmt.Sprintf("Signers[%d] must be an object", i))
		}
		signer, ok := wrapper["Signer"].(map[string]any)
		if !ok {
			return nil, invalidSignedForm(fmt.Sprintf("Signers[%d].Signer must be an object", i))
		}
		for key := range wrapper {
			if key != "Signer" {
				return nil, invalidSignedForm(fmt.Sprintf("Signers[%d] contains unexpected field %q", i, key))
			}
		}
		for _, field := range []string{"Account", "SigningPubKey", "TxnSignature"} {
			v, ok := signer[field].(string)
			if !ok || v == "" {
				return nil, invalidSignedForm(fmt.Sprintf("Signers[%d].Signer.%s must be a nonempty string", i, field))
			}
		}
		for key := range signer {
			if key != "Account" && key != "SigningPubKey" && key != "TxnSignature" {
				return nil, invalidSignedForm(fmt.Sprintf("Signers[%d].Signer contains unexpected field %q", i, key))
			}
		}
		account := signer["Account"].(string)
		_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(account)
		if err != nil {
			return nil, invalidSignedForm(fmt.Sprintf("Signers[%d].Signer.Account must be a valid classic address", i))
		}
		if addresscodec.IsZeroAccountID(accountID) {
			return nil, invalidSignedForm(fmt.Sprintf("Signers[%d].Signer.Account cannot be ACCOUNT_ZERO", i))
		}
		if requireStrictOrder && previous != nil {
			switch bytes.Compare(previous, accountID) {
			case 0:
				return nil, invalidSignedForm(fmt.Sprintf("Signers[%d].Signer.Account duplicates a previous signer", i))
			case 1:
				return nil, invalidSignedForm(fmt.Sprintf("Signers[%d].Signer.Account must be sorted in ascending AccountID order", i))
			}
		}
		previous = accountID
	}

	return signers, nil
}

// SignerEntries normalizes a Signers field represented as []any or []map[string]any
// into a []any slice. It returns false for any other type.
func SignerEntries(value any) ([]any, bool) {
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
	txType, _ := definitions.Get().TransactionTypeName(tx["TransactionType"])
	if txType != "Batch" {
		return nil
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
