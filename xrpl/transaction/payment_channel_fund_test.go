package transaction

import (
	"strings"
	"testing"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	rippletime "github.com/XRPLF/xrpl-go/xrpl/time"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaymentChannelFund_TxType(t *testing.T) {
	tx := &PaymentChannelFund{}
	assert.Equal(t, PaymentChannelFundTx, tx.TxType())
}

func TestPaymentChannelFund_Flatten(t *testing.T) {
	tests := []struct {
		name     string
		tx       *PaymentChannelFund
		expected string
	}{
		{
			name: "pass - without Expiration",
			tx: &PaymentChannelFund{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PaymentChannelFundTx,
				},
				Channel: "ABC123",
				Amount:  types.XRPCurrencyAmount(200000),
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PaymentChannelFund",
				"Channel": "ABC123",
				"Amount":  "200000"
			}`,
		},
		{
			name: "pass - with Expiration",
			tx: &PaymentChannelFund{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PaymentChannelFundTx,
				},
				Channel:    "DEF456",
				Amount:     types.XRPCurrencyAmount(300000),
				Expiration: 543171558,
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PaymentChannelFund",
				"Channel": "DEF456",
				"Amount": "300000",
				"Expiration": 543171558
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := testutil.CompareFlattenAndExpected(tt.tx.Flatten(), []byte(tt.expected))
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestPaymentChannelFund_Validate(t *testing.T) {
	const fixedRippleNow uint32 = 1_000_000
	fixedNow := time.Unix(rippletime.RippleTimeToUnixSeconds(int64(fixedRippleNow)), 0)

	tests := []struct {
		name        string
		tx          *PaymentChannelFund
		wantValid   bool
		wantErr     bool
		expectedErr error
	}{
		{
			name: "pass - valid Transaction with future Expiration",
			tx: &PaymentChannelFund{
				BaseTx:     paymentChannelBaseTx(PaymentChannelFundTx),
				Channel:    testPaymentChannelID,
				Amount:     types.XRPCurrencyAmount(200000),
				Expiration: fixedRippleNow + 1,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - Expiration equal to current time",
			tx: &PaymentChannelFund{
				BaseTx:     paymentChannelBaseTx(PaymentChannelFundTx),
				Channel:    testPaymentChannelID,
				Amount:     types.XRPCurrencyAmount(200000),
				Expiration: fixedRippleNow,
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - Expiration one second before current time",
			tx: &PaymentChannelFund{
				BaseTx:     paymentChannelBaseTx(PaymentChannelFundTx),
				Channel:    testPaymentChannelID,
				Amount:     types.XRPCurrencyAmount(200000),
				Expiration: fixedRippleNow - 1,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidExpiration,
		},
		{
			name: "fail - invalid BaseTx, missing Account",
			tx: &PaymentChannelFund{
				BaseTx: BaseTx{
					TransactionType: PaymentChannelFundTx,
				},
				Channel:    testPaymentChannelID,
				Amount:     types.XRPCurrencyAmount(200000),
				Expiration: fixedRippleNow + 1,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidAccount,
		},
		{
			name: "fail - invalid Expiration",
			tx: &PaymentChannelFund{
				BaseTx:     paymentChannelBaseTx(PaymentChannelFundTx),
				Channel:    testPaymentChannelID,
				Amount:     types.XRPCurrencyAmount(300000),
				Expiration: 1, // Invalid expiration time
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidExpiration,
		},

		// Channel

		{
			name: "fail - empty Channel",
			tx: &PaymentChannelFund{
				BaseTx: paymentChannelBaseTx(PaymentChannelFundTx),
				Amount: types.XRPCurrencyAmount(200000),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},
		{
			name: "fail - short Channel",
			tx: &PaymentChannelFund{
				BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
				Channel: "ABC123",
				Amount:  types.XRPCurrencyAmount(200000),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},
		{
			name: "fail - non-hex 64-char Channel",
			tx: &PaymentChannelFund{
				BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
				Channel: types.Hash256(strings.Repeat("G", 64)),
				Amount:  types.XRPCurrencyAmount(200000),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},
		{
			name: "fail - zero Channel",
			tx: &PaymentChannelFund{
				BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
				Channel: types.Hash256(strings.Repeat("0", 64)),
				Amount:  types.XRPCurrencyAmount(200000),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidChannel,
		},

		// Amount

		{
			name: "fail - zero Amount",
			tx: &PaymentChannelFund{
				BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
				Channel: testPaymentChannelID,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelFundInvalidAmount,
		},
		{
			name: "pass - Amount of one drop",
			tx: &PaymentChannelFund{
				BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
				Channel: testPaymentChannelID,
				Amount:  types.XRPCurrencyAmount(1),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - Amount at the native XRP limit",
			tx: &PaymentChannelFund{
				BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
				Channel: testPaymentChannelID,
				Amount:  types.XRPCurrencyAmount(currency.MaxNativeDrops),
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "fail - Amount above the native XRP limit",
			tx: &PaymentChannelFund{
				BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
				Channel: testPaymentChannelID,
				Amount:  types.XRPCurrencyAmount(currency.MaxNativeDrops) + 1,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrPaymentChannelFundInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.tx.validateAt(fixedNow)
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

func TestPaymentChannelFund_ValidateCurrentTime(t *testing.T) {
	validTx := &PaymentChannelFund{
		BaseTx:  paymentChannelBaseTx(PaymentChannelFundTx),
		Channel: testPaymentChannelID,
		Amount:  types.XRPCurrencyAmount(200000),
	}
	valid, err := validTx.Validate()
	require.True(t, valid)
	require.NoError(t, err)

	expiredTx := &PaymentChannelFund{
		BaseTx:     paymentChannelBaseTx(PaymentChannelFundTx),
		Channel:    testPaymentChannelID,
		Amount:     types.XRPCurrencyAmount(200000),
		Expiration: 1,
	}
	valid, err = expiredTx.Validate()
	require.False(t, valid)
	require.ErrorIs(t, err, ErrInvalidExpiration)
}
