package clio

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	cliotypes "github.com/XRPLF/xrpl-go/xrpl/queries/clio/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestNFTHistoryRequest(t *testing.T) {
	t.Run("range selector", func(t *testing.T) {
		s := NFTHistoryRequest{
			NFTokenID:      "0000000000000000000000000000000000000000000000000000000000000000",
			LedgerIndexMin: 100,
			LedgerIndexMax: 200,
			Binary:         true,
			Forward:        true,
			Limit:          100,
			Marker:         "marker",
		}
		j := `{
	"nft_id": "0000000000000000000000000000000000000000000000000000000000000000",
	"ledger_index_min": 100,
	"ledger_index_max": 200,
	"binary": true,
	"forward": true,
	"limit": 100,
	"marker": "marker"
}`
		require.NoError(t, s.Validate())
		require.NoError(t, testutil.SerializeAndDeserialize(t, s, j))
	})

	t.Run("named point selector", func(t *testing.T) {
		s := NFTHistoryRequest{
			NFTokenID:   "0000000000000000000000000000000000000000000000000000000000000000",
			LedgerIndex: common.Validated,
		}
		j := `{
	"nft_id": "0000000000000000000000000000000000000000000000000000000000000000",
	"ledger_index": "validated"
}`
		require.NoError(t, s.Validate())
		require.NoError(t, testutil.SerializeAndDeserialize(t, s, j))
	})

	t.Run("numeric point selector, null, and invalid specifier", func(t *testing.T) {
		var numeric NFTHistoryRequest
		require.NoError(t, json.Unmarshal([]byte(`{"nft_id":"ABC","ledger_index":10}`), &numeric))
		require.Equal(t, common.LedgerIndex(10), numeric.LedgerIndex)

		existing := NFTHistoryRequest{NFTokenID: "KEEP", LedgerIndex: common.Closed}
		require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
		require.Equal(t, NFTHistoryRequest{NFTokenID: "KEEP", LedgerIndex: common.Closed}, existing)

		var withNullIndex NFTHistoryRequest
		require.NoError(t, json.Unmarshal([]byte(`{"nft_id":"ABC","ledger_index":null}`), &withNullIndex))
		require.Nil(t, withNullIndex.LedgerIndex)

		var bad NFTHistoryRequest
		require.ErrorIs(t, json.Unmarshal([]byte(`{"nft_id":"ABC","ledger_index":"unknown"}`), &bad), common.ErrInvalidLedgerSpecifier)

		var nilReq *NFTHistoryRequest
		var inv *json.InvalidUnmarshalError
		require.ErrorAs(t, nilReq.UnmarshalJSON([]byte(`{}`)), &inv)
	})
}

func TestNFTHistoryRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     *NFTHistoryRequest
		wantErr error
	}{
		{name: "nil request", req: nil, wantErr: cliotypes.ErrInvalidNFTHistoryRequest},
		{name: "point index only", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.LedgerIndex(10)}},
		{name: "point hash only", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerHash: "HASH"}},
		{name: "range only", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndexMin: 11, LedgerIndexMax: 20}},
		{name: "validated with -1 default bounds", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Validated, LedgerIndexMin: -1, LedgerIndexMax: -1}},
		{name: "min below -1 rejected", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Validated, LedgerIndexMin: -2}, wantErr: common.ErrInvalidLedgerRange},
		{name: "max below -1 rejected", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndexMax: -2}, wantErr: common.ErrInvalidLedgerRange},
		{name: "validated with concrete range rejected", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Validated, LedgerIndexMin: 11, LedgerIndexMax: 20}, wantErr: cliotypes.ErrNFTHistoryLedgerAndRange},
		{name: "reversed concrete bounds rejected", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndexMin: 20, LedgerIndexMax: 11}, wantErr: common.ErrInvalidLedgerRange},
		{name: "current rejected for clio", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Current}, wantErr: common.ErrUnsupportedClioLedgerSpecifier},
		{name: "closed rejected for clio", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Closed}, wantErr: common.ErrUnsupportedClioLedgerSpecifier},
		{name: "index with min", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.LedgerIndex(10), LedgerIndexMin: 11}, wantErr: cliotypes.ErrNFTHistoryLedgerAndRange},
		{name: "index with max", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.LedgerIndex(10), LedgerIndexMax: 20}, wantErr: cliotypes.ErrNFTHistoryLedgerAndRange},
		{name: "hash with min", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerHash: "HASH", LedgerIndexMin: 11}, wantErr: cliotypes.ErrNFTHistoryLedgerAndRange},
		{name: "hash with max", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerHash: "HASH", LedgerIndexMax: 20}, wantErr: cliotypes.ErrNFTHistoryLedgerAndRange},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestNFTHistoryResponseV2JSONAndBinary(t *testing.T) {
	payload := `{
  "nft_id": "00080000B4F4AFC5FBCBD76873F18006173D2193467D3EE70000099B00000000",
  "ledger_index_min": 1,
  "ledger_index_max": 100,
  "validated": true,
  "transactions": [
    {
      "close_time_iso": "2024-06-01T12:00:00Z",
      "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
      "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
      "ledger_index": 50,
      "meta": {"AffectedNodes": [], "TransactionIndex": 1, "TransactionResult": "tesSUCCESS", "nftoken_id": "00080000B4F4AFC5FBCBD76873F18006173D2193467D3EE70000099B00000000"},
      "tx_json": {"TransactionType": "NFTokenMint", "Account": "rIssuer"},
      "validated": true
    },
    {
      "date": 770472000,
      "ledger_index": 51,
      "meta_blob": "201C",
      "tx_blob": "120000",
      "validated": true
    }
  ]
}`

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got NFTHistoryResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Len(t, got.Transactions, 2)
	require.Equal(t, "2024-06-01T12:00:00Z", got.Transactions[0].CloseTimeISO)
	require.Equal(t, types.Hash256("E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"), got.Transactions[0].Hash)
	require.Equal(t, common.LedgerHash("842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"), got.Transactions[0].LedgerHash)
	require.Equal(t, "NFTokenMint", got.Transactions[0].TxJSON["TransactionType"])
	require.Equal(t, "tesSUCCESS", got.Transactions[0].Meta.TransactionResult)
	require.NotNil(t, got.Transactions[0].Meta.NFTokenID)
	require.Equal(t, types.NFTokenID("00080000B4F4AFC5FBCBD76873F18006173D2193467D3EE70000099B00000000"), *got.Transactions[0].Meta.NFTokenID)
	require.Equal(t, uint(770472000), got.Transactions[1].Date)
	require.Equal(t, "120000", got.Transactions[1].TxBlob)
	require.Equal(t, "201C", got.Transactions[1].MetaBlob)

	// Reusing NFTHistoryTransactions across JSON and binary pages clears stale fields.
	reused := got.Transactions[0]
	require.NoError(t, json.Unmarshal([]byte(`{"ledger_index":52,"meta_blob":"201C","tx_blob":"120000","validated":true}`), &reused))
	require.Empty(t, reused.Hash)
	require.Nil(t, reused.TxJSON)
	require.Empty(t, reused.Meta.TransactionResult)
	require.Nil(t, reused.Meta.NFTokenID)
	require.Equal(t, "120000", reused.TxBlob)
}
