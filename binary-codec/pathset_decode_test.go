package binarycodec

import (
	"strings"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	"github.com/stretchr/testify/require"
)

func TestMPTPathHopEncodeDecode(t *testing.T) {
	const (
		account   = "rsjFqp7jgizfFrfJRmAr7TQXY8E78TFFxr"
		hopIssuer = "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe"
	)
	mptID := "00000001" + strings.Repeat("AA", 20)

	_, hopIssuerBytes, err := addresscodec.DecodeClassicAddressToAccountID(hopIssuer)
	require.NoError(t, err)
	hopIssuerHex := hexutil.EncodeToUpperHex(hopIssuerBytes)
	matchingMPTID := "00000001" + hopIssuerHex

	baseTx := func(paths []any) map[string]any {
		return map[string]any{
			"TransactionType": "Payment",
			"Account":         account,
			"Destination":     hopIssuer,
			"Amount": map[string]any{
				"currency": "USD",
				"issuer":   hopIssuer,
				"value":    "1",
			},
			"Sequence":      uint32(1),
			"Fee":           "12",
			"SigningPubKey": "",
			"Flags":         uint32(0),
			"Paths":         paths,
		}
	}

	t.Run("round-trips an MPT path hop", func(t *testing.T) {
		encoded, err := Encode(baseTx([]any{[]any{map[string]any{"mpt_issuance_id": mptID}}}))
		require.NoError(t, err)

		decoded, err := Decode(encoded)
		require.NoError(t, err)
		require.Equal(t, account, decoded["Account"])
		require.Equal(t, []any{
			[]any{
				map[string]any{
					"mpt_issuance_id": mptID,
					"type":            64,
					"type_hex":        "0000000000000040",
				},
			},
		}, decoded["Paths"])
	})

	t.Run("round-trips an MPT path hop with matching issuer", func(t *testing.T) {
		encoded, err := Encode(baseTx([]any{[]any{map[string]any{
			"mpt_issuance_id": matchingMPTID,
			"issuer":          hopIssuer,
		}}}))
		require.NoError(t, err)

		decoded, err := Decode(encoded)
		require.NoError(t, err)
		require.Equal(t, []any{
			[]any{
				map[string]any{
					"mpt_issuance_id": matchingMPTID,
					"issuer":          hopIssuer,
					"type":            96,
					"type_hex":        "0000000000000060",
				},
			},
		}, decoded["Paths"])
	})

	t.Run("rejects MPT path hop with mismatched issuer", func(t *testing.T) {
		_, err := Encode(baseTx([]any{[]any{map[string]any{
			"mpt_issuance_id": mptID,
			"issuer":          hopIssuer,
		}}}))
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects hop with both currency and mpt_issuance_id", func(t *testing.T) {
		_, err := Encode(baseTx([]any{[]any{map[string]any{
			"currency":        "USD",
			"mpt_issuance_id": mptID,
		}}}))
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects empty path hop", func(t *testing.T) {
		_, err := Encode(baseTx([]any{[]any{
			map[string]any{"account": hopIssuer},
			map[string]any{},
		}}))
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects decoding a path hop type byte with an unknown bit set", func(t *testing.T) {
		blob, err := Encode(baseTx([]any{[]any{map[string]any{"account": hopIssuer}}}))
		require.NoError(t, err)

		hop := "01" + hopIssuerHex
		idx := strings.Index(blob, hop)
		require.Positive(t, idx)
		invalid := blob[:idx] + "80" + blob[idx+len(hop):]

		_, err = Decode(invalid)
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects decoding a PathSet missing the 0x00 terminator after an MPT hop", func(t *testing.T) {
		// Field header 0112 = Paths (type 18, field 1), followed by 0x40 + 24-byte MPT ID with no 0x00 terminator.
		_, err := Decode("011240" + mptID)
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects decoding a PathSet with a truncated MPT issuance ID", func(t *testing.T) {
		// Field header 0112 = Paths, followed by 0x40 and only 20 bytes instead of 24.
		_, err := Decode("011240" + mptID[:40])
		require.Error(t, err)
	})
}
