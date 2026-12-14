package types

import (
	"fmt"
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

	tooManyCreds := make(AuthorizeCredentialList, MaxAcceptedCredentials+1)
	for i := range tooManyCreds {
		tooManyCreds[i] = AuthorizeCredential{
			Credential: Credential{
				Issuer:         issuerClassic,
				CredentialType: CredentialType(fmt.Sprintf("12%02X", i)),
			},
		}
	}

	tests := []struct {
		name          string
		ac            AuthorizeCredentialList
		wantErr       bool
		expectedErr   error
		expectedErrIs []error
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
			wantErr:     false,
			expectedErr: nil,
		},
		{
			name:        "fail - empty credential list",
			ac:          AuthorizeCredentialList{},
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
			wantErr:       true,
			expectedErr:   ErrZeroCredentialIssuer,
			expectedErrIs: []error{ErrInvalidCredentialIssuer, ErrZeroAccountID},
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
			wantErr:       true,
			expectedErr:   ErrCredentialIssuerTagNotAllowed,
			expectedErrIs: []error{ErrInvalidCredentialIssuer, bctypes.ErrAccountIDTagNotAllowed},
		},
		{
			name:        "fail - exceeds max credential count",
			ac:          tooManyCreds,
			wantErr:     true,
			expectedErr: ErrInvalidCredentialCount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ac.Validate()
			if tt.wantErr {
				require.ErrorIs(t, err, tt.expectedErr)
				for _, target := range tt.expectedErrIs {
					require.ErrorIs(t, err, target)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}

	t.Run("fail - nil receiver", func(t *testing.T) {
		var nilList *AuthorizeCredentialList
		require.ErrorIs(t, nilList.Validate(), ErrEmptyCredentials)
	})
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
