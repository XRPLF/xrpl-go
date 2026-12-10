package v1

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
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
}
