package transaction

import (
	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	xrplClassicZeroAccount types.Address = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
	// pseudoTxAllowedFlags mirrors xrpld's Change::preflight mask (tfEnableAmendmentMask
	// plus universal tfFullyCanonicalSig). TfInnerBatchTxn and unknown bits are rejected.
	pseudoTxAllowedFlags uint32 = types.TfFullyCanonicalSig | TfGotMajority | TfLostMajority
)

var zeroAccountID [addresscodec.AccountAddressLength]byte

// flattenPseudoBaseTx populates BaseTx fields for a consensus-generated pseudo-transaction,
// preserving the canonical zero Fee, zero Sequence, and empty SigningPubKey wire fields.
func flattenPseudoBaseTx(base *BaseTx, txType TxType, previousTxnID types.Hash256) FlatTransaction {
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
	if previousTxnID != "" {
		flattened["PreviousTxnID"] = previousTxnID.String()
	}
	return flattened
}

// validatePseudoBaseTx enforces common preflight invariants for consensus-generated
// pseudo-transactions in xrpld's Change::preflight order (Change.cpp):
// TransactionType, shared flag mask (TfFullyCanonicalSig | TfGotMajority | TfLostMajority,
// rejecting TfInnerBatchTxn and unknown bits), classic ACCOUNT_ZERO source (or empty for
// UNLModify), zero Fee, absence of signing fields (including empty non-nil Signers),
// zero Sequence, absence of PreviousTxnID, and shared BaseTx sub-object invariants
// (Delegate, Sponsor, Memos).
func validatePseudoBaseTx(base *BaseTx, expectedType TxType, previousTxnID types.Hash256) error {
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
	if previousTxnID != "" {
		return ErrPseudoTransactionPreviousTxnID
	}
	return base.validateCommonObjects(zeroAccountID[:])
}
