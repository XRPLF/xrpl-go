package transaction

//go:generate go run ../internal/cmd/currencyamountgen -out=zz_currency_amount_unmarshal_gen.go

import (
	"bytes"
	"encoding/json"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// Tx defines the interface for all transaction types requiring a TxType method.
// TODO: Refactor to use a single interface for all transaction types
type Tx interface {
	TxType() TxType
}

// FlattenableTx defines the interface for transactions that can be flattened
// into a JSON-RPC field map. All concrete transaction structs and
// FlatTransaction implement it; hash and binary references (TxHash, Binary) do not.
type FlattenableTx interface {
	Tx
	Flatten() FlatTransaction
}

// TxHash represents a transaction hash reference.
type TxHash string

// TxType returns the TxType for a hashed transaction.
func (*TxHash) TxType() TxType {
	return HashedTx
}

// Binary represents a raw transaction blob for submission.
type Binary struct {
	TxBlob string `json:"tx_blob"`
}

// TxType returns the TxType for a binary transaction.
func (tx *Binary) TxType() TxType {
	return BinaryTx
}

// BaseTx contains the common fields for all transactions.
type BaseTx struct {
	// The unique address of the transaction sender.
	Account types.Address
	//
	// The type of transaction. Valid types include: `Payment`, `OfferCreate`,
	// `TrustSet`, and many others.
	//
	TransactionType TxType
	//
	// Integer amount of XRP, in drops, to be destroyed as a cost for
	// distributing this transaction to the network. Some transaction types have
	// different minimum requirements.
	//
	Fee types.XRPCurrencyAmount `json:",omitempty"`
	//
	// The sequence number of the account sending the transaction. A transaction
	// is only valid if the Sequence number is exactly 1 greater than the previous
	// transaction from the same account. The special case 0 means the transaction
	// is using a Ticket instead.
	//
	Sequence uint32 `json:",omitempty"`
	//
	// Hash value identifying another transaction. If provided, this transaction
	// is only valid if the sending account's previously-sent transaction matches
	// the provided hash.
	//
	AccountTxnID types.Hash256 `json:",omitempty"`
	//
	// The delegate account that is sending the transaction.
	//
	Delegate types.Address `json:",omitempty"`
	// Sponsor pays the transaction fee and/or reserves. Empty means absent.
	Sponsor types.Address `json:",omitempty"`
	// SponsorFlags selects fee and/or reserve sponsorship. Zero means absent.
	SponsorFlags uint32 `json:",omitempty"`
	// SponsorSignature authorizes co-signed sponsorship. Prefunded sponsorship
	// does not require this field. Requires the Sponsor amendment on the network.
	SponsorSignature *types.SponsorSignature `json:",omitempty"`
	// Set of bit-flags for this transaction.
	Flags uint32 `json:",omitempty"`
	//
	// Highest ledger index this transaction can appear in. Specifying this field
	// places a strict upper limit on how long the transaction can wait to be
	// validated or rejected.
	//
	LastLedgerSequence uint32 `json:",omitempty"`
	//
	// Additional arbitrary information used to identify this transaction.
	//
	Memos []types.MemoWrapper `json:",omitempty"`
	// The network id of the transaction.
	NetworkID uint32 `json:",omitempty"`
	//
	// Array of objects that represent a multi-signature which authorizes this
	// transaction.
	//
	Signers []types.Signer `json:",omitempty"`
	//
	// Arbitrary integer used to identify the reason for this payment, or a sender
	// on whose behalf this transaction is made. Conventionally, a refund should
	// specify the initial payment's SourceTag as the refund payment's
	// DestinationTag.
	//
	SourceTag uint32 `json:",omitempty"`
	//
	// Hex representation of the public key that corresponds to the private key
	// used to sign this transaction. If an empty string, indicates a
	// multi-signature is present in the Signers field instead.
	//
	SigningPubKey string `json:",omitempty"`
	//
	// The sequence number of the ticket to use in place of a Sequence number. If
	// this is provided, Sequence must be 0. Cannot be used with AccountTxnID.
	//
	TicketSequence uint32 `json:",omitempty"`
	//
	// The signature that verifies this transaction as originating from the
	// account it says it is from.
	//
	TxnSignature string `json:",omitempty"`
}

// TxType returns the transaction type stored in BaseTx.
func (tx *BaseTx) TxType() TxType {
	return tx.TransactionType
}

func (tx *BaseTx) baseTxType() TxType {
	return tx.TransactionType
}

func (tx *BaseTx) isInnerBatch() bool {
	return flag.Contains(tx.Flags, types.TfInnerBatchTxn)
}

// Flatten converts BaseTx into a FlatTransaction map for JSON-RPC submission.
func (tx *BaseTx) Flatten() FlatTransaction {
	flattened := make(FlatTransaction)

	if tx.Account != "" {
		flattened["Account"] = tx.Account.String()
	}
	if tx.TransactionType != "" {
		flattened["TransactionType"] = tx.TransactionType.String()
	}
	// Inner Batch transactions must carry an explicit "0" Fee on the wire;
	// nonzero fees are still emitted so inner validation rejects them.
	if tx.Fee != 0 || tx.Flags&types.TfInnerBatchTxn != 0 {
		flattened["Fee"] = tx.Fee.String()
	}
	// The XRPL protocol requires Sequence to be exactly 0 when using a ticket.
	if tx.Sequence != 0 || tx.TicketSequence != 0 {
		flattened["Sequence"] = tx.Sequence
	}
	if tx.AccountTxnID != "" {
		flattened["AccountTxnID"] = tx.AccountTxnID.String()
	}
	if tx.Flags != 0 {
		flattened["Flags"] = tx.Flags
	}
	if tx.LastLedgerSequence != 0 {
		flattened["LastLedgerSequence"] = tx.LastLedgerSequence
	}
	if len(tx.Memos) > 0 {
		flattenedMemos := make([]any, 0)
		for _, memo := range tx.Memos {
			flattenedMemo := memo.Flatten()
			if flattenedMemo != nil {
				flattenedMemos = append(flattenedMemos, flattenedMemo)
			}
		}
		flattened["Memos"] = flattenedMemos
	}
	if tx.NetworkID != 0 {
		flattened["NetworkID"] = tx.NetworkID
	}
	if len(tx.Signers) > 0 {
		flattenedSigners := make([]any, len(tx.Signers))
		for i, signer := range tx.Signers {
			flattenedSigners[i] = signer.Flatten()
		}
		flattened["Signers"] = flattenedSigners
	}
	if tx.SourceTag != 0 {
		flattened["SourceTag"] = tx.SourceTag
	}
	// Inner Batch transactions are unsigned but must carry an explicit empty
	// SigningPubKey on the wire.
	if tx.SigningPubKey != "" || tx.isInnerBatch() {
		flattened["SigningPubKey"] = tx.SigningPubKey
	}
	if tx.TicketSequence != 0 {
		flattened["TicketSequence"] = tx.TicketSequence
	}
	if tx.TxnSignature != "" {
		flattened["TxnSignature"] = tx.TxnSignature
	}
	if tx.Delegate != "" {
		flattened["Delegate"] = tx.Delegate.String()
	}

	if tx.Sponsor != "" {
		flattened["Sponsor"] = tx.Sponsor.String()
	}
	if tx.SponsorFlags != 0 {
		flattened["SponsorFlags"] = tx.SponsorFlags
	}
	if tx.SponsorSignature != nil {
		flattened["SponsorSignature"] = tx.SponsorSignature.Flatten()
	}

	return flattened
}

// Validate checks BaseTx fields for correctness, returning false and an error if invalid.
//
// BaseTx validates the shared fields below, so a transaction type calls this before
// checking its own fields:
//   - Account decodes as a classic address or an X-address, and is not ACCOUNT_ZERO unless
//     the transaction is a pseudo-transaction.
//   - TransactionType is set.
//   - Fee does not exceed the maximum native XRP drops limit.
//   - Sequence, AccountTxnID, LastLedgerSequence, SourceTag, SigningPubKey, TicketSequence,
//     TxnSignature, and NetworkID have the correct type when set.
//   - Delegate, when set, is a valid untagged address, is not ACCOUNT_ZERO, and is not the
//     same account as Account.
//   - The sponsor fields, Memos, and Signers are well formed.
//
// BaseTx.Validate does not check Flags. Some transaction types check their own
// Flags, and each type keeps the rules that relate Account to its own fields, such as an
// Account that must differ from another account. Transaction types that resolve X-address
// tags themselves also reject a tagged X-address Account paired with an explicit SourceTag.
func (tx *BaseTx) Validate() (bool, error) {
	_, _, err := tx.validateBase()
	return err == nil, err
}

// validateBase checks BaseTx fields and returns the decoded submitting AccountID and whether
// Account carried an X-address tag so transaction types can reuse them without decoding
// Account a second time.
func (tx *BaseTx) validateBase() ([]byte, bool, error) {
	return tx.validateBaseWithAccountPolicy(false)
}

func (tx *BaseTx) validateBaseWithAccountPolicy(allowEmptyAccount bool) ([]byte, bool, error) {
	flattenTx := tx.Flatten()

	// Account, Delegate, and each Signers entry are the fields checked against ACCOUNT_ZERO,
	// because they are the ones BaseTx carries that must name a signer. The value is
	// legitimate elsewhere, such as an issuer standing for XRP, so the check is kept off any
	// field that merely identifies an asset or a consensus-generated account. The Signers
	// entries are checked in IsSigner, reached through validateSigners below.
	//
	// An Account pairing a tagged X-address with an explicit SourceTag is not checked here.
	// Client autofill rewrites the address to its classic form and carries the tag across,
	// so the pairing reaches the ledger intact, and rejecting it here would refuse input
	// that works today. The transaction types that resolve the tag themselves check it.
	var accountID []byte
	var accountHasTag bool
	if allowEmptyAccount && tx.Account == "" {
		// rippled encodes UNLModify's default STAccount as an empty string in JSON.
		accountID = make([]byte, addresscodec.AccountAddressLength)
	} else {
		var err error
		// A pseudo-transaction is generated by consensus rather than signed, and the binary
		// codec requires its Account to be ACCOUNT_ZERO, so allowZero permits it only there.
		accountID, accountHasTag, err = validateAccountAddress(tx.Account, IsPseudoTransactionType(tx.TransactionType))
		if err != nil {
			return nil, false, err
		}
	}

	if tx.TransactionType == "" {
		return nil, false, ErrInvalidTransactionType
	}

	if !tx.Fee.IsValid() {
		return nil, false, ErrInvalidFee
	}

	err := ValidateOptionalField(flattenTx, "Sequence", typecheck.IsUint32)
	if err != nil {
		return nil, false, err
	}

	err = ValidateOptionalField(flattenTx, "AccountTxnID", typecheck.IsString)
	if err != nil {
		return nil, false, err
	}

	err = ValidateOptionalField(flattenTx, "LastLedgerSequence", typecheck.IsUint32)
	if err != nil {
		return nil, false, err
	}

	err = ValidateOptionalField(flattenTx, "SourceTag", typecheck.IsUint32)
	if err != nil {
		return nil, false, err
	}

	err = ValidateOptionalField(flattenTx, "SigningPubKey", typecheck.IsString)
	if err != nil {
		return nil, false, err
	}

	err = ValidateOptionalField(flattenTx, "TicketSequence", typecheck.IsUint32)
	if err != nil {
		return nil, false, err
	}

	err = ValidateOptionalField(flattenTx, "TxnSignature", typecheck.IsString)
	if err != nil {
		return nil, false, err
	}

	err = ValidateOptionalField(flattenTx, "NetworkID", typecheck.IsUint32)
	if err != nil {
		return nil, false, err
	}

	// Validate Delegate field.
	if tx.Delegate != "" {
		delegateID, hasTag, delegateErr := decodeAddressAccountID(tx.Delegate)
		if delegateErr != nil {
			return nil, false, ErrInvalidDelegate
		}
		if addresscodec.IsZeroAccountID(delegateID) {
			return nil, false, ErrDelegateZero
		}
		// Delegate has no companion tag field, so a tagged X-address cannot be used.
		if hasTag {
			return nil, false, ErrDelegateTagNotAllowed
		}
		// Delegate and Account cannot be the same account, in any address form.
		if bytes.Equal(delegateID, accountID) {
			return nil, false, ErrDelegateAccountConflict
		}
	}

	if err := validateSponsorFields(sponsorFieldsFromBaseTx(tx)); err != nil {
		return nil, false, err
	}

	// memos
	err = validateMemos(tx.Memos)
	if err != nil {
		return nil, false, err
	}

	// signers
	err = validateSigners(tx.Signers)
	if err != nil {
		return nil, false, err
	}

	return accountID, accountHasTag, nil
}

// flattenPseudoBaseTx populates BaseTx fields for a consensus-generated pseudo-transaction,
// preserving the canonical zero Fee, zero Sequence, and empty SigningPubKey wire fields.
func flattenPseudoBaseTx(base *BaseTx, txType TxType) FlatTransaction {
	flattened := base.Flatten()
	flattened["TransactionType"] = txType.String()
	if _, exists := flattened["Fee"]; !exists {
		flattened["Fee"] = "0"
	}
	if _, exists := flattened["Sequence"]; !exists {
		flattened["Sequence"] = uint32(0)
	}
	if _, exists := flattened["SigningPubKey"]; !exists {
		flattened["SigningPubKey"] = ""
	}
	return flattened
}

const (
	xrplClassicZeroAccount types.Address = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
	// pseudoTxAllowedFlags mirrors xrpld's Change::preflight mask (tfEnableAmendmentMask
	// plus universal tfFullyCanonicalSig). TfInnerBatchTxn and unknown bits are rejected.
	pseudoTxAllowedFlags uint32 = types.TfFullyCanonicalSig | TfGotMajority | TfLostMajority
)

// unmarshalPseudoTx decodes JSON into dst (a pointer to an alias of a concrete
// pseudo-transaction struct) while rejecting forbidden PreviousTxnID presence
// (Change.cpp) and preserving explicit Signers presence (including null) without
// rejecting extra RPC metadata fields such as hash, date, ledger_index, or meta.
func unmarshalPseudoTx(data []byte, dst any, base *BaseTx) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if _, exists := raw["PreviousTxnID"]; exists {
		return ErrPseudoTransactionPreviousTxnID
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return err
	}
	if _, hasSigners := raw["Signers"]; hasSigners && base.Signers == nil {
		base.Signers = []types.Signer{}
	}
	return nil
}

// validatePseudoBaseTx enforces common preflight invariants for consensus-generated
// pseudo-transactions in xrpld's Change::preflight order (Change.cpp):
// TransactionType, shared flag mask (TfFullyCanonicalSig | TfGotMajority | TfLostMajority,
// rejecting TfInnerBatchTxn and unknown bits), classic ACCOUNT_ZERO source (or empty for
// UNLModify), zero Fee, absence of signing fields (including empty non-nil Signers),
// zero Sequence, and remaining shared BaseTx invariants (such as Sponsor and Memos).
func validatePseudoBaseTx(base *BaseTx, expectedType TxType) error {
	if base.TransactionType != expectedType {
		return ErrInvalidTransactionType
	}
	if !flag.ContainsOnly(base.Flags, pseudoTxAllowedFlags) {
		return ErrInvalidFlags
	}
	allowEmptyAccount := expectedType == UNLModifyTx
	if base.Account != xrplClassicZeroAccount && (!allowEmptyAccount || base.Account != "") {
		return ErrPseudoTransactionNonZeroAccount
	}
	if base.Fee != 0 {
		return ErrPseudoTransactionNonZeroFee
	}
	if base.SigningPubKey != "" || base.TxnSignature != "" || base.Signers != nil {
		return ErrPseudoTransactionSigned
	}
	if base.Sequence != 0 {
		return ErrPseudoTransactionNonZeroSequence
	}
	if _, _, err := base.validateBaseWithAccountPolicy(allowEmptyAccount); err != nil {
		return err
	}
	return nil
}
