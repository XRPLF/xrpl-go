package binarycodec

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncodeForSigningClaim(t *testing.T) {
	const channel = "43904CBFCDCEC530B4037871F86EE90BF799DF8D2E0EA564BC8A3F332E4F5FB1"

	tt := []struct {
		description string
		input       map[string]any
		output      string
		expectedErr error
	}{
		{
			description: "successfully encode claim",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "1000",
			},
			output: "434C4D00" + channel + "00000000000003E8",
		},
		{
			description: "successfully encode claim with zero amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "0",
			},
			output: "434C4D00" + channel + "0000000000000000",
		},
		{
			description: "successfully encode claim with amount >= 2^56 (1e17 drops)",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "100000000000000000",
			},
			output: "434C4D00" + channel + "016345785D8A0000",
		},
		{
			description: "successfully encode claim with amount equal to 2^56",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "72057594037927936",
			},
			output: "434C4D00" + channel + "0100000000000000",
		},
		{
			description: "successfully encode claim containing inner 0x40 byte",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18014398509481984",
			},
			output: "434C4D00" + channel + "0040000000000000",
		},
		{
			description: "successfully encode claim with max uint64 amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18446744073709551615",
			},
			output: "434C4D00" + channel + "FFFFFFFFFFFFFFFF",
		},
		{
			description: "fail to encode claim - no channel",
			input: map[string]any{
				"Amount": "1000",
			},
			expectedErr: ErrSigningClaimFieldNotFound,
		},
		{
			description: "fail to encode claim - no amount",
			input: map[string]any{
				"Channel": channel,
			},
			expectedErr: ErrSigningClaimFieldNotFound,
		},
		{
			description: "fail to encode claim - IOU amount map",
			input: map[string]any{
				"Channel": channel,
				"Amount": map[string]any{
					"currency": "USD",
					"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
					"value":    "10",
				},
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - MPT amount map",
			input: map[string]any{
				"Channel": channel,
				"Amount": map[string]any{
					"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					"value":           "10",
				},
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - uint64 overflow (2^64)",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18446744073709551616",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - uint64 overflow (2^64 + 5)",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18446744073709551621",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "-1",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative zero string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "-0",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - leading plus",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "+10",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - empty string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - whitespace",
			input: map[string]any{
				"Channel": channel,
				"Amount":  " 5 ",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - underscore separator",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "1_000",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - hex string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "0x10",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - decimal string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "1.5",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - scientific notation string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "1e3",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - non-ASCII digits",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "١٢٣",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - integer amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  1000,
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - uint64 amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  uint64(math.MaxUint64),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - float64 amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  float64(1000),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - json.Number amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  json.Number("1000"),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - boolean amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  true,
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			got, err := EncodeForSigningClaim(tc.input)

			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.output, got)
			}
		})
	}
}
