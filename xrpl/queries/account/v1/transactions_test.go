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
		Account: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		Delegate: &accounttypes.DelegateFilter{
			DelegateFilter: accounttypes.DelegateFilterActor,
			CounterParty:   "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		},
		LedgerIndexMin: 100,
		LedgerIndexMax: 120,
		LedgerHash:     "def",
		LedgerIndex:    common.LedgerIndex(10),
		Marker:         map[string]any{"ledger": 110, "seq": 2, "delegate": true},
	}

	j := `{
	"account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
	"delegate": {
		"delegate_filter": "actor",
		"counter_party": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe"
	},
	"ledger_index_min": 100,
	"ledger_index_max": 120,
	"ledger_hash": "def",
	"ledger_index": 10,
	"marker": {
		"delegate": true,
		"ledger": 110,
		"seq": 2
	}
}`

	// v1 preserves range precedence when point + range are combined.
	require.NoError(t, s.Validate())
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}

	require.ErrorIs(t, (&TransactionsRequest{}).Validate(), accounttypes.ErrNoAccountID)
	require.ErrorIs(t, (&TransactionsRequest{
		Account:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		LedgerIndexMin: 120,
		LedgerIndexMax: 100,
	}).Validate(), common.ErrInvalidLedgerRange)

	invalid := TransactionsRequest{
		Account:  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		Delegate: &accounttypes.DelegateFilter{DelegateFilter: "bad"},
	}
	require.ErrorIs(t, invalid.Validate(), accounttypes.ErrInvalidDelegateFilter)

	badCounterParty := TransactionsRequest{
		Account: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		Delegate: &accounttypes.DelegateFilter{
			DelegateFilter: accounttypes.DelegateFilterAuthorizer,
			CounterParty:   "not_an_account",
		},
	}
	require.ErrorIs(t, badCounterParty.Validate(), accounttypes.ErrInvalidDelegateCounterParty)

	var nilReq *TransactionsRequest
	require.ErrorIs(t, nilReq.Validate(), accounttypes.ErrInvalidTransactionsRequest)
}

func TestAccountTransactionsV1BinaryMeta(t *testing.T) {
	payload := `{
  "account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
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
      "actor": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
      "authorizer": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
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
	require.Equal(t, "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe", string(got.Transactions[1].Actor))
	require.Equal(t, "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", string(got.Transactions[1].Authorizer))

	encoded, err := json.Marshal(got.Transactions[0])
	require.NoError(t, err)
	require.JSONEq(t, `{"ledger_index":50,"meta":"201C0000","tx_blob":"120000","validated":true}`, string(encoded))

	var nilTx *Transaction
	var inv *json.InvalidUnmarshalError
	require.ErrorAs(t, nilTx.UnmarshalJSON([]byte(`{}`)), &inv)

	existing := Transaction{LedgerIndex: 50, Validated: true}
	require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
	require.Equal(t, Transaction{LedgerIndex: 50, Validated: true}, existing)
}
