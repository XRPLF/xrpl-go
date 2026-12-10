package account_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/stretchr/testify/require"
)

func TestAccountInfoFlagsQueueAndLedgerHashDecode(t *testing.T) {
	payload := `{
  "account_data": {
    "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
    "Balance": "100000000",
    "Flags": 8388608,
    "LedgerEntryType": "AccountRoot",
    "OwnerCount": 0,
    "PreviousTxnID": "0000000000000000000000000000000000000000000000000000000000000000",
    "PreviousTxnLgrSeq": 1,
    "Sequence": 1
  },
  "account_flags": {
    "allowTrustLineClawback": true,
    "allowTrustLineLocking": true,
    "defaultRipple": true,
    "depositAuth": false,
    "disableMasterKey": false,
    "disallowIncomingCheck": true,
    "disallowIncomingNFTokenOffer": false,
    "disallowIncomingPayChan": false,
    "disallowIncomingTrustline": false,
    "disallowIncomingXRP": true,
    "globalFreeze": false,
    "noFreeze": false,
    "passwordSpent": false,
    "requireAuthorization": false,
    "requireDestinationTag": true
  },
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 100,
  "queue_data": {
    "txn_count": 2,
    "sequence_count": 1,
    "ticket_count": 1,
    "lowest_sequence": 5,
    "highest_sequence": 5,
    "lowest_ticket": 10,
    "highest_ticket": 10,
    "transactions": [
      {
        "auth_change": false,
        "fee": "12",
        "fee_level": "256",
        "max_spend_drops": "12",
        "ticket": 10,
        "LastLedgerSequence": 120
      }
    ]
  },
  "validated": true
}`

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got account.InfoResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, common.LedgerHash("842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"), got.LedgerHash)
	require.NotNil(t, got.AccountFlags)
	require.True(t, got.AccountFlags.AllowTrustLineClawback)
	require.NotNil(t, got.AccountFlags.AllowTrustLineLocking)
	require.True(t, *got.AccountFlags.AllowTrustLineLocking)
	require.True(t, got.AccountFlags.DefaultRipple)
	require.True(t, got.AccountFlags.DisallowIncomingCheck)
	require.True(t, got.AccountFlags.DisallowIncomingXRP)
	require.True(t, got.AccountFlags.RequireDestinationTag)

	// Verify false base flags round-trip explicitly and nil amendment-gated AllowTrustLineLocking is omitted.
	got.AccountFlags.AllowTrustLineLocking = nil
	encodedFlags, err := json.Marshal(got.AccountFlags)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"allowTrustLineClawback": true,
		"defaultRipple": true,
		"depositAuth": false,
		"disableMasterKey": false,
		"disallowIncomingCheck": true,
		"disallowIncomingNFTokenOffer": false,
		"disallowIncomingPayChan": false,
		"disallowIncomingTrustline": false,
		"disallowIncomingXRP": true,
		"globalFreeze": false,
		"noFreeze": false,
		"passwordSpent": false,
		"requireAuthorization": false,
		"requireDestinationTag": true
	}`, string(encodedFlags))
	require.Equal(t, uint32(1), got.QueueData.SequenceCount)
	require.Equal(t, uint32(1), got.QueueData.TicketCount)
	require.Equal(t, uint32(10), got.QueueData.LowestTicket)
	require.Equal(t, uint32(10), got.QueueData.HighestTicket)
	require.Len(t, got.QueueData.Transactions, 1)
	require.Equal(t, uint32(10), got.QueueData.Transactions[0].Ticket)
	require.Equal(t, uint32(120), got.QueueData.Transactions[0].LastLedgerSequence)
}

func TestAccountResponsesWireParityFields(t *testing.T) {
	decode := func(t *testing.T, payload string, target any) {
		t.Helper()
		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		require.NoError(t, dec.Decode(&raw))
		require.NoError(t, clientinternal.DecodeResultInto(raw, target))
	}

	var lines account.LinesResponse
	decode(t, `{"account":"rA","validated":true,"lines":[{"account":"rB","balance":"10","currency":"USD","limit":"100","limit_peer":"0","quality_in":0,"quality_out":0,"deep_freeze":true,"deep_freeze_peer":true}]}`, &lines)
	require.True(t, lines.Validated)
	require.Len(t, lines.Lines, 1)
	require.True(t, lines.Lines[0].DeepFreeze)
	require.True(t, lines.Lines[0].DeepFreezePeer)

	var channels account.ChannelsResponse
	decode(t, `{"account":"rA","channels":[],"ledger_current_index":42}`, &channels)
	require.Equal(t, common.LedgerIndex(42), channels.LedgerCurrentIndex)

	var currencies account.CurrenciesResponse
	decode(t, `{"ledger_current_index":43,"receive_currencies":["USD"],"send_currencies":["EUR"],"validated":false}`, &currencies)
	require.Equal(t, common.LedgerIndex(43), currencies.LedgerCurrentIndex)

	var offers account.OffersResponse
	decode(t, `{"account":"rA","offers":[],"limit":25,"validated":true}`, &offers)
	require.Equal(t, 25, offers.Limit)
	require.True(t, offers.Validated)

	var gw account.GatewayBalancesResponse
	decode(t, `{"account":"rA","frozen_balances":{"rB":[{"currency":"USD","value":"5"}]},"locked":{"USD":"10"},"validated":true}`, &gw)
	require.True(t, gw.Validated)
	require.Equal(t, "5", gw.FrozenBalances["rB"][0].Value)
	require.Equal(t, "10", gw.Locked["USD"])

	var nr account.NoRippleCheckResponse
	decode(t, `{"ledger_hash":"ABC","ledger_index":10,"problems":[],"transactions":[],"validated":true}`, &nr)
	require.Equal(t, common.LedgerHash("ABC"), nr.LedgerHash)
	require.Equal(t, common.LedgerIndex(10), nr.LedgerIndex)
	require.True(t, nr.Validated)

	for _, tt := range []struct {
		typ  account.ObjectType
		want string
	}{
		{typ: account.AccountObject, want: `{"account":"rA","type":"account"}`},
		{typ: account.AMMObject, want: `{"account":"rA","type":"amm"}`},
		{typ: account.DelegateObject, want: `{"account":"rA","type":"delegate"}`},
		{typ: account.NFTokenPageObject, want: `{"account":"rA","type":"nft_page"}`},
	} {
		encoded, err := json.Marshal(account.ObjectsRequest{Account: "rA", Type: tt.typ})
		require.NoError(t, err)
		require.JSONEq(t, tt.want, string(encoded))
	}
}
