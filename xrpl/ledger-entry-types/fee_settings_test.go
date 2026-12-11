package ledger

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestFeeSettings(t *testing.T) {
	tests := []struct {
		name        string
		feeSettings *FeeSettings
		expected    string
	}{
		{
			name: "pass - pre-XRPFees legacy fields",
			feeSettings: &FeeSettings{
				BaseFee:           "000000000000000A",
				Flags:             0,
				LedgerEntryType:   FeeSettingsEntry,
				ReferenceFeeUnits: new(uint32(10)),
				ReserveBase:       new(uint32(20000000)),
				ReserveIncrement:  new(uint32(5000000)),
			},
			expected: `{
	"Flags": 0,
	"LedgerEntryType": "FeeSettings",
	"BaseFee": "000000000000000A",
	"ReferenceFeeUnits": 10,
	"ReserveBase": 20000000,
	"ReserveIncrement": 5000000
}`,
		},
		{
			name: "pass - pre-XRPFees explicit zero legacy fields",
			feeSettings: &FeeSettings{
				BaseFee:           "0000000000000000",
				Flags:             0,
				LedgerEntryType:   FeeSettingsEntry,
				ReferenceFeeUnits: new(uint32(0)),
				ReserveBase:       new(uint32(0)),
				ReserveIncrement:  new(uint32(0)),
			},
			expected: `{
	"Flags": 0,
	"LedgerEntryType": "FeeSettings",
	"BaseFee": "0000000000000000",
	"ReferenceFeeUnits": 0,
	"ReserveBase": 0,
	"ReserveIncrement": 0
}`,
		},
		{
			name: "pass - post-XRPFees drops fields",
			feeSettings: &FeeSettings{
				Index:                 "4BC50C9B0D8515D3EAAE1E74B29A95804346C491EE1A95BF25E4AAB854A6A651",
				Flags:                 0,
				LedgerEntryType:       FeeSettingsEntry,
				BaseFeeDrops:          new(types.XRPCurrencyAmount(10)),
				ReserveBaseDrops:      new(types.XRPCurrencyAmount(1000000)),
				ReserveIncrementDrops: new(types.XRPCurrencyAmount(200000)),
			},
			expected: `{
	"index": "4BC50C9B0D8515D3EAAE1E74B29A95804346C491EE1A95BF25E4AAB854A6A651",
	"Flags": 0,
	"LedgerEntryType": "FeeSettings",
	"BaseFeeDrops": "10",
	"ReserveBaseDrops": "1000000",
	"ReserveIncrementDrops": "200000"
}`,
		},
		{
			name: "pass - post-XRPFees explicit zero drops fields",
			feeSettings: &FeeSettings{
				Flags:                 0,
				LedgerEntryType:       FeeSettingsEntry,
				BaseFeeDrops:          new(types.XRPCurrencyAmount(0)),
				ReserveBaseDrops:      new(types.XRPCurrencyAmount(0)),
				ReserveIncrementDrops: new(types.XRPCurrencyAmount(0)),
			},
			expected: `{
	"Flags": 0,
	"LedgerEntryType": "FeeSettings",
	"BaseFeeDrops": "0",
	"ReserveBaseDrops": "0",
	"ReserveIncrementDrops": "0"
}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := testutil.SerializeAndDeserialize(t, test.feeSettings, test.expected); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestFeeSettings_EntryType(t *testing.T) {
	s := &FeeSettings{}
	require.Equal(t, FeeSettingsEntry, s.EntryType())
}
