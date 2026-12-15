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
		NFTokenTaxon: 1,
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
}
