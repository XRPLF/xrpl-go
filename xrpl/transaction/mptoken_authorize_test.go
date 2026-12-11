package transaction

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestMPTokenAuthorize_TxType(t *testing.T) {
	tx := &MPTokenAuthorize{}
	require.Equal(t, MPTokenAuthorizeTx, tx.TxType())
}

func TestMPTokenAuthorize_Flatten(t *testing.T) {
	holder := types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh")
	tests := []struct {
		name     string
		tx       *MPTokenAuthorize
		expected string
	}{
		{
			name: "pass - BaseTx only MPTokenAuthorize",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
			},
			expected: `{
				"Account": "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
				"TransactionType": "MPTokenAuthorize",
				"MPTokenIssuanceID": "000004C463C52827307480341125DA0577DEFC38405B0E3E"
			}`,
		},
		{
			name: "pass - MPTokenAuthorize with Holder",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
				Holder:            &holder,
			},
			expected: `{
				"Account": "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2", 
				"TransactionType": "MPTokenAuthorize",
				"MPTokenIssuanceID": "000004C463C52827307480341125DA0577DEFC38405B0E3E",
				"Holder": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := testutil.CompareFlattenAndExpected(tt.tx.Flatten(), []byte(tt.expected)); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestMPTokenAuthorize_Validate(t *testing.T) {
	holder := types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh")
	accountHolder := types.Address("rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2")
	tests := []struct {
		name       string
		tx         *MPTokenAuthorize
		wantValid  bool
		wantErr    bool
		errMessage error
	}{
		{
			name: "fail - invalid Account",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         "invalid",
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "00002403C84A0A28E0190E208E982C352BBD5006600555CF",
			},
			wantValid:  false,
			wantErr:    true,
			errMessage: ErrInvalidAccount,
		},
		{
			name: "fail - empty MPTokenIssuanceID",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         accountHolder,
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "",
			},
			wantValid:  false,
			wantErr:    true,
			errMessage: ErrInvalidMPTokenIssuanceIDAuthorize,
		},
		{
			name: "fail - non-hex MPTokenIssuanceID",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         accountHolder,
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "not-a-hex-value!",
			},
			wantValid:  false,
			wantErr:    true,
			errMessage: ErrInvalidMPTokenIssuanceIDAuthorize,
		},
		{
			name: "fail - wrong length MPTokenIssuanceID",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         accountHolder,
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "1234",
			},
			wantValid:  false,
			wantErr:    true,
			errMessage: ErrInvalidMPTokenIssuanceIDAuthorize,
		},
		{
			name: "fail - invalid Holder",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         accountHolder,
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
				Holder:            new(types.Address("invalid")),
			},
			wantValid:  false,
			wantErr:    true,
			errMessage: ErrInvalidHolder,
		},
		{
			name: "fail - holder account conflict",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         accountHolder,
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
				Holder:            new(accountHolder),
			},
			wantValid:  false,
			wantErr:    true,
			errMessage: ErrHolderAccountConflict,
		},
		{
			name: "pass - valid without holder",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         accountHolder,
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
			},
			wantValid: true,
			wantErr:   false,
		},
		{
			name: "pass - valid with holder",
			tx: &MPTokenAuthorize{
				BaseTx: BaseTx{
					Account:         accountHolder,
					TransactionType: MPTokenAuthorizeTx,
				},
				MPTokenIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
				Holder:            new(holder),
			},
			wantValid: true,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.tx.Validate()
			if tt.wantErr {
				require.Error(t, err)
				require.ErrorIs(t, err, tt.errMessage)
				require.False(t, valid)
			} else {
				require.NoError(t, err)
				require.True(t, valid)
			}
		})
	}
}

func TestMPTokenAuthorize_Flags(t *testing.T) {
	tx := &MPTokenAuthorize{}

	tx.SetMPTUnauthorizeFlag()
	require.Equal(t, uint32(1), tx.Flags)
}
