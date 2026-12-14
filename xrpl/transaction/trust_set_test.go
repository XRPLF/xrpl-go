package transaction

import (
	"encoding/json"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestTrustSetSerialization(t *testing.T) {
	t.Parallel()

	limit := types.IssuedCurrencyAmount{
		Issuer:   "rsP3mgGb2tcYUrxiLFiHJiQXhsziegtwBc",
		Currency: "USD",
		Value:    "100",
	}
	flatLimit := map[string]any{
		"issuer":   "rsP3mgGb2tcYUrxiLFiHJiQXhsziegtwBc",
		"currency": "USD",
		"value":    "100",
	}
	jsonLimit := `"LimitAmount":{"issuer":"rsP3mgGb2tcYUrxiLFiHJiQXhsziegtwBc","currency":"USD","value":"100"}`

	tests := []struct {
		name     string
		tx       TrustSet
		wantJSON string
		wantFlat FlatTransaction
	}{
		{
			name:     "nil qualities omitted",
			tx:       TrustSet{LimitAmount: limit},
			wantJSON: `{"Account":"","TransactionType":"",` + jsonLimit + `}`,
			wantFlat: FlatTransaction{"TransactionType": "TrustSet", "LimitAmount": flatLimit},
		},
		{
			name:     "only QualityIn explicit zero encoded",
			tx:       TrustSet{LimitAmount: limit, QualityIn: new(uint32(0))},
			wantJSON: `{"Account":"","TransactionType":"",` + jsonLimit + `,"QualityIn":0}`,
			wantFlat: FlatTransaction{"TransactionType": "TrustSet", "LimitAmount": flatLimit, "QualityIn": uint32(0)},
		},
		{
			name:     "only QualityOut explicit zero encoded",
			tx:       TrustSet{LimitAmount: limit, QualityOut: new(uint32(0))},
			wantJSON: `{"Account":"","TransactionType":"",` + jsonLimit + `,"QualityOut":0}`,
			wantFlat: FlatTransaction{"TransactionType": "TrustSet", "LimitAmount": flatLimit, "QualityOut": uint32(0)},
		},
		{
			name:     "both qualities explicit zero encoded",
			tx:       TrustSet{LimitAmount: limit, QualityIn: new(uint32(0)), QualityOut: new(uint32(0))},
			wantJSON: `{"Account":"","TransactionType":"",` + jsonLimit + `,"QualityIn":0,"QualityOut":0}`,
			wantFlat: FlatTransaction{
				"TransactionType": "TrustSet",
				"LimitAmount":     flatLimit,
				"QualityIn":       uint32(0),
				"QualityOut":      uint32(0),
			},
		},
		{
			name: "nonzero qualities encoded",
			tx: TrustSet{
				BaseTx: BaseTx{
					Account:            "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
					TransactionType:    TrustSetTx,
					Fee:                types.XRPCurrencyAmount(12),
					Flags:              262144,
					Sequence:           12,
					LastLedgerSequence: 8007750,
				},
				LimitAmount: limit,
				QualityIn:   new(uint32(100)),
				QualityOut:  new(uint32(200)),
			},
			wantJSON: `{"Account":"rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1","TransactionType":"TrustSet","Fee":"12","Flags":262144,"Sequence":12,"LastLedgerSequence":8007750,` + jsonLimit + `,"QualityIn":100,"QualityOut":200}`,
			wantFlat: FlatTransaction{
				"Account":            "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
				"TransactionType":    "TrustSet",
				"Fee":                "12",
				"Flags":              uint32(262144),
				"Sequence":           uint32(12),
				"LastLedgerSequence": uint32(8007750),
				"LimitAmount":        flatLimit,
				"QualityIn":          uint32(100),
				"QualityOut":         uint32(200),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(tc.tx)
			require.NoError(t, err)
			require.JSONEq(t, tc.wantJSON, string(data))

			flat := tc.tx.Flatten()
			require.Equal(t, tc.wantFlat, flat)

			blob, err := binarycodec.Encode(flat)
			require.NoError(t, err)
			decoded, err := binarycodec.Decode(blob)
			require.NoError(t, err)
			require.Equal(t, map[string]any(tc.wantFlat), decoded)
		})
	}
}

func TestTrustSetFlags(t *testing.T) {
	tests := []struct {
		name     string
		setter   func(*TrustSet)
		expected uint32
	}{
		{
			name: "pass - SetSetAuthFlag",
			setter: func(ts *TrustSet) {
				ts.SetSetAuthFlag()
			},
			expected: TfSetAuth,
		},
		{
			name: "pass - SetSetNoRippleFlag",
			setter: func(ts *TrustSet) {
				ts.SetSetNoRippleFlag()
			},
			expected: TfSetNoRipple,
		},
		{
			name: "pass - SetClearNoRippleFlag",
			setter: func(ts *TrustSet) {
				ts.SetClearNoRippleFlag()
			},
			expected: TfClearNoRipple,
		},
		{
			name: "pass - SetSetfAuthFlag and SetSetNoRippleFlag",
			setter: func(ts *TrustSet) {
				ts.SetSetAuthFlag()
				ts.SetSetNoRippleFlag()
			},
			expected: TfSetAuth | TfSetNoRipple,
		},
		{
			name: "pass - SetSetfAuthFlag and SetClearNoRippleFlag",
			setter: func(ts *TrustSet) {
				ts.SetSetAuthFlag()
				ts.SetClearNoRippleFlag()
			},
			expected: TfSetAuth | TfClearNoRipple,
		},
		{
			name: "pass - SetSetFreezeFlag",
			setter: func(ts *TrustSet) {
				ts.SetSetFreezeFlag()
			},
			expected: TfSetFreeze,
		},
		{
			name: "pass - SetClearFreezeFlag",
			setter: func(ts *TrustSet) {
				ts.SetClearFreezeFlag()
			},
			expected: TfClearFreeze,
		},
		{
			name: "pass - All flags",
			setter: func(ts *TrustSet) {
				ts.SetSetAuthFlag()
				ts.SetSetNoRippleFlag()
				ts.SetClearNoRippleFlag()
				ts.SetSetFreezeFlag()
				ts.SetClearFreezeFlag()
				ts.SetSetDeepFreezeFlag()
				ts.SetClearDeepFreezeFlag()
			},
			expected: TfSetAuth | TfSetNoRipple | TfClearNoRipple | TfSetFreeze | TfClearFreeze | TfSetDeepFreeze | TfClearDeepFreeze,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := &TrustSet{}
			tt.setter(ts)
			if ts.Flags != tt.expected {
				t.Errorf("Expected Flags to be %d, got %d", tt.expected, ts.Flags)
			}
		})
	}
}

func TestTrustSetValidate(t *testing.T) {
	tests := []struct {
		name     string
		trustSet *TrustSet
		valid    bool
		err      error
	}{
		{
			name: "pass - valid TrustSet",
			trustSet: &TrustSet{
				BaseTx: BaseTx{
					Account:            "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
					TransactionType:    TrustSetTx,
					Fee:                types.XRPCurrencyAmount(12),
					Flags:              262144,
					Sequence:           12,
					LastLedgerSequence: 8007750,
				},
				LimitAmount: types.IssuedCurrencyAmount{
					Issuer:   "rsP3mgGb2tcYUrxiLFiHJiQXhsziegtwBc",
					Currency: "USD",
					Value:    "100",
				},
				QualityIn:  new(uint32(100)),
				QualityOut: new(uint32(200)),
			},
			valid: true,
		},
		{
			name: "fail - missing LimitAmount",
			trustSet: &TrustSet{
				BaseTx: BaseTx{
					Account:            "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
					TransactionType:    TrustSetTx,
					Fee:                types.XRPCurrencyAmount(12),
					Flags:              262144,
					Sequence:           12,
					LastLedgerSequence: 8007750,
				},
				QualityIn:  new(uint32(100)),
				QualityOut: new(uint32(200)),
			},
			valid: false,
		},
		{
			name: "fail - invalid LimitAmount",
			trustSet: &TrustSet{
				BaseTx: BaseTx{
					Account:            "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
					TransactionType:    TrustSetTx,
					Fee:                types.XRPCurrencyAmount(12),
					Flags:              262144,
					Sequence:           12,
					LastLedgerSequence: 8007750,
				},
				LimitAmount: types.IssuedCurrencyAmount{
					Issuer:   "r123",
					Currency: "USD",
				},
				QualityIn:  new(uint32(100)),
				QualityOut: new(uint32(200)),
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.trustSet.Validate()
			if valid != tt.valid {
				t.Errorf("Expected valid to be %v, got %v", tt.valid, valid)
			}
			if (err != nil && tt.valid) || (err == nil && !tt.valid) {
				t.Errorf("Got error: %v", err)
			}
		})
	}
}
