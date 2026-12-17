package client

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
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

// RejectPseudoTransaction returns ErrPseudoTransactionNotSubmittable when tx is
// a consensus-generated pseudo-transaction (by name or numeric transaction type code)
// or a Batch carrying a pseudo-transaction inner transaction. For Batch transactions,
// malformed RawTransactions wrappers are also rejected locally in index order so a
// bad wrapper never suppresses earlier pseudo-transaction checks or triggers network I/O.
func RejectPseudoTransaction(tx map[string]any) error {
	txType := transaction.FlatTransaction(tx).TxType()
	if transaction.IsPseudoTransactionType(txType) {
		return fmt.Errorf("%w: %s", ErrPseudoTransactionNotSubmittable, txType)
	}
	if txType != transaction.BatchTx || tx["RawTransactions"] == nil {
		return nil
	}
	return walkRawTransactionObjects(tx["RawTransactions"], func(i int, inner map[string]any) error {
		innerType := transaction.FlatTransaction(inner).TxType()
		if transaction.IsPseudoTransactionType(innerType) {
			return fmt.Errorf("RawTransactions[%d]: %w: %s", i, ErrPseudoTransactionNotSubmittable, innerType)
		}
		return nil
	})
}

// SubmissionMode selects which pre-submission signing checks ValidateSubmission enforces.
type SubmissionMode uint8

const (
	// SubmitSigned requires a structurally complete single-signed or multisigned transaction.
	SubmitSigned SubmissionMode = iota
	// SubmitMultisigned requires a structurally complete multisigned transaction.
	SubmitMultisigned
	// PrepareSubmit allows an unsigned transaction that the client is about to autofill and sign.
	PrepareSubmit
)

type sigObjectPolicy uint8

const (
	// sigPolicyTransaction checks a top-level transaction map (other fields allowed;
	// multisigned form requires an empty SigningPubKey).
	sigPolicyTransaction sigObjectPolicy = iota
	// sigPolicyRoleSignature checks a nested role signature object (only SigningPubKey,
	// TxnSignature, and Signers are allowed; multisigned form forbids SigningPubKey
	// per rippled fixCleanup3_5_0).
	sigPolicyRoleSignature
)

type sigObjectForm uint8

const (
	sigFormEmpty sigObjectForm = iota
	sigFormEmptyPubKey
	sigFormSingleSigned
	sigFormMultiSigned
)

// classifySignatureObject inspects the {SigningPubKey, TxnSignature, Signers}
// fields of a transaction or role signature object according to policy.
func classifySignatureObject(
	obj map[string]any,
	policy sigObjectPolicy,
	label string,
	requireStrictOrder bool,
) (sigObjectForm, []any, error) {
	if policy == sigPolicyRoleSignature {
		for key := range obj {
			if key != "SigningPubKey" && key != "TxnSignature" && key != "Signers" {
				return sigFormEmpty, nil, invalidSignedForm(fmt.Sprintf("%s contains unexpected field %q", label, key))
			}
		}
	}

	pubKeyVal, hasPubKey := obj["SigningPubKey"]
	sigVal, hasSig := obj["TxnSignature"]
	signersVal, hasSigners := obj["Signers"]

	if hasSigners {
		if hasSig {
			return sigFormEmpty, nil, invalidSignedForm(fmt.Sprintf("%s cannot mix TxnSignature and Signers", label))
		}
		if policy == sigPolicyTransaction {
			pubKey, ok := pubKeyVal.(string)
			if !hasPubKey || !ok || pubKey != "" {
				return sigFormEmpty, nil, invalidSignedForm("a multisigned transaction's top-level SigningPubKey must be present and empty")
			}
		} else if hasPubKey {
			return sigFormEmpty, nil, invalidSignedForm(fmt.Sprintf("multisigned %s cannot include SigningPubKey", label))
		}
		signers, err := validateSignerEntries(signersVal, requireStrictOrder)
		if err != nil {
			return sigFormEmpty, nil, err
		}
		return sigFormMultiSigned, signers, nil
	}

	if !hasPubKey && !hasSig {
		return sigFormEmpty, nil, nil
	}

	if hasPubKey && !hasSig {
		if pubKey, ok := pubKeyVal.(string); ok && pubKey == "" {
			return sigFormEmptyPubKey, nil, nil
		}
		return sigFormEmpty, nil, invalidSignedForm(fmt.Sprintf("single-signed %s requires nonempty SigningPubKey and TxnSignature strings", label))
	}

	pubKey, pubKeyOK := pubKeyVal.(string)
	sig, sigOK := sigVal.(string)
	if !hasPubKey || !pubKeyOK || pubKey == "" || !sigOK || sig == "" {
		return sigFormEmpty, nil, invalidSignedForm(fmt.Sprintf("single-signed %s requires nonempty SigningPubKey and TxnSignature strings", label))
	}

	return sigFormSingleSigned, nil, nil
}

// ValidateSubmission runs the shared pre-submit local preflight for rpc and
// websocket clients and returns the transaction's signing form. It rejects
// consensus-generated pseudo-transactions (including inside Batch inner
// transactions), inspects structural signing fields, and enforces mode-specific
// Batch and LoanSet signature rules.
func ValidateSubmission(tx map[string]any, mode SubmissionMode) (SignedTransactionForm, error) {
	if err := RejectPseudoTransaction(tx); err != nil {
		return UnsignedTransaction, err
	}
	signingType, err := InspectSignedTransaction(tx, false)
	if err != nil {
		return UnsignedTransaction, err
	}
	switch mode {
	case PrepareSubmit:
		if err := InspectLoanSetCounterpartySignature(tx); err != nil {
			return UnsignedTransaction, err
		}
		if err := InspectBatchInnerRoleSignatures(tx); err != nil {
			return UnsignedTransaction, err
		}
		return signingType, nil
	case SubmitSigned:
		if err := InspectSignedBatchInners(tx); err != nil {
			return UnsignedTransaction, err
		}
		if signingType == UnsignedTransaction {
			return UnsignedTransaction, ErrMissingTxSignatureOrSigningPubKey
		}
	case SubmitMultisigned:
		if err := InspectSignedBatchInners(tx); err != nil {
			return UnsignedTransaction, err
		}
		if signingType != MultiSignedTransaction {
			return UnsignedTransaction, ErrTransactionNotMultisigned
		}
	}
	if err := InspectLoanSetCounterpartySignature(tx); err != nil {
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
	if IsInnerBatchTransaction(tx) {
		if !allowInnerBatch {
			return UnsignedTransaction, invalidSignedForm("inner Batch transactions cannot be submitted independently")
		}
		form, _, err := classifySignatureObject(tx, sigPolicyTransaction, "inner Batch transaction", true)
		if err != nil || form != sigFormEmptyPubKey {
			return UnsignedTransaction, invalidSignedForm("inner Batch transactions require an empty SigningPubKey and no TxnSignature or Signers")
		}
		return InnerBatchTransaction, nil
	}

	form, _, err := classifySignatureObject(tx, sigPolicyTransaction, "transaction", true)
	if err != nil {
		return UnsignedTransaction, err
	}
	switch form {
	case sigFormEmpty:
		return UnsignedTransaction, nil
	case sigFormSingleSigned:
		return SingleSignedTransaction, nil
	case sigFormMultiSigned:
		return MultiSignedTransaction, nil
	case sigFormEmptyPubKey:
		return UnsignedTransaction, invalidSignedForm("single-signing requires nonempty SigningPubKey and TxnSignature strings")
	}
	return UnsignedTransaction, invalidSignedForm("single-signing requires nonempty SigningPubKey and TxnSignature strings")
}

// InspectSignedBatchInners requires every inner transaction of a signed outer
// Batch to use the canonical inner Batch form. A valid outer signature must not
// let a malformed inner transaction (a non-empty TxnSignature/Signers, forbidden
// nested CounterpartySignature/SponsorSignature fields, or a missing
// tfInnerBatchTxn/SigningPubKey) reach the network. Callers apply this to a
// decoded signed blob, after the inner transactions carry their final wire fields.
func InspectSignedBatchInners(tx map[string]any) error {
	if transaction.FlatTransaction(tx).TxType() != transaction.BatchTx {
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
	if transaction.FlatTransaction(tx).TxType() != transaction.BatchTx {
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
	form, _, err := classifySignatureObject(sigObj, sigPolicyRoleSignature, "inner Batch "+field, true)
	if err != nil {
		return err
	}
	if form != sigFormEmpty && form != sigFormEmptyPubKey {
		return invalidSignedForm(fmt.Sprintf("inner Batch %s cannot include TxnSignature or Signers", field))
	}
	return nil
}

// InspectLoanSetCounterpartySignature rejects a standalone LoanSet transaction
// that does not carry a structurally complete CounterpartySignature. Inner Batch
// LoanSet transactions authorize via BatchSigners and are not subject to this check.
func InspectLoanSetCounterpartySignature(tx map[string]any) error {
	if transaction.FlatTransaction(tx).TxType() != transaction.LoanSetTx || IsInnerBatchTransaction(tx) {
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

	form, _, err := classifySignatureObject(cs, sigPolicyRoleSignature, "CounterpartySignature", true)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrLoanSetMissingCounterpartySignature, err)
	}
	if form != sigFormSingleSigned && form != sigFormMultiSigned {
		return fmt.Errorf("%w: %w", ErrLoanSetMissingCounterpartySignature, invalidSignedForm("single-signed CounterpartySignature requires nonempty SigningPubKey and TxnSignature strings"))
	}

	return nil
}

// ExtractMultisignedCounterpartySigners validates that tx carries a structurally
// valid multisigned CounterpartySignature (no TxnSignature, no SigningPubKey,
// no unexpected keys, and 1..32 well-formed signer entries with valid non-zero
// classic Account addresses) and returns its normalized signer entries.
func ExtractMultisignedCounterpartySigners(tx map[string]any) ([]any, error) {
	raw, present := tx["CounterpartySignature"]
	if !present || raw == nil {
		return nil, invalidSignedForm("CounterpartySignature must be an object with Signers")
	}
	cs, ok := raw.(map[string]any)
	if !ok {
		return nil, invalidSignedForm("CounterpartySignature must be an object with Signers")
	}
	form, signers, err := classifySignatureObject(cs, sigPolicyRoleSignature, "CounterpartySignature", false)
	if err != nil {
		return nil, err
	}
	if form != sigFormMultiSigned {
		return nil, invalidSignedForm("CounterpartySignature must include Signers")
	}
	return signers, nil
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
	var capacity int
	switch typed := value.(type) {
	case []map[string]any:
		capacity = len(typed)
	case []any:
		capacity = len(typed)
	}
	inners := make([]map[string]any, 0, capacity)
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
	if transaction.FlatTransaction(tx).TxType() != transaction.BatchTx {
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

// DecodeTransactionBytes decodes raw transaction bytes and converts malformed
// codec panics into ordinary errors at public client/hash boundaries.
func DecodeTransactionBytes(txBytes []byte) (map[string]any, error) {
	return decodeTransactionWithRecovery(func() (map[string]any, error) {
		return binarycodec.DecodeBytes(txBytes)
	})
}

func decodeTransactionBlob(
	txBlob string,
	decode func(string) (map[string]any, error),
) (map[string]any, error) {
	return decodeTransactionWithRecovery(func() (map[string]any, error) {
		return decode(txBlob)
	})
}

func decodeTransactionWithRecovery(
	decode func() (map[string]any, error),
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
	return decode()
}

// Initiator returns the field that names the account that authorizes tx, and the address in
// that field: Delegate when it is present and not nil, Account otherwise, as rippled's
// STTx::getInitiator resolves it. Account is required in both cases. It returns
// transaction.ErrInvalidAccount or transaction.ErrInvalidDelegate when the field is not a
// non-empty string. It does not check the address format.
func Initiator(tx map[string]any) (field, address string, err error) {
	account, ok := typecheck.ToString(tx["Account"])
	if !ok || account == "" {
		return "", "", transaction.ErrInvalidAccount
	}
	raw := tx["Delegate"]
	if raw == nil {
		return "Account", account, nil
	}
	delegate, ok := typecheck.ToString(raw)
	if !ok || delegate == "" {
		return "", "", transaction.ErrInvalidDelegate
	}
	return "Delegate", delegate, nil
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
	return transaction.FlatTransaction(tx).TxType() == transaction.PaymentTx
}

// SubmissionFailHard forces fail_hard for AccountDelete, as recommended by
// XRPL guidance to reduce the risk of paying its high transaction cost on failure.
func SubmissionFailHard(tx map[string]any, requested bool) bool {
	return requested || transaction.FlatTransaction(tx).TxType() == transaction.AccountDeleteTx
}
