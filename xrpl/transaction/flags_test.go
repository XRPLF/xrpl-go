package transaction

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestParseTransactionFlags(t *testing.T) {
	tests := []struct {
		name   string
		txType TxType
		flags  uint32
		want   map[string]bool
	}{
		{
			name:   "no flags set",
			txType: PaymentChannelClaimTx,
			flags:  0,
			want:   map[string]bool{},
		},
		{
			name:   "PaymentChannelClaim numeric tfRenew",
			txType: PaymentChannelClaimTx,
			flags:  65536,
			want: map[string]bool{
				"tfRenew": true,
			},
		},
		{
			name:   "PaymentChannelClaim with GlobalFlag tfInnerBatchTxn",
			txType: PaymentChannelClaimTx,
			flags:  TfRenew | types.TfInnerBatchTxn,
			want: map[string]bool{
				"tfRenew":         true,
				"tfInnerBatchTxn": true,
			},
		},
		{
			name:   "Payment flags including tfNoRippleDirect and tfPartialPayment",
			txType: PaymentTx,
			flags:  TfRippleNotDirect | TfPartialPayment | TfLimitQuality | TfSponsorCreatedAccount,
			want: map[string]bool{
				"tfNoRippleDirect":        true,
				"tfPartialPayment":        true,
				"tfLimitQuality":          true,
				"tfSponsorCreatedAccount": true,
			},
		},
		{
			name:   "TrustSet flags including tfSetfAuth and deep freeze",
			txType: TrustSetTx,
			flags:  TfSetAuth | TfSetNoRipple | TfSetDeepFreeze,
			want: map[string]bool{
				"tfSetfAuth":      true,
				"tfSetNoRipple":   true,
				"tfSetDeepFreeze": true,
			},
		},
		{
			name:   "NFTokenMint flags including deprecated tfTrustLine",
			txType: NFTokenMintTx,
			flags:  TfBurnable | TfOnlyXRP | TfTrustLine | TfTransferable | TfMutable,
			want: map[string]bool{
				"tfBurnable":     true,
				"tfOnlyXRP":      true,
				"tfTrustLine":    true,
				"tfTransferable": true,
				"tfMutable":      true,
			},
		},
		{
			name:   "MPTokenIssuanceCreate flags",
			txType: MPTokenIssuanceCreateTx,
			flags:  TfMPTCanLock | TfMPTCanTransfer | TfMPTCanHoldConfidentialBalance,
			want: map[string]bool{
				"tfMPTCanLock":                    true,
				"tfMPTCanTransfer":                true,
				"tfMPTCanHoldConfidentialBalance": true,
			},
		},
		{
			name:   "AccountSet flags",
			txType: AccountSetTx,
			flags:  TfRequireDestTag | TfOptionalDestTag | TfRequireAuth | TfOptionalAuth | TfDisallowXRP | TfAllowXRP,
			want: map[string]bool{
				"tfRequireDestTag":  true,
				"tfOptionalDestTag": true,
				"tfRequireAuth":     true,
				"tfOptionalAuth":    true,
				"tfDisallowXRP":     true,
				"tfAllowXRP":        true,
			},
		},
		{
			name:   "AMMClawback flags",
			txType: AMMClawbackTx,
			flags:  TfClawTwoAssets,
			want: map[string]bool{
				"tfClawTwoAssets": true,
			},
		},
		{
			name:   "AMMDeposit flags",
			txType: AMMDepositTx,
			flags:  TfLPToken | TfSingleAsset | TfTwoAsset | TfOneAssetLPToken | TfLimitLPToken | TfTwoAssetIfEmpty,
			want: map[string]bool{
				"tfLPToken":         true,
				"tfSingleAsset":     true,
				"tfTwoAsset":        true,
				"tfOneAssetLPToken": true,
				"tfLimitLPToken":    true,
				"tfTwoAssetIfEmpty": true,
			},
		},
		{
			name:   "AMMWithdraw flags",
			txType: AMMWithdrawTx,
			flags:  TfLPToken | TfWithdrawAll | TfOneAssetWithdrawAll | TfSingleAsset | TfTwoAsset | TfOneAssetLPToken | TfLimitLPToken,
			want: map[string]bool{
				"tfLPToken":             true,
				"tfWithdrawAll":         true,
				"tfOneAssetWithdrawAll": true,
				"tfSingleAsset":         true,
				"tfTwoAsset":            true,
				"tfOneAssetLPToken":     true,
				"tfLimitLPToken":        true,
			},
		},
		{
			name:   "Batch flags",
			txType: BatchTx,
			flags:  TfAllOrNothing | TfOnlyOne | TfUntilFailure | TfIndependent,
			want: map[string]bool{
				"tfAllOrNothing": true,
				"tfOnlyOne":      true,
				"tfUntilFailure": true,
				"tfIndependent":  true,
			},
		},
		{
			name:   "EnableAmendment flags",
			txType: EnableAmendmentTx,
			flags:  0x00010000 | 0x00020000,
			want: map[string]bool{
				"tfGotMajority":  true,
				"tfLostMajority": true,
			},
		},
		{
			name:   "LoanManage flags",
			txType: LoanManageTx,
			flags:  TfLoanDefault | TfLoanImpair | TfLoanUnimpair,
			want: map[string]bool{
				"tfLoanDefault":  true,
				"tfLoanImpair":   true,
				"tfLoanUnimpair": true,
			},
		},
		{
			name:   "LoanPay flags",
			txType: LoanPayTx,
			flags:  TfLoanPayOverpayment | TfLoanPayFullPayment | TfLoanPayLatePayment,
			want: map[string]bool{
				"tfLoanOverpayment": true,
				"tfLoanFullPayment": true,
				"tfLoanLatePayment": true,
			},
		},
		{
			name:   "LoanSet flags",
			txType: LoanSetTx,
			flags:  TfLoanOverpayment,
			want: map[string]bool{
				"tfLoanOverpayment": true,
			},
		},
		{
			name:   "MPTokenAuthorize flags",
			txType: MPTokenAuthorizeTx,
			flags:  TfMPTUnauthorize,
			want: map[string]bool{
				"tfMPTUnauthorize": true,
			},
		},
		{
			name:   "MPTokenIssuanceSet flags",
			txType: MPTokenIssuanceSetTx,
			flags: TfMPTLock | TfMPTUnlock | TfMPTSetCanLock | TfMPTSetRequireAuth |
				TfMPTSetCanEscrow | TfMPTSetCanTrade | TfMPTSetCanTransfer |
				TfMPTSetCanClawback | TfMPTSetCanHoldConfidentialBalance,
			want: map[string]bool{
				"tfMPTLock":                          true,
				"tfMPTUnlock":                        true,
				"tfMPTSetCanLock":                    true,
				"tfMPTSetRequireAuth":                true,
				"tfMPTSetCanEscrow":                  true,
				"tfMPTSetCanTrade":                   true,
				"tfMPTSetCanTransfer":                true,
				"tfMPTSetCanClawback":                true,
				"tfMPTSetCanHoldConfidentialBalance": true,
			},
		},
		{
			name:   "NFTokenCreateOffer flags",
			txType: NFTokenCreateOfferTx,
			flags:  TfSellNFToken,
			want: map[string]bool{
				"tfSellNFToken": true,
			},
		},
		{
			name:   "OfferCreate flags",
			txType: OfferCreateTx,
			flags:  TfPassive | TfImmediateOrCancel | TfFillOrKill | TfSell | TfHybrid,
			want: map[string]bool{
				"tfPassive":           true,
				"tfImmediateOrCancel": true,
				"tfFillOrKill":        true,
				"tfSell":              true,
				"tfHybrid":            true,
			},
		},
		{
			name:   "SponsorshipSet flags",
			txType: SponsorshipSetTx,
			flags: TfSponsorshipSetRequireSignForFee | TfSponsorshipClearRequireSignForFee |
				TfSponsorshipSetRequireSignForReserve | TfSponsorshipClearRequireSignForReserve |
				TfDeleteObject,
			want: map[string]bool{
				"tfSponsorshipSetRequireSignForFee":       true,
				"tfSponsorshipClearRequireSignForFee":     true,
				"tfSponsorshipSetRequireSignForReserve":   true,
				"tfSponsorshipClearRequireSignForReserve": true,
				"tfDeleteObject":                          true,
			},
		},
		{
			name:   "SponsorshipTransfer flags",
			txType: SponsorshipTransferTx,
			flags:  TfSponsorshipEnd | TfSponsorshipCreate | TfSponsorshipReassign,
			want: map[string]bool{
				"tfSponsorshipEnd":      true,
				"tfSponsorshipCreate":   true,
				"tfSponsorshipReassign": true,
			},
		},
		{
			name:   "VaultCreate flags",
			txType: VaultCreateTx,
			flags:  TfVaultPrivate | TfVaultShareNonTransferable,
			want: map[string]bool{
				"tfVaultPrivate":              true,
				"tfVaultShareNonTransferable": true,
			},
		},
		{
			name:   "XChainModifyBridge flags",
			txType: XChainModifyBridgeTx,
			flags:  TfClearAccountCreateAmount,
			want: map[string]bool{
				"tfClearAccountCreateAmount": true,
			},
		},
		{
			name:   "tx type without specific flags still parses global flag",
			txType: CheckCancelTx,
			flags:  types.TfInnerBatchTxn,
			want: map[string]bool{
				"tfInnerBatchTxn": true,
			},
		},
		{
			name:   "TfFullyCanonicalSig alone yields empty map matching xrpl.js",
			txType: PaymentTx,
			flags:  types.TfFullyCanonicalSig,
			want:   map[string]bool{},
		},
		{
			name:   "reserved universal key does not bypass TfFullyCanonicalSig exclusion",
			txType: TxType("universal"),
			flags:  types.TfFullyCanonicalSig,
			want:   map[string]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, ParseTransactionFlags(tt.txType, tt.flags))
		})
	}
}
