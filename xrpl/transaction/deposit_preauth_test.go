package transaction

import (
	"fmt"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestDepositPreauth_TxType(t *testing.T) {
	tx := &DepositPreauth{}
	require.Equal(t, DepositPreauthTx, tx.TxType())
}

func TestDepositPreauth_Flatten(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *DepositPreauth
		expected FlatTransaction
	}{
		{
			name: "pass - base transaction",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
			},
			expected: FlatTransaction{
				"Account":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"TransactionType": "DepositPreauth",
			},
		},
		{
			name: "pass - authorize",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
				Authorize: "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
			expected: FlatTransaction{
				"Account":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"TransactionType": "DepositPreauth",
				"Authorize":       "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
		},
		{
			name: "pass - unauthorize",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
				Unauthorize: "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
			expected: FlatTransaction{
				"Account":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"TransactionType": "DepositPreauth",
				"Unauthorize":     "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
		},
		{
			name: "pass - authorize credentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
			},
			expected: FlatTransaction{
				"Account":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"TransactionType": "DepositPreauth",
				"AuthorizeCredentials": []any{
					map[string]any{
						"Credential": map[string]any{
							"Issuer":         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
							"CredentialType": "6D795F63726564656E7469616C",
						},
					},
				},
			},
		},
		{
			name: "pass - unauthorize credentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
			},
			expected: FlatTransaction{
				"Account":         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"TransactionType": "DepositPreauth",
				"UnauthorizeCredentials": []any{
					map[string]any{
						"Credential": map[string]any{
							"Issuer":         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
							"CredentialType": "6D795F63726564656E7469616C",
						},
					},
				},
			},
		},
	}
	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			require.Equal(t, testcase.expected, testcase.tx.Flatten())
		})
	}
}

func TestDepositPreauth_Validate(t *testing.T) {
	issuerClassic := types.Address("rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de")
	issuerXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 0, false, false)
	require.NoError(t, err)
	issuerXAddr := types.Address(issuerXAddrStr)
	issuerTaggedXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 12345, true, false)
	require.NoError(t, err)
	issuerTaggedXAddr := types.Address(issuerTaggedXAddrStr)

	makeCreds := func(count int) []types.AuthorizeCredentialsWrapper {
		creds := make([]types.AuthorizeCredentialsWrapper, count)
		for i := range count {
			creds[i] = types.AuthorizeCredentialsWrapper{
				Credential: types.AuthorizeCredentials{
					Issuer:         issuerClassic,
					CredentialType: types.CredentialType(fmt.Sprintf("48656C6C%02X", i)),
				},
			}
		}
		return creds
	}

	testcases := []struct {
		name          string
		tx            *DepositPreauth
		expected      bool
		expectedErr   error
		expectedErrIs []error
	}{
		{
			name: "fail - base transaction missing account",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					TransactionType: DepositPreauthTx,
					Account:         "",
				},
			},
			expected:    false,
			expectedErr: ErrInvalidAccount,
		},
		{
			name: "fail - invalid authorize",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					TransactionType: DepositPreauthTx,
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
				Authorize: "invalid",
			},
			expected:    false,
			expectedErr: ErrDepositPreauthInvalidAuthorize,
		},
		{
			name: "fail - invalid unauthorize",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					TransactionType: DepositPreauthTx,
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
				Unauthorize: "invalid",
			},
			expected:    false,
			expectedErr: ErrDepositPreauthInvalidUnauthorize,
		},
		{
			name: "fail - must set only one field",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
			},
			expected:    false,
			expectedErr: ErrDepositPreauthMustSetOnlyOneField,
		},
		{
			name: "pass - authorize",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				Authorize: "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
			expected: true,
		},
		{
			name: "pass - unauthorize",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				Unauthorize: "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
			expected: true,
		},
		{
			name: "fail - invalid AuthorizeCredentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "invalid",
							CredentialType: types.CredentialType("48656C6C6F"), // hello
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidAuthorizeCredentials,
			expectedErrIs: []error{types.ErrInvalidCredentialIssuer},
		},
		{
			name: "fail - invalid UnauthorizeCredentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
							CredentialType: types.CredentialType("invalid"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidUnauthorizeCredentials,
			expectedErrIs: []error{types.ErrInvalidCredentialType},
		},
		{
			name: "fail - Authorize is the same as Account",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
					TransactionType: DepositPreauthTx,
				},
				Authorize: "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
			expected:    false,
			expectedErr: ErrDepositPreauthAuthorizeCannotBeSender,
		},
		{
			name: "fail - Unauthorize is the same as Account",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
					TransactionType: DepositPreauthTx,
				},
				Unauthorize: "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
			},
			expected:    false,
			expectedErr: ErrDepositPreauthUnauthorizeCannotBeSender,
		},
		{
			name: "pass - 8 distinct AuthorizeCredentials at max length",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: makeCreds(types.MaxCredentialsArraySize),
			},
			expected: true,
		},
		{
			name: "pass - 8 distinct UnauthorizeCredentials at max length",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				UnauthorizeCredentials: makeCreds(types.MaxCredentialsArraySize),
			},
			expected: true,
		},
		{
			name: "pass - different issuers with same CredentialType",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "fail - AuthorizeCredentials exceeds max length",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: makeCreds(types.MaxCredentialsArraySize + 1),
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidAuthorizeCredentials,
			expectedErrIs: []error{types.ErrInvalidCredentialCount},
		},
		{
			name: "fail - UnauthorizeCredentials exceeds max length",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				UnauthorizeCredentials: makeCreds(types.MaxCredentialsArraySize + 1),
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidUnauthorizeCredentials,
			expectedErrIs: []error{types.ErrInvalidCredentialCount},
		},
		{
			name: "fail - duplicate AuthorizeCredentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidAuthorizeCredentials,
			expectedErrIs: []error{types.ErrDuplicateCredentials},
		},
		{
			name: "fail - duplicate AuthorizeCredentials across classic and X-address",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerXAddr,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidAuthorizeCredentials,
			expectedErrIs: []error{types.ErrDuplicateCredentials},
		},
		{
			name: "fail - duplicate AuthorizeCredentials across hex case variants",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("48656c6c6f"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidAuthorizeCredentials,
			expectedErrIs: []error{types.ErrDuplicateCredentials},
		},
		{
			name: "fail - duplicate UnauthorizeCredentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerClassic,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerXAddr,
							CredentialType: types.CredentialType("48656c6c6f"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidUnauthorizeCredentials,
			expectedErrIs: []error{types.ErrDuplicateCredentials},
		},
		{
			name: "pass - untagged X-address issuer in AuthorizeCredentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerXAddr,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "pass - untagged X-address issuer in UnauthorizeCredentials",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerXAddr,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "fail - AuthorizeCredentials with ACCOUNT_ZERO issuer",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidAuthorizeCredentials,
			expectedErrIs: []error{types.ErrZeroCredentialIssuer, types.ErrInvalidCredentialIssuer, ErrZeroAccountID},
		},
		{
			name: "fail - UnauthorizeCredentials with ACCOUNT_ZERO issuer",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidUnauthorizeCredentials,
			expectedErrIs: []error{types.ErrZeroCredentialIssuer, types.ErrInvalidCredentialIssuer, ErrZeroAccountID},
		},
		{
			name: "fail - AuthorizeCredentials with tagged X-address issuer",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerTaggedXAddr,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidAuthorizeCredentials,
			expectedErrIs: []error{types.ErrCredentialIssuerTagNotAllowed, types.ErrInvalidCredentialIssuer, ErrAccountIDTagNotAllowed},
		},
		{
			name: "fail - UnauthorizeCredentials with tagged X-address issuer",
			tx: &DepositPreauth{
				BaseTx: BaseTx{
					Account:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					TransactionType: DepositPreauthTx,
				},
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         issuerTaggedXAddr,
							CredentialType: types.CredentialType("48656C6C6F"),
						},
					},
				},
			},
			expected:      false,
			expectedErr:   ErrDepositPreauthInvalidUnauthorizeCredentials,
			expectedErrIs: []error{types.ErrCredentialIssuerTagNotAllowed, types.ErrInvalidCredentialIssuer, ErrAccountIDTagNotAllowed},
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			valid, err := testcase.tx.Validate()
			require.Equal(t, testcase.expected, valid)
			if testcase.expectedErr != nil {
				require.ErrorIs(t, err, testcase.expectedErr)
				for _, target := range testcase.expectedErrIs {
					require.ErrorIs(t, err, target)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDepositPreauth_IsOnlyOneFieldSet(t *testing.T) {
	testcases := []struct {
		name     string
		dp       *DepositPreauth
		expected bool
	}{
		{
			name: "pass - only Authorize set",
			dp: &DepositPreauth{
				Authorize: "rAuthorize",
			},
			expected: true,
		},
		{
			name: "pass - only AuthorizeCredentials set",
			dp: &DepositPreauth{
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "pass - only Unauthorize set",
			dp: &DepositPreauth{
				Unauthorize: "rUnauthorize",
			},
			expected: true,
		},
		{
			name: "pass - only UnauthorizeCredentials set",
			dp: &DepositPreauth{
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
			},
			expected: true,
		},
		{
			name:     "fail - no fields set",
			dp:       &DepositPreauth{},
			expected: false,
		},
		{
			name: "fail - Authorize and AuthorizeCredentials set",
			dp: &DepositPreauth{
				Authorize: "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
			},
			expected: false,
		},
		{
			name: "fail - Authorize and Unauthorize set",
			dp: &DepositPreauth{
				Authorize:   "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
				Unauthorize: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
			},
			expected: false,
		},
		{
			name: "fail - AuthorizeCredentials and UnauthorizeCredentials set",
			dp: &DepositPreauth{
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
			},
			expected: false,
		},
		{
			name: "fail - all fields set",
			dp: &DepositPreauth{
				Authorize: "rAuthorize",
				AuthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
				Unauthorize: "rUnauthorize",
				UnauthorizeCredentials: []types.AuthorizeCredentialsWrapper{
					{
						Credential: types.AuthorizeCredentials{
							Issuer:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
			},
			expected: false,
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			result := testcase.dp.isOnlyOneFieldSet()
			require.Equal(t, testcase.expected, result)
		})
	}
}
