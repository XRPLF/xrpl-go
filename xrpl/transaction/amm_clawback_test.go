package transaction

import (
	"encoding/json"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestAMMClawback_TxType(t *testing.T) {
	tx := &AMMClawback{}
	require.Equal(t, AMMClawbackTx, tx.TxType())
}

func TestAMMClawback_Flatten(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *AMMClawback
		expected FlatTransaction
	}{
		{
			name: "pass - basic",
			tx: &AMMClawback{
				BaseTx: BaseTx{
					TransactionType: AMMClawbackTx,
				},
			},
			expected: FlatTransaction{
				"TransactionType": AMMClawbackTx.String(),
				"Asset2":          map[string]any{},
			},
		},
		{
			name: "pass - with holder",
			tx: &AMMClawback{
				BaseTx: BaseTx{
					TransactionType: AMMClawbackTx,
				},
				Holder: "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
			},
			expected: FlatTransaction{
				"TransactionType": AMMClawbackTx.String(),
				"Holder":          "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
				"Asset2":          map[string]any{},
			},
		},
		{
			name: "pass - with asset",
			tx: &AMMClawback{
				BaseTx: BaseTx{
					TransactionType: AMMClawbackTx,
				},
				Asset: types.IssuedCurrency{
					Currency: "USD",
					Issuer:   "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
				},
			},
			expected: FlatTransaction{
				"TransactionType": AMMClawbackTx.String(),
				"Asset": map[string]any{
					"currency": "USD",
					"issuer":   "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
				},
				"Asset2": map[string]any{},
			},
		},
		{
			name: "pass - with asset2 as xrp asset",
			tx: &AMMClawback{
				BaseTx: BaseTx{
					TransactionType: AMMClawbackTx,
				},
				Asset2: ledger.Asset{
					Currency: "XRP",
				},
			},
			expected: FlatTransaction{
				"TransactionType": AMMClawbackTx.String(),
				"Asset2": map[string]any{
					"currency": "XRP",
				},
			},
		},
		{
			name: "pass - with asset2 as issued asset",
			tx: &AMMClawback{
				BaseTx: BaseTx{
					TransactionType: AMMClawbackTx,
				},
				Asset2: ledger.Asset{
					Issuer:   "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
					Currency: "USD",
				},
			},
			expected: FlatTransaction{
				"TransactionType": AMMClawbackTx.String(),
				"Asset2": map[string]any{
					"currency": "USD",
					"issuer":   "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
				},
			},
		},
		{
			name: "pass - with asset2 as mpt asset",
			tx: &AMMClawback{
				BaseTx: BaseTx{
					TransactionType: AMMClawbackTx,
				},
				Asset2: ledger.Asset{
					MPTIssuanceID: "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC",
				},
			},
			expected: FlatTransaction{
				"TransactionType": AMMClawbackTx.String(),
				"Asset2": map[string]any{
					"mpt_issuance_id": "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC",
				},
			},
		},
		{
			name: "pass - with amount",
			tx: &AMMClawback{
				BaseTx: BaseTx{
					TransactionType: AMMClawbackTx,
				},
				Amount: types.IssuedCurrencyAmount{
					Issuer:   "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
					Currency: "USD",
					Value:    "100",
				},
			},
			expected: FlatTransaction{
				"TransactionType": AMMClawbackTx.String(),
				"Asset2":          map[string]any{},
				"Amount": map[string]any{
					"currency": "USD",
					"issuer":   "rWYkbWkCeg8dP6rXALnjgZSjjLyih5NXm",
					"value":    "100",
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

func TestAMMClawback_JSONAsset2Issues(t *testing.T) {
	tests := []struct {
		name      string
		asset2Raw string
		want      ledger.Asset
	}{
		{
			name:      "XRP issue object",
			asset2Raw: `{"currency":"XRP"}`,
			want:      ledger.Asset{Currency: "XRP"},
		},
		{
			name:      "IOU issue object",
			asset2Raw: `{"currency":"BAR","issuer":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}`,
			want:      ledger.Asset{Currency: "BAR", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"},
		},
		{
			name:      "MPT issue object",
			asset2Raw: `{"mpt_issuance_id":"00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"}`,
			want:      ledger.Asset{MPTIssuanceID: "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := `{
				"TransactionType": "AMMClawback",
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"Holder": "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
				"Asset": {"currency":"FOO","issuer":"rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"},
				"Asset2": ` + tt.asset2Raw + `
			}`

			var decoded AMMClawback
			require.NoError(t, json.Unmarshal([]byte(payload), &decoded))
			require.Equal(t, tt.want, decoded.Asset2)

			encoded, err := json.Marshal(decoded)
			require.NoError(t, err)
			var raw map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(encoded, &raw))
			require.JSONEq(t, tt.asset2Raw, string(raw["Asset2"]))
		})
	}

	t.Run("rejects drop string for Asset2", func(t *testing.T) {
		var decoded AMMClawback
		require.Error(t, json.Unmarshal([]byte(`{"TransactionType":"AMMClawback","Asset2":"1000"}`), &decoded))
	})
}

func TestAMMClawback_ValidateAsset2(t *testing.T) {
	baseTx := func(asset2 ledger.Asset) *AMMClawback {
		return &AMMClawback{
			BaseTx: BaseTx{
				Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				TransactionType: AMMClawbackTx,
			},
			Holder: "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
			Asset: types.IssuedCurrency{
				Currency: "USD",
				Issuer:   "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			},
			Asset2: asset2,
		}
	}

	for _, tt := range []struct {
		name    string
		asset2  ledger.Asset
		wantErr error
	}{
		{name: "valid XRP", asset2: ledger.Asset{Currency: "XRP"}},
		{name: "valid hex zero XRP", asset2: ledger.Asset{Currency: "0000000000000000000000000000000000000000"}},
		{name: "valid IOU", asset2: ledger.Asset{Currency: "BAR", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}},
		{name: "valid mixed-case xrP IOU", asset2: ledger.Asset{Currency: "xrP", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}},
		{name: "valid lowercase xrp IOU", asset2: ledger.Asset{Currency: "xrp", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}},
		{name: "valid MPT", asset2: ledger.Asset{MPTIssuanceID: "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"}},
		{name: "missing Asset2", asset2: ledger.Asset{}, wantErr: ErrInvalidAssetFields},
		{name: "invalid Asset2 issuer", asset2: ledger.Asset{Currency: "BAR", Issuer: "bad"}, wantErr: ErrInvalidAssetIssuer},
		{name: "invalid mixed-case xrP without issuer", asset2: ledger.Asset{Currency: "xrP"}, wantErr: ErrInvalidAssetIssuer},
		{name: "invalid XRP with whitespace issuer", asset2: ledger.Asset{Currency: "XRP", Issuer: " "}, wantErr: ErrInvalidAssetIssuer},
		{name: "invalid hex zero XRP with issuer", asset2: ledger.Asset{Currency: "0000000000000000000000000000000000000000", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}, wantErr: ErrInvalidAssetIssuer},
		{name: "invalid hex zero XRP with whitespace issuer", asset2: ledger.Asset{Currency: "0000000000000000000000000000000000000000", Issuer: " "}, wantErr: ErrInvalidAssetIssuer},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := baseTx(tt.asset2).Validate()
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantErr == nil, ok)
		})
	}
}

func TestAMMClawback_ValidateClawTwoAssets(t *testing.T) {
	const (
		issuerAccount    = "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"
		differentAccount = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
	)

	equivalentXAddr, err := addresscodec.ClassicAddressToXAddress(issuerAccount, 0, false, false)
	require.NoError(t, err)

	buildTx := func(flags uint32, asset2 ledger.Asset) *AMMClawback {
		return &AMMClawback{
			BaseTx: BaseTx{
				Account:         issuerAccount,
				TransactionType: AMMClawbackTx,
				Flags:           flags,
			},
			Holder: "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
			Asset: types.IssuedCurrency{
				Currency: "USD",
				Issuer:   issuerAccount,
			},
			Asset2: asset2,
		}
	}

	for _, tt := range []struct {
		name    string
		flags   uint32
		asset2  ledger.Asset
		wantErr error
	}{
		{
			name:   "valid TfClawTwoAssets with matching IOU Asset2 issuer",
			flags:  TfClawTwoAssets,
			asset2: ledger.Asset{Currency: "EUR", Issuer: issuerAccount},
		},
		{
			name:   "valid TfClawTwoAssets with equivalent X-address Asset2 issuer",
			flags:  TfClawTwoAssets,
			asset2: ledger.Asset{Currency: "EUR", Issuer: types.Address(equivalentXAddr)},
		},
		{
			name:   "valid TfClawTwoAssets with MPT Asset2",
			flags:  TfClawTwoAssets,
			asset2: ledger.Asset{MPTIssuanceID: "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"},
		},
		{
			name:   "valid without TfClawTwoAssets when Asset2 issuer differs",
			flags:  0,
			asset2: ledger.Asset{Currency: "EUR", Issuer: differentAccount},
		},
		{
			name:    "fail TfClawTwoAssets when Asset2 issuer differs from Account",
			flags:   TfClawTwoAssets,
			asset2:  ledger.Asset{Currency: "EUR", Issuer: differentAccount},
			wantErr: ErrInvalidAssetIssuer,
		},
		{
			name:    "fail TfClawTwoAssets when Asset2 is native XRP",
			flags:   TfClawTwoAssets,
			asset2:  ledger.Asset{Currency: "XRP"},
			wantErr: ErrInvalidAssetIssuer,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := buildTx(tt.flags, tt.asset2).Validate()
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantErr == nil, ok)
		})
	}
}
