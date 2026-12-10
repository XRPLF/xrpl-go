package transactions_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

var _ clientinternal.Request = (*transactions.EntryRequest)(nil)

func TestEntryRequestContract(t *testing.T) {
	req := &transactions.EntryRequest{
		LedgerIndex: common.Validated,
		TxHash:      "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
	}
	require.Equal(t, "transaction_entry", req.Method())
	require.Equal(t, version.RippledAPIV2, req.APIVersion())
	req.SetAPIVersion(2)
	require.Equal(t, 2, req.Version)
	require.NoError(t, req.Validate())

	empty := &transactions.EntryRequest{}
	require.ErrorIs(t, empty.Validate(), transactions.ErrNoTxHash)
}

func TestEntryResponseV2Decode(t *testing.T) {
	payload := `{
  "close_time_iso": "2024-06-01T12:00:00Z",
  "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54300932,
  "meta": {
    "AffectedNodes": [],
    "TransactionIndex": 2,
    "TransactionResult": "tesSUCCESS"
  },
  "tx_json": {
    "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
    "TransactionType": "Payment"
  },
  "validated": true
}`

	want := transactions.EntryResponse{
		CloseTimeISO: "2024-06-01T12:00:00Z",
		Hash:         types.Hash256("E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"),
		LedgerHash:   "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
		LedgerIndex:  54300932,
		Meta: transaction.TxObjMeta{
			AffectedNodes:     []transaction.AffectedNode{},
			TransactionIndex:  2,
			TransactionResult: "tesSUCCESS",
		},
		Tx: transaction.FlatTransaction{
			"Account":         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"TransactionType": "Payment",
		},
		Validated: true,
	}

	var gotJSON transactions.EntryResponse
	require.NoError(t, json.Unmarshal([]byte(payload), &gotJSON))
	require.Equal(t, want, gotJSON)

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var gotClient transactions.EntryResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
	require.Equal(t, want, gotClient)
}
