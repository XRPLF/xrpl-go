package types

import (
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/stretchr/testify/require"
)

func TestCredential_Flatten(t *testing.T) {
	tests := []struct {
		name     string
		input    Credential
		expected map[string]any
	}{
		{
			name: "pass - empty credential",
			input: Credential{
				CredentialType: CredentialType(""),
				Issuer:         "",
			},
			expected: map[string]any{
				"Issuer":         "",
				"CredentialType": "",
			},
		},
		{
			name: "pass - valid credential",
			input: Credential{
				CredentialType: CredentialType("0123"),
				Issuer:         "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
			},
			expected: map[string]any{
				"Issuer":         "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
				"CredentialType": "0123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.input.Flatten())
		})
	}
}

func TestValidateCredentialList(t *testing.T) {
	issuerClassic := Address("rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe")
	issuerXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 0, false, false)
	require.NoError(t, err)
	issuerXAddr := Address(issuerXAddrStr)
	issuerTaggedXAddrStr, err := addresscodec.ClassicAddressToXAddress(issuerClassic.String(), 7, true, false)
	require.NoError(t, err)
	issuerTaggedXAddr := Address(issuerTaggedXAddrStr)

	extract := func(c Credential) (Address, CredentialType) {
		return c.Issuer, c.CredentialType
	}

	tests := []struct {
		name            string
		items           []Credential
		maxCount        int
		extract         func(Credential) (Address, CredentialType)
		expectedErr     error
		expectedErrIs   []error
		expectedContain string
	}{
		{
			name: "pass - valid credential list",
			items: []Credential{
				{Issuer: issuerClassic, CredentialType: "0123"},
				{Issuer: issuerClassic, CredentialType: "4567"},
			},
			maxCount: MaxCredentialsArraySize,
			extract:  extract,
		},
		{
			name:        "fail - non-positive maxCount (zero)",
			items:       []Credential{{Issuer: issuerClassic, CredentialType: "0123"}},
			maxCount:    0,
			extract:     extract,
			expectedErr: ErrInvalidCredentialCount,
		},
		{
			name:        "fail - negative maxCount",
			items:       []Credential{{Issuer: issuerClassic, CredentialType: "0123"}},
			maxCount:    -1,
			extract:     extract,
			expectedErr: ErrInvalidCredentialCount,
		},
		{
			name:        "fail - nil extractor callback",
			items:       []Credential{{Issuer: issuerClassic, CredentialType: "0123"}},
			maxCount:    MaxCredentialsArraySize,
			extract:     nil,
			expectedErr: ErrNilCredentialExtractor,
		},
		{
			name:        "fail - empty slice",
			items:       nil,
			maxCount:    MaxCredentialsArraySize,
			extract:     extract,
			expectedErr: ErrEmptyCredentials,
		},
		{
			name: "fail - count exceeds maxCount",
			items: []Credential{
				{Issuer: issuerClassic, CredentialType: "0123"},
				{Issuer: issuerClassic, CredentialType: "4567"},
			},
			maxCount:    1,
			extract:     extract,
			expectedErr: ErrInvalidCredentialCount,
		},
		{
			name: "fail - invalid issuer wraps decode error and index",
			items: []Credential{
				{Issuer: issuerClassic, CredentialType: "0123"},
				{Issuer: "invalid", CredentialType: "4567"},
			},
			maxCount:        MaxCredentialsArraySize,
			extract:         extract,
			expectedErr:     ErrInvalidCredentialIssuer,
			expectedErrIs:   []error{addresscodec.ErrInvalidAddressFormat},
			expectedContain: "credential 1:",
		},
		{
			name: "fail - zero issuer",
			items: []Credential{
				{Issuer: "rrrrrrrrrrrrrrrrrrrrrhoLvTp", CredentialType: "0123"},
			},
			maxCount:        MaxCredentialsArraySize,
			extract:         extract,
			expectedErr:     ErrZeroCredentialIssuer,
			expectedErrIs:   []error{ErrInvalidCredentialIssuer, ErrZeroAccountID},
			expectedContain: "credential 0:",
		},
		{
			name: "fail - tagged X-address issuer",
			items: []Credential{
				{Issuer: issuerTaggedXAddr, CredentialType: "0123"},
			},
			maxCount:        MaxCredentialsArraySize,
			extract:         extract,
			expectedErr:     ErrCredentialIssuerTagNotAllowed,
			expectedErrIs:   []error{ErrInvalidCredentialIssuer, bctypes.ErrAccountIDTagNotAllowed},
			expectedContain: "credential 0:",
		},
		{
			name: "fail - invalid credential type with index",
			items: []Credential{
				{Issuer: issuerClassic, CredentialType: "0123"},
				{Issuer: issuerClassic, CredentialType: "not-hex"},
			},
			maxCount:        MaxCredentialsArraySize,
			extract:         extract,
			expectedErr:     ErrInvalidCredentialType,
			expectedContain: "credential 1:",
		},
		{
			name: "fail - odd-length credential type with index",
			items: []Credential{
				{Issuer: issuerClassic, CredentialType: "0123"},
				{Issuer: issuerClassic, CredentialType: "ABC"},
			},
			maxCount:        MaxCredentialsArraySize,
			extract:         extract,
			expectedErr:     ErrInvalidCredentialType,
			expectedContain: "credential 1:",
		},
		{
			name: "fail - canonical duplicate reports index",
			items: []Credential{
				{Issuer: issuerClassic, CredentialType: "abcd"},
				{Issuer: issuerXAddr, CredentialType: "ABCD"},
			},
			maxCount:        MaxCredentialsArraySize,
			extract:         extract,
			expectedErr:     ErrDuplicateCredentials,
			expectedContain: "credential 1:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCredentialList(tt.items, tt.maxCount, tt.extract)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				for _, target := range tt.expectedErrIs {
					require.ErrorIs(t, err, target)
				}
				if tt.expectedContain != "" {
					require.ErrorContains(t, err, tt.expectedContain)
				}
				return
			}
			require.NoError(t, err)
		})
	}
}
