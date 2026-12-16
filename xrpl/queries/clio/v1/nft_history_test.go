package v1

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

		var bad NFTHistoryRequest
		require.ErrorIs(t, json.Unmarshal([]byte(`{"nft_id":"ABC","ledger_index":"unknown"}`), &bad), common.ErrInvalidLedgerSpecifier)

		var nilReq *NFTHistoryRequest
		var inv *json.InvalidUnmarshalError
		require.ErrorAs(t, nilReq.UnmarshalJSON([]byte(`{}`)), &inv)
	})
}

func TestNFTHistoryRequestV1Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     *NFTHistoryRequest
		wantErr error
	}{
		{name: "nil request", req: nil, wantErr: cliotypes.ErrInvalidNFTHistoryRequest},
		{name: "point index only", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.LedgerIndex(10)}},
		{name: "range only", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndexMin: 11, LedgerIndexMax: 20}},
		{name: "validated with -1 default bounds", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Validated, LedgerIndexMin: -1, LedgerIndexMax: -1}},
		{name: "min below -1 rejected", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Validated, LedgerIndexMin: -2}, wantErr: common.ErrInvalidLedgerRange},
		{name: "validated with range rejected", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Validated, LedgerIndexMin: 11, LedgerIndexMax: 20}, wantErr: cliotypes.ErrNFTHistoryLedgerAndRange},
		{name: "reversed range rejected", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndexMin: 20, LedgerIndexMax: 11}, wantErr: common.ErrInvalidLedgerRange},
		{name: "index with min", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.LedgerIndex(10), LedgerIndexMin: 11}, wantErr: cliotypes.ErrNFTHistoryLedgerAndRange},
		{name: "closed rejected for clio", req: &NFTHistoryRequest{NFTokenID: "ABC", LedgerIndex: common.Closed}, wantErr: common.ErrUnsupportedClioLedgerSpecifier},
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

func TestNFTHistoryResponseV1BinaryMeta(t *testing.T) {
	payload := `{
  "nft_id": "00080000B4F4AFC5FBCBD76873F18006173D2193467D3EE70000099B00000000",
  "validated": true,
  "transactions": [
    {
      "date": 770472000,
      "ledger_index": 51,
      "meta": "201C00000000",
      "tx_blob": "120000",
      "validated": true
    },
    {
      "ledger_index": 52,
      "meta": {"AffectedNodes": [], "TransactionIndex": 1, "TransactionResult": "tesSUCCESS"},
      "tx": {"TransactionType": "NFTokenMint"},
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
	require.Equal(t, uint(770472000), got.Transactions[0].Date)
	require.Equal(t, "120000", got.Transactions[0].TxBlob)
	require.Equal(t, "201C00000000", got.Transactions[0].MetaBlob)
	require.Equal(t, "tesSUCCESS", got.Transactions[1].Meta.TransactionResult)
	require.Equal(t, "NFTokenMint", got.Transactions[1].Tx["TransactionType"])

	encoded, err := json.Marshal(got.Transactions[0])
	require.NoError(t, err)
	require.JSONEq(t, `{"date":770472000,"ledger_index":51,"meta":"201C00000000","tx_blob":"120000","validated":true}`, string(encoded))

	var nilTx *NFTHistoryTransactions
	var inv *json.InvalidUnmarshalError
	require.ErrorAs(t, nilTx.UnmarshalJSON([]byte(`{}`)), &inv)

	existing := NFTHistoryTransactions{LedgerIndex: 51, Validated: true}
	require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
	require.Equal(t, NFTHistoryTransactions{LedgerIndex: 51, Validated: true}, existing)
}
