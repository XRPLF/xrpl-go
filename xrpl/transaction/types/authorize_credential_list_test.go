package types

import (
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/stretchr/testify/require"
)

func TestAuthorizeCredentialList_Validate(t *testing.T) {
	issuerClassic := Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD")
	issuerXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 0, false, false)
	require.NoError(t, err)
	issuerXAddr := Address(issuerXAddrStr)
	issuerTaggedXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 7, true, false)
	require.NoError(t, err)
	issuerTaggedXAddr := Address(issuerTaggedXAddrStr)

	tests := []struct {
		name        string
		ac          AuthorizeCredentialList
		wantValid   bool
		wantErr     bool
		expectedErr error
	}{
		{
			name: "pass - valid credential list",
			ac: AuthorizeCredentialList{
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
						CredentialType: CredentialType("1234"),
					},
				},
			},
			wantValid:   true,
			wantErr:     false,
			expectedErr: nil,
		},
		{
			name:        "fail - empty credential list",
			ac:          AuthorizeCredentialList{},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrEmptyCredentials,
		},
		{
			name: "fail - invalid credential",
			ac: AuthorizeCredentialList{
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         issuerClassic,
						CredentialType: CredentialType("invalid"),
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrInvalidCredentialType,
		},
		{
			name: "fail - duplicated credential",
			ac: AuthorizeCredentialList{
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         issuerClassic,
						CredentialType: CredentialType("1234"),
					},
				},
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         issuerClassic,
						CredentialType: CredentialType("1234"),
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrDuplicateCredentials,
		},
		{
			name: "fail - duplicated credential across hex case and X-address",
			ac: AuthorizeCredentialList{
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         issuerClassic,
						CredentialType: CredentialType("abcd"),
					},
				},
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         issuerXAddr,
						CredentialType: CredentialType("ABCD"),
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrDuplicateCredentials,
		},
		{
			name: "fail - zero issuer",
			ac: AuthorizeCredentialList{
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
						CredentialType: CredentialType("1234"),
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: ErrZeroCredentialIssuer,
		},
		{
			name: "fail - tagged X-address issuer",
			ac: AuthorizeCredentialList{
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         issuerTaggedXAddr,
						CredentialType: CredentialType("1234"),
					},
				},
			},
			wantValid:   false,
			wantErr:     true,
			expectedErr: bctypes.ErrAccountIDTagNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ac.Validate()
			if tt.wantErr {
				require.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestAuthorizeCredentialList_Flatten(t *testing.T) {
	tests := []struct {
		name     string
		ac       AuthorizeCredentialList
		expected string
	}{
		{
			name: "pass - valid credential list",
			ac: AuthorizeCredentialList{
				AuthorizeCredential{
					Credential: Credential{
						Issuer:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
						CredentialType: CredentialType("1234"),
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flattened := tt.ac.Flatten()
			if flattened == nil {
				t.Errorf("expected flattened credential list, got nil")
			}
			if len(flattened) != 1 {
				t.Errorf("expected 1 credential, got %d", len(flattened))
			}
		})
	}
}
