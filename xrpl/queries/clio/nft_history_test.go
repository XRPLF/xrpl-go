package clio

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestNFTHistoryRequest(t *testing.T) {
	s := NFTHistoryRequest{
		NFTokenID:      "0000000000000000000000000000000000000000000000000000000000000000",
		LedgerHash:     "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
		LedgerIndex:    common.Validated,
		LedgerIndexMin: 100,
		LedgerIndexMax: 200,
		Binary:         true,
		Forward:        true,
		Limit:          100,
		Marker:         "marker",
	}

	j := `{
	"nft_id": "0000000000000000000000000000000000000000000000000000000000000000",
	"ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
	"ledger_index": "validated",
	"ledger_index_min": 100,
	"ledger_index_max": 200,
	"binary": true,
	"forward": true,
	"limit": 100,
	"marker": "marker"
}`

	if err := testutil.Serialize(t, s, j); err != nil {
		t.Fatal(err)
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
      "meta": {"AffectedNodes": [], "TransactionIndex": 1, "TransactionResult": "tesSUCCESS"},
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
	require.Equal(t, uint(770472000), got.Transactions[1].Date)
	require.Equal(t, "120000", got.Transactions[1].TxBlob)
	require.Equal(t, "201C", got.Transactions[1].MetaBlob)
}
