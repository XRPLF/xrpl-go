package common

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/stretchr/testify/require"
)

func TestValidateBookAsset(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		asset   ledger.Asset
		wantErr error
	}{
		{name: "xrp", asset: ledger.Asset{Currency: "XRP"}},
		{name: "xrp zero shorthand", asset: ledger.Asset{Currency: "0"}},
		{name: "xrp 40 hex zeros", asset: ledger.Asset{Currency: "0000000000000000000000000000000000000000"}},
		{name: "xrp with account zero classic", asset: ledger.Asset{Currency: "XRP", Issuer: "rrrrrrrrrrrrrrrrrrrrrhoLvTp"}},
		{name: "xrp with account zero hex", asset: ledger.Asset{Currency: "XRP", Issuer: "0000000000000000000000000000000000000000"}},
		{name: "xrp with non-zero issuer", asset: ledger.Asset{Currency: "XRP", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}, wantErr: ErrInvalidBookAsset},
		{name: "issued classic issuer", asset: ledger.Asset{Currency: "USD", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}},
		{name: "issued lowercase currency", asset: ledger.Asset{Currency: "usd", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}},
		{name: "issued hex issuer", asset: ledger.Asset{Currency: "USD", Issuer: "B5F762798A53D543A014CAF8B297CFF8F2F937E8"}},
		{name: "issued disallowed slash currency", asset: ledger.Asset{Currency: "A/B", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}, wantErr: ErrInvalidBookAsset},
		{name: "issued account zero hex issuer rejected", asset: ledger.Asset{Currency: "USD", Issuer: "0000000000000000000000000000000000000000"}, wantErr: ErrInvalidBookAsset},
		{name: "issued account zero classic issuer rejected", asset: ledger.Asset{Currency: "USD", Issuer: "rrrrrrrrrrrrrrrrrrrrrhoLvTp"}, wantErr: ErrInvalidBookAsset},
		{name: "issued missing issuer", asset: ledger.Asset{Currency: "USD"}, wantErr: ErrInvalidBookAsset},
		{name: "issued x-address rejected", asset: ledger.Asset{Currency: "USD", Issuer: "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2gYsjNFQLKYW33DzBm"}, wantErr: ErrInvalidBookAsset},
		{name: "empty asset", asset: ledger.Asset{}, wantErr: ErrInvalidBookAsset},
		{name: "mpt only", asset: ledger.Asset{MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB"}},
		{name: "mpt zero shorthand", asset: ledger.Asset{MPTIssuanceID: "0"}},
		{name: "mpt bad id", asset: ledger.Asset{MPTIssuanceID: "bad"}, wantErr: ErrInvalidBookAsset},
		{name: "mpt with currency", asset: ledger.Asset{MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB", Currency: "USD"}, wantErr: ErrConflictingBookAsset},
		{name: "mpt with issuer", asset: ledger.Asset{MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}, wantErr: ErrConflictingBookAsset},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBookAsset(tc.asset)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateBook(t *testing.T) {
	t.Parallel()
	usd := ledger.Asset{Currency: "USD", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}
	usdLower := ledger.Asset{Currency: "usd", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}
	usdHexCurrency := ledger.Asset{Currency: "0000000000000000000000005553440000000000", Issuer: "B5F762798A53D543A014CAF8B297CFF8F2F937E8"}
	xrp := ledger.Asset{Currency: "XRP"}
	xrpHex := ledger.Asset{Currency: "0000000000000000000000000000000000000000"}

	require.NoError(t, ValidateBook(xrp, usd))
	require.NoError(t, ValidateBook(usd, usdLower))
	require.ErrorIs(t, ValidateBook(xrp, xrp), ErrIdenticalBookAssets)
	require.ErrorIs(t, ValidateBook(xrp, xrpHex), ErrIdenticalBookAssets)
	require.ErrorIs(t, ValidateBook(usd, usdHexCurrency), ErrIdenticalBookAssets)

	err := ValidateBook(ledger.Asset{Currency: "USD"}, xrp)
	require.ErrorIs(t, err, ErrInvalidBookAsset)
	require.Contains(t, err.Error(), "taker_gets")

	err = ValidateBook(xrp, ledger.Asset{MPTIssuanceID: "0", Currency: "USD"})
	require.ErrorIs(t, err, ErrConflictingBookAsset)
	require.Contains(t, err.Error(), "taker_pays")
}
