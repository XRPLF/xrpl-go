package v1

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestAccountTransactionsRequest(t *testing.T) {
	s := TransactionsRequest{
		Account: "abc",
		Delegate: &accounttypes.DelegateFilter{
			DelegateFilter: accounttypes.DelegateFilterActor,
			CounterParty:   "rDelegate",
		},
		LedgerIndexMin: 100,
		LedgerIndexMax: 120,
		LedgerHash:     "def",
		LedgerIndex:    common.LedgerIndex(10),
		Marker:         "123",
	}

	j := `{
	"account": "abc",
	"delegate": {
		"delegate_filter": "actor",
		"counter_party": "rDelegate"
	},
	"ledger_index_min": 100,
	"ledger_index_max": 120,
	"ledger_hash": "def",
	"ledger_index": 10,
	"marker": "123"
}`

	require.NoError(t, s.Validate())
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}

	invalid := TransactionsRequest{
		Account:  "abc",
		Delegate: &accounttypes.DelegateFilter{DelegateFilter: "bad"},
	}
	require.ErrorIs(t, invalid.Validate(), accounttypes.ErrInvalidDelegateFilter)
}

func TestAccountTransactionsV1BinaryMeta(t *testing.T) {
	payload := `{
  "account": "rAccount",
  "ledger_index_min": 1,
  "ledger_index_max": 100,
  "limit": 10,
  "validated": true,
  "transactions": [
    {
      "ledger_index": 50,
      "meta": "201C0000",
      "tx_blob": "120000",
      "validated": true
    },
    {
      "ledger_index": 51,
      "meta": {"AffectedNodes": [], "TransactionIndex": 1, "TransactionResult": "tesSUCCESS"},
      "tx": {"TransactionType": "Payment"},
      "validated": true
    }
  ]
}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got TransactionsResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Len(t, got.Transactions, 2)
	require.Equal(t, "120000", got.Transactions[0].TxBlob)
	require.Equal(t, "201C0000", got.Transactions[0].MetaBlob)
	require.Equal(t, "tesSUCCESS", got.Transactions[1].Meta.TransactionResult)
	require.Equal(t, "Payment", got.Transactions[1].Tx["TransactionType"])

	encoded, err := json.Marshal(got.Transactions[0])
	require.NoError(t, err)
	require.JSONEq(t, `{"ledger_index":50,"meta":"201C0000","tx_blob":"120000","validated":true}`, string(encoded))
}
