package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSigner_Flatten(t *testing.T) {
	tests := []struct {
		name     string
		signer   Signer
		expected map[string]any
	}{
		{
			name: "pass - populated signer",
			signer: Signer{
				SignerData: SignerData{
					Account:       "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					SigningPubKey: "0330E7FC9D56BB25D6893BA3F317AE5BCF33B3291BD63DB32654A313222F7FD020",
					TxnSignature:  "3045",
				},
			},
			expected: map[string]any{
				"Signer": map[string]any{
					"Account":       "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					"SigningPubKey": "0330E7FC9D56BB25D6893BA3F317AE5BCF33B3291BD63DB32654A313222F7FD020",
					"TxnSignature":  "3045",
				},
			},
		},
		{
			name: "pass - simulated signer keeps empty blobs",
			signer: Signer{
				SignerData: SignerData{
					Account: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				},
			},
			expected: map[string]any{
				"Signer": map[string]any{
					"Account":       "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					"SigningPubKey": "",
					"TxnSignature":  "",
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, test.signer.Flatten())
		})
	}
}
