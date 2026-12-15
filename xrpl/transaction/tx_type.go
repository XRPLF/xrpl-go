package transaction

import "github.com/XRPLF/xrpl-go/xrpl/internal/txtype"

// TxType represents the type of an XRPL transaction.
type TxType string

// XRPL transaction type constants.
const (
	AccountSetTx                        TxType = "AccountSet"
	AccountDeleteTx                     TxType = "AccountDelete"
	AMMBidTx                            TxType = "AMMBid"
	AMMClawbackTx                       TxType = "AMMClawback"
	AMMCreateTx                         TxType = "AMMCreate"
	AMMDeleteTx                         TxType = "AMMDelete"
	AMMDepositTx                        TxType = "AMMDeposit"
	AMMVoteTx                           TxType = "AMMVote"
	AMMWithdrawTx                       TxType = "AMMWithdraw"
	BatchTx                             TxType = "Batch"
	CheckCancelTx                       TxType = "CheckCancel"
	CheckCashTx                         TxType = "CheckCash"
	CheckCreateTx                       TxType = "CheckCreate"
	ClawbackTx                          TxType = "Clawback"
	ConfidentialMPTClawbackTx           TxType = "ConfidentialMPTClawback"
	ConfidentialMPTConvertTx            TxType = "ConfidentialMPTConvert"
	ConfidentialMPTConvertBackTx        TxType = "ConfidentialMPTConvertBack"
	ConfidentialMPTMergeInboxTx         TxType = "ConfidentialMPTMergeInbox"
	ConfidentialMPTSendTx               TxType = "ConfidentialMPTSend"
	CredentialAcceptTx                  TxType = "CredentialAccept" //nolint:gosec // G101 false positive, not credentials
	CredentialCreateTx                  TxType = "CredentialCreate" //nolint:gosec // G101 false positive, not credentials
	CredentialDeleteTx                  TxType = "CredentialDelete" //nolint:gosec // G101 false positive, not credentials
	DelegateSetTx                       TxType = "DelegateSet"
	DepositPreauthTx                    TxType = "DepositPreauth"
	DIDDeleteTx                         TxType = "DIDDelete"
	DIDSetTx                            TxType = "DIDSet"
	EscrowCancelTx                      TxType = "EscrowCancel"
	EscrowCreateTx                      TxType = "EscrowCreate"
	EscrowFinishTx                      TxType = "EscrowFinish"
	EnableAmendmentTx                   TxType = txtype.EnableAmendment
	LedgerStateFixTx                    TxType = "LedgerStateFix"
	MPTokenAuthorizeTx                  TxType = "MPTokenAuthorize"
	MPTokenIssuanceCreateTx             TxType = "MPTokenIssuanceCreate"  //nolint:gosec // G101 false positive, not credentials
	MPTokenIssuanceDestroyTx            TxType = "MPTokenIssuanceDestroy" //nolint:gosec // G101 false positive, not credentials
	MPTokenIssuanceSetTx                TxType = "MPTokenIssuanceSet"     //nolint:gosec // G101 false positive, not credentials
	NFTokenAcceptOfferTx                TxType = "NFTokenAcceptOffer"
	NFTokenBurnTx                       TxType = "NFTokenBurn"
	NFTokenCancelOfferTx                TxType = "NFTokenCancelOffer"
	NFTokenCreateOfferTx                TxType = "NFTokenCreateOffer"
	NFTokenMintTx                       TxType = "NFTokenMint"
	NFTokenModifyTx                     TxType = "NFTokenModify"
	OfferCreateTx                       TxType = "OfferCreate"
	OfferCancelTx                       TxType = "OfferCancel"
	OracleDeleteTx                      TxType = "OracleDelete"
	OracleSetTx                         TxType = "OracleSet"
	PaymentTx                           TxType = "Payment"
	PaymentChannelClaimTx               TxType = "PaymentChannelClaim"
	PaymentChannelCreateTx              TxType = "PaymentChannelCreate"
	PaymentChannelFundTx                TxType = "PaymentChannelFund"
	PermissionedDomainDeleteTx          TxType = "PermissionedDomainDelete"
	PermissionedDomainSetTx             TxType = "PermissionedDomainSet"
	SetFeeTx                            TxType = txtype.SetFee
	SetRegularKeyTx                     TxType = "SetRegularKey"
	SignerListSetTx                     TxType = "SignerListSet"
	SponsorshipSetTx                    TxType = "SponsorshipSet"
	SponsorshipTransferTx               TxType = "SponsorshipTransfer"
	TrustSetTx                          TxType = "TrustSet"
	TicketCreateTx                      TxType = "TicketCreate"
	UNLModifyTx                         TxType = txtype.UNLModify
	HashedTx                            TxType = "HASH"   // TX stored as a string, rather than complete tx obj
	BinaryTx                            TxType = "BINARY" // TX stored as a string, json tagged as 'tx_blob'
	XChainAccountCreateCommitTx         TxType = "XChainAccountCreateCommit"
	XChainAddAccountCreateAttestationTx TxType = "XChainAddAccountCreateAttestation"
	XChainAddClaimAttestationTx         TxType = "XChainAddClaimAttestation"
	XChainCreateBridgeTx                TxType = "XChainCreateBridge"
	XChainCreateClaimIDTx               TxType = "XChainCreateClaimID"
	XChainClaimTx                       TxType = "XChainClaim"
	XChainCommitTx                      TxType = "XChainCommit"
	XChainModifyBridgeTx                TxType = "XChainModifyBridge"
	LoanSetTx                           TxType = "LoanSet"
	LoanDeleteTx                        TxType = "LoanDelete"
	LoanManageTx                        TxType = "LoanManage"
	LoanPayTx                           TxType = "LoanPay"
	LoanBrokerSetTx                     TxType = "LoanBrokerSet"
	LoanBrokerDeleteTx                  TxType = "LoanBrokerDelete"
	LoanBrokerCoverDepositTx            TxType = "LoanBrokerCoverDeposit"
	LoanBrokerCoverWithdrawTx           TxType = "LoanBrokerCoverWithdraw"
	LoanBrokerCoverClawbackTx           TxType = "LoanBrokerCoverClawback"
	VaultCreateTx                       TxType = "VaultCreate"
	VaultSetTx                          TxType = "VaultSet"
	VaultDeleteTx                       TxType = "VaultDelete"
	VaultDepositTx                      TxType = "VaultDeposit"
	VaultWithdrawTx                     TxType = "VaultWithdraw"
	VaultClawbackTx                     TxType = "VaultClawback"
)

func (t TxType) String() string {
	return string(t)
}

// IsPseudoTransactionType reports whether txType is generated by XRPL consensus
// instead of being submitted by an account.
func IsPseudoTransactionType(txType TxType) bool {
	return txtype.IsPseudoName(string(txType))
}
