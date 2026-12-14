package types

import (
	"testing"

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
