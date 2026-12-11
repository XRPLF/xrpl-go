package transaction

import (
	"encoding/json"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestPathStep_Flatten(t *testing.T) {
	const (
		issuerAddress = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		mptIssuanceID = "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"
	)

	tests := []struct {
		name     string
		step     PathStep
		expected map[string]any
	}{
		{
			name:     "account only",
			step:     PathStep{Account: issuerAddress},
			expected: map[string]any{"account": issuerAddress},
		},
		{
			name:     "currency and issuer",
			step:     PathStep{Currency: "USD", Issuer: issuerAddress},
			expected: map[string]any{"currency": "USD", "issuer": issuerAddress},
		},
		{
			name:     "mpt_issuance_id only",
			step:     PathStep{MPTIssuanceID: mptIssuanceID},
			expected: map[string]any{"mpt_issuance_id": mptIssuanceID},
		},
		{
			name:     "mpt_issuance_id with issuer",
			step:     PathStep{MPTIssuanceID: mptIssuanceID, Issuer: issuerAddress},
			expected: map[string]any{"mpt_issuance_id": mptIssuanceID, "issuer": issuerAddress},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.step.Flatten())
		})
	}
}

func TestPathStep_JSONRoundTrip(t *testing.T) {
	const (
		issuerAddress = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		mptIssuanceID = "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"
	)

	input := PathStep{
		MPTIssuanceID: mptIssuanceID,
		Issuer:        issuerAddress,
	}

	raw, err := json.Marshal(input)
	require.NoError(t, err)
	require.JSONEq(t, `{"issuer":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","mpt_issuance_id":"00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"}`, string(raw))

	var decoded PathStep
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.Equal(t, input, decoded)
}

func TestPayment_MPTPathStepEncodeDecode(t *testing.T) {
	const (
		account       = "rsjFqp7jgizfFrfJRmAr7TQXY8E78TFFxr"
		issuerAddress = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		mptIssuanceID = "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"
	)

	tx := Payment{
		BaseTx: BaseTx{
			Account:         account,
			TransactionType: PaymentTx,
			Fee:             types.XRPCurrencyAmount(12),
			Sequence:        1,
		},
		Destination: issuerAddress,
		Amount: types.IssuedCurrencyAmount{
			Currency: "USD",
			Issuer:   issuerAddress,
			Value:    "1",
		},
		Paths: [][]PathStep{
			{
				{MPTIssuanceID: mptIssuanceID},
				{MPTIssuanceID: mptIssuanceID, Issuer: issuerAddress},
			},
		},
	}

	ok, err := tx.Validate()
	require.NoError(t, err)
	require.True(t, ok)

	encoded, err := binarycodec.Encode(tx.Flatten())
	require.NoError(t, err)

	decoded, err := binarycodec.Decode(encoded)
	require.NoError(t, err)
	require.Equal(t, []any{
		[]any{
			map[string]any{
				"mpt_issuance_id": mptIssuanceID,
				"type":            64,
				"type_hex":        "0000000000000040",
			},
			map[string]any{
				"mpt_issuance_id": mptIssuanceID,
				"issuer":          issuerAddress,
				"type":            96,
				"type_hex":        "0000000000000060",
			},
		},
	}, decoded["Paths"])
}
