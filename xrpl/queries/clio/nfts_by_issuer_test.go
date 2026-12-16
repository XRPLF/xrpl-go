package clio

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	cliotypes "github.com/XRPLF/xrpl-go/xrpl/queries/clio/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestNFTsByIssuerRequest(t *testing.T) {
	taxon := uint32(1)
	s := NFTsByIssuerRequest{
		Issuer:      "abc",
		LedgerIndex: common.Validated,
		Marker:      "123",
		Limit:       10,
		NftTaxon:    &taxon,
	}

	j := `{
	"issuer": "abc",
	"ledger_index": "validated",
	"marker": "123",
	"limit": 10,
	"nft_taxon": 1
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}

	var numeric NFTsByIssuerRequest
	require.NoError(t, json.Unmarshal([]byte(`{"issuer":"abc","ledger_index":42}`), &numeric))
	require.Equal(t, common.LedgerIndex(42), numeric.LedgerIndex)

	var bad NFTsByIssuerRequest
	require.ErrorIs(t, json.Unmarshal([]byte(`{"issuer":"abc","ledger_index":"unknown"}`), &bad), common.ErrInvalidLedgerSpecifier)

	existing := NFTsByIssuerRequest{Issuer: "KEEP", LedgerIndex: common.Closed}
	require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
	require.Equal(t, NFTsByIssuerRequest{Issuer: "KEEP", LedgerIndex: common.Closed}, existing)

	var nilReq *NFTsByIssuerRequest
	var inv *json.InvalidUnmarshalError
	require.ErrorAs(t, nilReq.UnmarshalJSON([]byte(`{}`)), &inv)

	require.ErrorIs(t, nilReq.Validate(), cliotypes.ErrInvalidNFTsByIssuerRequest)
	require.NoError(t, (&NFTsByIssuerRequest{Issuer: "abc", LedgerIndex: common.Validated}).Validate())
	require.NoError(t, (&NFTsByIssuerRequest{Issuer: "abc", LedgerIndex: common.LedgerIndex(42)}).Validate())
	require.ErrorIs(t, (&NFTsByIssuerRequest{Issuer: "abc", LedgerIndex: common.Current}).Validate(), common.ErrUnsupportedClioLedgerSpecifier)
	require.ErrorIs(t, (&NFTsByIssuerRequest{Issuer: "abc", LedgerIndex: common.Closed}).Validate(), common.ErrUnsupportedClioLedgerSpecifier)
}

func TestNFTsByIssuerRequestExplicitZeroTaxon(t *testing.T) {
	zeroTaxon := uint32(0)
	s := NFTsByIssuerRequest{
		Issuer:     "rIssuer",
		LedgerHash: "ABCDEF",
		NftTaxon:   &zeroTaxon,
	}

	j := `{
	"issuer": "rIssuer",
	"ledger_hash": "ABCDEF",
	"nft_taxon": 0
}`
	require.NoError(t, testutil.Serialize(t, s, j))
}

func TestNFTsByIssuerResponse(t *testing.T) {
	taxon := uint32(1)
	s := NFTsByIssuerResponse{
		Issuer:      "abc",
		LedgerIndex: 99,
		NFTs: []cliotypes.NFToken{
			{
				NFTokenID:       "123",
				LedgerIndex:     1,
				Owner:           "abc",
				IsBurned:        false,
				Flags:           0,
				TransferFee:     0,
				Issuer:          "abc",
				NFTokenTaxon:    1,
				NFTokenSequence: 7,
				URI:             "abc",
			},
		},
		Marker:       "123",
		Limit:        10,
		NFTokenTaxon: &taxon,
		Validated:    true,
	}

	j := `{
	"issuer": "abc",
	"ledger_index": 99,
	"nfts": [
		{
			"nft_id": "123",
			"ledger_index": 1,
			"owner": "abc",
			"is_burned": false,
			"flags": 0,
			"transfer_fee": 0,
			"issuer": "abc",
			"nft_taxon": 1,
			"nft_serial": 7,
			"uri": "abc"
		}
	],
	"marker": "123",
	"limit": 10,
	"nft_taxon": 1,
	"validated": true
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(j))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))
	var got NFTsByIssuerResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, s, got)

	t.Run("preserves explicit zero taxon and empty uri", func(t *testing.T) {
		zeroTaxon := uint32(0)
		resp := NFTsByIssuerResponse{
			Issuer: "rIssuer",
			NFTs: []cliotypes.NFToken{
				{NFTokenID: "123", URI: ""},
			},
			NFTokenTaxon: &zeroTaxon,
			Validated:    false,
		}
		encoded, err := json.Marshal(resp)
		require.NoError(t, err)
		require.Contains(t, string(encoded), `"nft_taxon":0`)
		require.Contains(t, string(encoded), `"uri":""`)
		require.Contains(t, string(encoded), `"validated":false`)
	})
}
