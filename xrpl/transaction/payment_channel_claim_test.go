package transaction

import (
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaymentChannelClaim_TxType(t *testing.T) {
	tx := &PaymentChannelClaim{}
	assert.Equal(t, PaymentChannelClaimTx, tx.TxType())
}

func TestPaymentChannelClaimFlags(t *testing.T) {
	tests := []struct {
		name     string
		setter   func(*PaymentChannelClaim)
		expected uint32
	}{
		{
			name: "pass - SetRenewFlag",
			setter: func(p *PaymentChannelClaim) {
				p.SetRenewFlag()
			},
			expected: TfRenew,
		},
		{
			name: "pass - SetCloseFlag",
			setter: func(p *PaymentChannelClaim) {
				p.SetCloseFlag()
			},
			expected: TfClose,
		},
		{
			name: "pass - SetRenewFlag and SetCloseFlag",
			setter: func(p *PaymentChannelClaim) {
				p.SetRenewFlag()
				p.SetCloseFlag()
			},
			expected: TfRenew | TfClose,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &PaymentChannelClaim{}
			tt.setter(p)
			assert.Equal(t, tt.expected, p.Flags)
		})
	}
}

func TestPaymentChannelClaim_Flatten(t *testing.T) {
	tests := []struct {
		name     string
		claim    PaymentChannelClaim
		expected string
	}{
		{
			name: "pass - PaymentChannelClaim with Channel",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PaymentChannelClaimTx,
				},
				Channel: types.Hash256("ABC123"),
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PaymentChannelClaim",
				"Channel": "ABC123"
			}`,
		},
		{
			name: "pass - PaymentChannelClaim with Balance and Amount",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PaymentChannelClaimTx,
				},
				Balance: types.XRPCurrencyAmount(1000),
				Amount:  types.XRPCurrencyAmount(2000),
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PaymentChannelClaim",
				"Balance": "1000",
				"Amount": "2000"
			}`,
		},
		{
			name: "pass - PaymentChannelClaim with Signature and PublicKey",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PaymentChannelClaimTx,
				},
				Signature: "ABCDEF",
				PublicKey: "123456",
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PaymentChannelClaim",
				"Signature": "ABCDEF",
				"PublicKey": "123456"
			}`,
		},
		{
			name: "pass - PaymentChannelClaim with all fields",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PaymentChannelClaimTx,
				},
				Channel:       types.Hash256("ABC123"),
				Balance:       types.XRPCurrencyAmount(1000),
				Amount:        types.XRPCurrencyAmount(2000),
				Signature:     "ABCDEF",
				PublicKey:     "123456",
				CredentialIDs: types.CredentialIDs{"1234567890abcdef"},
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PaymentChannelClaim",
				"Channel": "ABC123",
				"Balance": "1000",
				"Amount": "2000",
				"Signature": "ABCDEF",
				"PublicKey": "123456",
				"CredentialIDs": ["1234567890abcdef"]
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := testutil.CompareFlattenAndExpected(tt.claim.Flatten(), []byte(tt.expected))
			require.NoError(t, err)
		})
	}
}

func TestPaymentChannelClaim_Validate(t *testing.T) {
	tests := []struct {
		name        string
		claim       PaymentChannelClaim
		wantValid   bool
		wantErr     bool
		expectedErr error
	}{
		{
			name: "pass - all fields valid",
			claim: PaymentChannelClaim{
				BaseTx:        paymentChannelBaseTx(PaymentChannelClaimTx),
				Balance:       types.XRPCurrencyAmount(1000),
				Channel:       testPaymentChannelID,
				Signature:     "ABCDEF",
				PublicKey:     testPaymentChannelPublicKey,
				CredentialIDs: types.CredentialIDs{"1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"},
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - missing Account in BaseTx",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					TransactionType: PaymentChannelClaimTx,
				},
				Balance:   types.XRPCurrencyAmount(1000),
				Channel:   testPaymentChannelID,
				Signature: "ABCDEF",
				PublicKey: testPaymentChannelPublicKey,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidAccount,
		},
		{
			name: "fail - empty Channel",
			claim: PaymentChannelClaim{
				BaseTx: paymentChannelBaseTx(PaymentChannelClaimTx),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},
		{
			name: "fail - short Channel",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: "ABC123",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},
		{
			name: "fail - non-hex 64-char Channel",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: types.Hash256(strings.Repeat("G", 64)),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},
		{
			name: "fail - zero Channel",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: types.Hash256(strings.Repeat("0", 64)),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},
		{
			name: "pass - TfClose flag alone",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         testPaymentChannelAccount,
					TransactionType: PaymentChannelClaimTx,
					Flags:           TfClose,
				},
				Channel: testPaymentChannelID,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - TfRenew flag alone",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         testPaymentChannelAccount,
					TransactionType: PaymentChannelClaimTx,
					Flags:           TfRenew,
				},
				Channel: testPaymentChannelID,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - universal flags with TfClose",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         testPaymentChannelAccount,
					TransactionType: PaymentChannelClaimTx,
					Flags:           types.TfUniversal | TfClose,
				},
				Channel: testPaymentChannelID,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - unknown flag bit",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         testPaymentChannelAccount,
					TransactionType: PaymentChannelClaimTx,
					Flags:           1,
				},
				Channel: testPaymentChannelID,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidFlags,
		},
		{
			name: "fail - TfClose and TfRenew combined",
			claim: PaymentChannelClaim{
				BaseTx: BaseTx{
					Account:         testPaymentChannelAccount,
					TransactionType: PaymentChannelClaimTx,
					Flags:           TfClose | TfRenew,
				},
				Channel: testPaymentChannelID,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelClaimConflictingFlags,
		},
		{
			name: "fail - invalid Signature",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Signature: "INVALID_SIGNATURE",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidSignature,
		},
		{
			name: "pass - no Signature",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - invalid PublicKey",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				PublicKey: "INVALID",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidHexPublicKey,
		},
		{
			name: "fail - unsupported PublicKey prefix",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Balance:   types.XRPCurrencyAmount(1000),
				Signature: "ABCDEF",
				PublicKey: "32D2471DB72B27E3310F355BB33E339BF26F8392D5A93D3BC0FC3B566612DA0F0A",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidHexPublicKey,
		},
		{
			name: "fail - short hex PublicKey",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Balance:   types.XRPCurrencyAmount(1000),
				Signature: "ABCDEF",
				PublicKey: testPaymentChannelPublicKey[:64],
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidHexPublicKey,
		},
		{
			name: "fail - long hex PublicKey",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Balance:   types.XRPCurrencyAmount(1000),
				Signature: "ABCDEF",
				PublicKey: testPaymentChannelPublicKey + "00",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidHexPublicKey,
		},
		{
			name: "pass - compressed secp256k1 02 PublicKey",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Balance:   types.XRPCurrencyAmount(1000),
				Signature: "ABCDEF",
				PublicKey: "02" + testPaymentChannelPublicKey[2:],
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - Ed25519 PublicKey",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Balance:   types.XRPCurrencyAmount(1000),
				Signature: "ABCDEF",
				PublicKey: testPaymentChannelEdPublicKey,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - PublicKey without Signature",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				PublicKey: testPaymentChannelPublicKey,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - non-key hex PublicKey without Signature",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				PublicKey: "AA",
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - invalid CredentialIDs",
			claim: PaymentChannelClaim{
				BaseTx:        paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:       testPaymentChannelID,
				CredentialIDs: types.CredentialIDs{"invalid"},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidCredentialIDs,
		},

		// Balance and Amount

		{
			name: "pass - Balance without Amount",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Balance: types.XRPCurrencyAmount(10),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - Amount without Balance or Signature",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Amount:  types.XRPCurrencyAmount(10),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - Balance equal to Amount",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Balance: types.XRPCurrencyAmount(10),
				Amount:  types.XRPCurrencyAmount(10),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - Balance below Amount",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Balance: types.XRPCurrencyAmount(10),
				Amount:  types.XRPCurrencyAmount(20),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - Balance above Amount",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Balance: types.XRPCurrencyAmount(20),
				Amount:  types.XRPCurrencyAmount(10),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelClaimBalanceExceedsAmount,
		},
		{
			name: "pass - Balance at the native XRP limit",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Balance: types.XRPCurrencyAmount(currency.MaxNativeDrops),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - Balance above the native XRP limit",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Balance: types.XRPCurrencyAmount(currency.MaxNativeDrops) + 1,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelClaimInvalidBalance,
		},
		{
			name: "pass - Amount at the native XRP limit",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Amount:  types.XRPCurrencyAmount(currency.MaxNativeDrops),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - Amount above the native XRP limit",
			claim: PaymentChannelClaim{
				BaseTx:  paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel: testPaymentChannelID,
				Amount:  types.XRPCurrencyAmount(currency.MaxNativeDrops) + 1,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelClaimInvalidAmount,
		},
		{
			name: "fail - Signature without Balance",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Amount:    types.XRPCurrencyAmount(10),
				Signature: "ABCDEF",
				PublicKey: testPaymentChannelPublicKey,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelClaimSignatureRequiresBalance,
		},
		{
			name: "fail - Signature without PublicKey",
			claim: PaymentChannelClaim{
				BaseTx:    paymentChannelBaseTx(PaymentChannelClaimTx),
				Channel:   testPaymentChannelID,
				Balance:   types.XRPCurrencyAmount(10),
				Signature: "ABCDEF",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelClaimSignatureRequiresPublicKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.claim.Validate()
			require.Equal(t, tt.wantValid, valid)
			require.Equal(t, tt.wantErr, err != nil)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
