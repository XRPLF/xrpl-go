package account_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/stretchr/testify/require"
)

func TestAccountTransactionsRequest(t *testing.T) {
	s := account.TransactionsRequest{
		Account:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		LedgerIndexMin: 100,
		LedgerIndexMax: 120,
		Marker:         map[string]any{"ledger": 110, "seq": 2},
	}

	j := `{
	"account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
	"ledger_index_min": 100,
	"ledger_index_max": 120,
	"marker": {
		"ledger": 110,
		"seq": 2
	}
}`

	require.NoError(t, s.Validate())
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}

	// Empty account, reversed bounds, and v2 point+range conflict are rejected.
	require.ErrorIs(t, (&account.TransactionsRequest{}).Validate(), account.ErrNoAccountID)
	require.ErrorIs(t, (&account.TransactionsRequest{}).Validate(), accounttypes.ErrNoAccountID)
	require.ErrorIs(t, (&account.TransactionsRequest{
		Account:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		LedgerIndexMin: 120,
		LedgerIndexMax: 100,
	}).Validate(), common.ErrInvalidLedgerRange)
	require.ErrorIs(t, (&account.TransactionsRequest{
		Account:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		LedgerIndex:    common.Validated,
		LedgerIndexMin: 100,
	}).Validate(), common.ErrLedgerSelectorAndRange)
	// xrpld v2 rejects any present bound (including -1, which omitempty serializes)
	// alongside a point ledger selector.
	require.ErrorIs(t, (&account.TransactionsRequest{
		Account:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		LedgerIndex:    common.Validated,
		LedgerIndexMin: -1,
		LedgerIndexMax: -1,
	}).Validate(), common.ErrLedgerSelectorAndRange)
	require.ErrorIs(t, (&account.TransactionsRequest{
		Account:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		LedgerHash:     "AABB",
		LedgerIndexMax: -1,
	}).Validate(), common.ErrLedgerSelectorAndRange)
	// Without a point selector, -1 bounds remain valid and serialize on the wire.
	defaultBounds := account.TransactionsRequest{
		Account:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		LedgerIndexMin: -1,
		LedgerIndexMax: -1,
	}
	require.NoError(t, defaultBounds.Validate())
	rawDefaultBounds, err := json.Marshal(defaultBounds)
	require.NoError(t, err)
	require.JSONEq(t, `{"account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","ledger_index_min":-1,"ledger_index_max":-1}`, string(rawDefaultBounds))
}

func accountTransactionsResponseFixture() (account.TransactionsResponse, string) {
	s := account.TransactionsResponse{
		Account:        "abc",
		LedgerIndexMin: 100,
		LedgerIndexMax: 120,
		Limit:          10,
		Validated:      true,
		Marker:         "123",
		Transactions: []account.Transaction{
			{
				Hash:         "def",
				LedgerHash:   "ghi",
				LedgerIndex:  10,
				CloseTimeISO: "2021-01-01T00:00:00Z",
				Meta:         transaction.TxMetadataBuilder{TransactionIndex: 1, TransactionResult: "tesSUCCESS"},
				Validated:    true,
				Tx: map[string]any{
					"TransactionType": "Payment",
					"Account":         "abc",
					"Destination":     "def",
					"Amount":          "100",
					"Fee":             "12",
					"Flags":           json.Number("2147483648"),
					"Sequence":        json.Number("1"),
					"SigningPubKey":   "0330E7FC9D56BB25D6893BA3F317AE5BCF33B3291BD63DB32654A313222F7FD020",
					"TxnSignature":    "3045022100A7CCD1B5F67D76C7F2C0B6C199C9D2F3721A14A3C69F3CB134E9BF9D9DD6F8B002206A5F974C4F4D07B4F5A99391BF3E93D9B0A7346861E12E924B6451B6D8ED4F09",
					"hash":            "2E2DDBF5B8F29AEED7494CC0A863A93A4BD3C066BF880A577C5C466EE2C637DF",
				},
			},
		},
	}
	j := `{
	"account": "abc",
	"ledger_index_min": 100,
	"ledger_index_max": 120,
	"limit": 10,
	"marker": "123",
	"transactions": [
		{
			"close_time_iso": "2021-01-01T00:00:00Z",
			"hash": "def",
			"ledger_hash": "ghi",
			"ledger_index": 10,
			"meta": {
				"AffectedNodes": null,
				"TransactionIndex": 1,
				"TransactionResult": "tesSUCCESS"
			},
			"tx_json": {
				"Account": "abc",
				"Amount": "100",
				"Destination": "def",
				"Fee": "12",
				"Flags": 2147483648,
				"Sequence": 1,
				"SigningPubKey": "0330E7FC9D56BB25D6893BA3F317AE5BCF33B3291BD63DB32654A313222F7FD020",
				"TransactionType": "Payment",
				"TxnSignature": "3045022100A7CCD1B5F67D76C7F2C0B6C199C9D2F3721A14A3C69F3CB134E9BF9D9DD6F8B002206A5F974C4F4D07B4F5A99391BF3E93D9B0A7346861E12E924B6451B6D8ED4F09",
				"hash": "2E2DDBF5B8F29AEED7494CC0A863A93A4BD3C066BF880A577C5C466EE2C637DF"
			},
			"validated": true
		}
	],
	"validated": true
}`
	return s, j
}

func TestAccountTransactionsResponseSerialize(t *testing.T) {
	value, payload := accountTransactionsResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestAccountTransactionsResponseJSONDecode(t *testing.T) {
	want, payload := accountTransactionsResponseFixture()
	var got account.TransactionsResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestAccountTransactionsResponseClientDecode(t *testing.T) {
	want, payload := accountTransactionsResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got account.TransactionsResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestAccountTransactionsRequestDelegateAndBinaryMetaBlob(t *testing.T) {
	req := account.TransactionsRequest{
		Account: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		Delegate: &accounttypes.DelegateFilter{
			DelegateFilter: accounttypes.DelegateFilterActor,
			CounterParty:   "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		},
		Binary: true,
	}
	require.NoError(t, req.Validate())
	encoded, err := json.Marshal(req)
	require.NoError(t, err)
	require.JSONEq(t, `{"account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","delegate":{"delegate_filter":"actor","counter_party":"rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe"},"binary":true}`, string(encoded))

	authReq := account.TransactionsRequest{
		Account:  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		Delegate: &accounttypes.DelegateFilter{DelegateFilter: accounttypes.DelegateFilterAuthorizer},
	}
	require.NoError(t, authReq.Validate())
	authEncoded, err := json.Marshal(authReq)
	require.NoError(t, err)
	require.JSONEq(t, `{"account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","delegate":{"delegate_filter":"authorizer"}}`, string(authEncoded))

	invalidReq := account.TransactionsRequest{
		Account:  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		Delegate: &accounttypes.DelegateFilter{DelegateFilter: "invalid"},
	}
	require.ErrorIs(t, invalidReq.Validate(), accounttypes.ErrInvalidDelegateFilter)

	badCounterPartyReq := account.TransactionsRequest{
		Account: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		Delegate: &accounttypes.DelegateFilter{
			DelegateFilter: accounttypes.DelegateFilterActor,
			CounterParty:   "not_an_account",
		},
	}
	require.ErrorIs(t, badCounterPartyReq.Validate(), accounttypes.ErrInvalidDelegateCounterParty)
	require.NoError(t, (&account.TransactionsRequest{Account: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}).Validate())

	payload := `{
  "account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
  "ledger_index_min": 1,
  "ledger_index_max": 100,
  "marker": {"ledger": 51, "seq": 3, "delegate": true},
  "validated": true,
  "transactions": [
    {
      "ledger_index": 50,
      "meta_blob": "201C0000",
      "tx_blob": "120000",
      "validated": true
    },
    {
      "actor": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
      "authorizer": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
      "ledger_index": 51,
      "meta": {
        "AffectedNodes": [],
        "TransactionIndex": 0,
        "TransactionResult": "tesSUCCESS",
        "nftoken_id": "00080000B4F4AFC5FBCBD76873F18006173D2193467D3EE70000099B00000000",
        "offer_id": "5E0601F03ECE063687D1A1D7157B953C6E9FE08D6E9754025BA2534A7870EC60"
      },
      "tx_json": {"TransactionType": "NFTokenMint"},
      "validated": true
    }
  ]
}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got account.TransactionsResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Len(t, got.Transactions, 2)
	require.Equal(t, "120000", got.Transactions[0].TxBlob)
	require.Equal(t, "201C0000", got.Transactions[0].MetaBlob)
	require.NotNil(t, got.Transactions[1].Meta.NFTokenID)
	require.NotNil(t, got.Transactions[1].Meta.OfferID)

	// Absent limit must not re-encode as "limit": 0, and delegated marker survives verbatim.
	respEncoded, err := json.Marshal(got)
	require.NoError(t, err)
	require.NotContains(t, string(respEncoded), `"limit"`)
	require.Contains(t, string(respEncoded), `"delegate":true`)

	binaryEncoded, err := json.Marshal(got.Transactions[0])
	require.NoError(t, err)
	require.JSONEq(t, `{"ledger_index":50,"meta_blob":"201C0000","tx_blob":"120000","validated":true}`, string(binaryEncoded))

	// Reusing account.Transaction across JSON and binary modes clears stale fields.
	reused := got.Transactions[1]
	require.NoError(t, json.Unmarshal([]byte(`{"ledger_index":52,"meta_blob":"201C","tx_blob":"1200","validated":true}`), &reused))
	require.Nil(t, reused.Tx)
	require.Empty(t, reused.Meta.TransactionResult)
	require.Nil(t, reused.Meta.NFTokenID)
	require.Equal(t, "1200", reused.TxBlob)

	require.Equal(t, "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe", string(got.Transactions[1].Actor))
	require.Equal(t, "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", string(got.Transactions[1].Authorizer))
}
