package common

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/stretchr/testify/require"
)

func TestValidateBookAsset(t *testing.T) {
	tests := []struct {
		name    string
		asset   ledger.Asset
		wantErr error
	}{
		{name: "xrp", asset: ledger.Asset{Currency: "XRP"}},
		{name: "issued classic issuer", asset: ledger.Asset{Currency: "USD", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}},
		{name: "issued hex issuer", asset: ledger.Asset{Currency: "USD", Issuer: "B5F762798A53D543A014CAF8B297CFF8F2F937E8"}},
		{name: "mpt only", asset: ledger.Asset{MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB"}},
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
