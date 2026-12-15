package transaction

import (
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestPermissionedDomainDelete_TxType(t *testing.T) {
	tx := &PermissionedDomainDelete{}
	require.Equal(t, PermissionedDomainDeleteTx, tx.TxType())
}

func TestPermissionedDomainDelete_Flatten(t *testing.T) {
	tests := []struct {
		name     string
		tx       *PermissionedDomainDelete
		expected string
	}{
		{
			name: "valid transaction",
			tx: &PermissionedDomainDelete{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainDeleteTx,
				},
				DomainID: "domain123",
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PermissionedDomainDelete", 
				"DomainID": "domain123"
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

func TestPermissionedDomainDelete_Validate(t *testing.T) {
	validDomainID := "77D6234D074E505024D39C04C3F262997B773719AB29ACFA83119E4210328776"

	tests := []struct {
		name        string
		tx          *PermissionedDomainDelete
		wantValid   bool
		wantErr     bool
		expectedErr error
	}{
		{
			name: "pass - valid transaction",
			tx: &PermissionedDomainDelete{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainDeleteTx,
				},
				DomainID: validDomainID,
			},
			wantValid:   true,
			wantErr:     false,
			expectedErr: nil,
		},
		{
			name: "fail - missing DomainID",
			tx: &PermissionedDomainDelete{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainDeleteTx,
				},
				DomainID: "",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrMissingDomainID,
		},
		{
			name: "fail - non-hex DomainID",
			tx: &PermissionedDomainDelete{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainDeleteTx,
				},
				DomainID: strings.Repeat("z", 64),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidDomainID,
		},
		{
			name: "fail - short DomainID",
			tx: &PermissionedDomainDelete{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainDeleteTx,
				},
				DomainID: "ABC123",
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidDomainID,
		},
		{
			name: "fail - zero DomainID",
			tx: &PermissionedDomainDelete{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainDeleteTx,
				},
				DomainID: strings.Repeat("0", 64),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidDomainID,
		},
		{
			name: "fail - invalid base transaction (missing Account)",
			tx: &PermissionedDomainDelete{
				BaseTx: BaseTx{
					Account:         "",
					TransactionType: PermissionedDomainDeleteTx,
				},
				DomainID: validDomainID,
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidAccount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.tx.Validate()
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			}
			require.Equal(t, tt.wantValid, valid)
			require.Equal(t, tt.wantErr, err != nil)
		})
	}
}
