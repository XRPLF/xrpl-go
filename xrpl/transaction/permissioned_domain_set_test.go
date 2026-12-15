package transaction

import (
	"fmt"
	"strings"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

// TestPermissionedDomainSet_TxType ensures the transaction type is set correctly.
func TestPermissionedDomainSet_TxType(t *testing.T) {
	tx := &PermissionedDomainSet{}
	require.Equal(t, PermissionedDomainSetTx, tx.TxType())
}

// TestPermissionedDomainSet_Flatten verifies the flattened output of the transaction.
func TestPermissionedDomainSet_Flatten(t *testing.T) {
	tests := []struct {
		name     string
		tx       *PermissionedDomainSet
		expected string
	}{
		{
			name: "pass - without DomainID",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						// Using a sample issuer and credential type.
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"AcceptedCredentials": [
					{
						"Credential": {
							"Issuer": "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							"CredentialType": "1234"
						}
					}
				],
				"TransactionType": "PermissionedDomainSet"
			}`,
		},
		{
			name: "pass - with DomainID and multiple credentials",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				DomainID: "domain123",
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rIssuer2",
							CredentialType: types.CredentialType("abcd"),
						},
					},
					{
						Credential: types.Credential{
							Issuer:         "rIssuer3",
							CredentialType: types.CredentialType("ef01"),
						},
					},
				},
			},
			expected: `{
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TransactionType": "PermissionedDomainSet",
				"DomainID": "domain123",
				"AcceptedCredentials": [
					{
						"Credential": {
							"Issuer": "rIssuer2",
							"CredentialType": "abcd"
						}
					},
					{
						"Credential": {
							"Issuer": "rIssuer3",
							"CredentialType": "ef01"
						}
					}
				]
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

// TestPermissionedDomainSet_Validate checks various cases for validating the transaction.
func TestPermissionedDomainSet_Validate(t *testing.T) {
	issuerClassic := types.Address("rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF")
	issuerXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 0, false, false)
	require.NoError(t, err)
	issuerXAddr := types.Address(issuerXAddrStr)
	issuerTaggedXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 42, true, false)
	require.NoError(t, err)
	issuerTaggedXAddr := types.Address(issuerTaggedXAddrStr)

	makeAcceptedCreds := func(count int) types.AuthorizeCredentialList {
		creds := make(types.AuthorizeCredentialList, count)
		for i := range count {
			creds[i] = types.AuthorizeCredential{
				Credential: types.Credential{
					Issuer:         issuerClassic,
					CredentialType: types.CredentialType(fmt.Sprintf("48656C6C%02X", i)),
				},
			}
		}
		return creds
	}

	tests := []struct {
		name          string
		tx            *PermissionedDomainSet
		wantValid     bool
		wantErr       bool
		expectedErr   error
		expectedErrIs []error
	}{
		{
			name: "pass - valid transaction",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   true,
			wantErr:     false,
			expectedErr: nil,
		},
		{
			name: "fail - missing BaseTx Account",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidAccount,
		},
		{
			name: "fail - empty credentials list",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: types.AuthorizeCredentialList{},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: types.ErrEmptyCredentials,
		},
		{
			name: "fail - duplicate credentials",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: types.AuthorizeCredentialList{
					types.AuthorizeCredential{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
					types.AuthorizeCredential{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: types.ErrDuplicateCredentials,
		},
		{
			name: "fail - invalid credential (empty issuer)",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: types.ErrInvalidCredentialIssuer,
		},
		{
			name: "fail - invalid credential type",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("invalid"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: types.ErrInvalidCredentialType,
		},
		{
			name: "pass - valid transaction with DomainID",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				DomainID: "77D6234D074E505024D39C04C3F262997B773719AB29ACFA83119E4210328776",
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   true,
			wantErr:     false,
			expectedErr: nil,
		},
		{
			name: "fail - non-hex DomainID",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				DomainID: strings.Repeat("Z", 64),
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidDomainID,
		},
		{
			name: "fail - short DomainID",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				DomainID: "ABC123",
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidDomainID,
		},
		{
			name: "fail - zero DomainID",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				DomainID: strings.Repeat("0", 64),
				AcceptedCredentials: []types.AuthorizeCredential{
					{
						Credential: types.Credential{
							Issuer:         "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidDomainID,
		},
		{
			name: "fail - duplicate credentials across hex case variants",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: types.AuthorizeCredentialList{
					{
						Credential: types.Credential{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("abcd"),
						},
					},
					{
						Credential: types.Credential{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("ABCD"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: types.ErrDuplicateCredentials,
		},
		{
			name: "fail - duplicate credentials across classic and X-address",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: types.AuthorizeCredentialList{
					{
						Credential: types.Credential{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("1234"),
						},
					},
					{
						Credential: types.Credential{
							Issuer:         issuerXAddr,
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: types.ErrDuplicateCredentials,
		},
		{
			name: "fail - zero issuer in AcceptedCredentials",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: types.AuthorizeCredentialList{
					{
						Credential: types.Credential{
							Issuer:         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:     false,
			wantErr:       true,
			expectedErr:   types.ErrZeroCredentialIssuer,
			expectedErrIs: []error{types.ErrInvalidCredentialIssuer, ErrZeroAccountID},
		},
		{
			name: "pass - 10 distinct AcceptedCredentials at max length",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: makeAcceptedCreds(types.MaxAcceptedCredentials),
			},
			wantValid:   true,
			wantErr:     false,
			expectedErr: nil,
		},
		{
			name: "fail - 11 AcceptedCredentials exceeds max length",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: makeAcceptedCreds(types.MaxAcceptedCredentials + 1),
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: types.ErrInvalidCredentialCount,
		},
		{
			name: "fail - tagged X-address issuer in AcceptedCredentials",
			tx: &PermissionedDomainSet{
				BaseTx: BaseTx{
					Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					TransactionType: PermissionedDomainSetTx,
				},
				AcceptedCredentials: types.AuthorizeCredentialList{
					{
						Credential: types.Credential{
							Issuer:         issuerTaggedXAddr,
							CredentialType: types.CredentialType("1234"),
						},
					},
				},
			},
			wantValid:     false,
			wantErr:       true,
			expectedErr:   types.ErrCredentialIssuerTagNotAllowed,
			expectedErrIs: []error{types.ErrInvalidCredentialIssuer, ErrAccountIDTagNotAllowed},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.tx.Validate()
			require.Equal(t, tt.wantValid, valid)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			}
			for _, target := range tt.expectedErrIs {
				require.ErrorIs(t, err, target)
			}
			require.Equal(t, tt.wantErr, err != nil)
		})
	}
}
