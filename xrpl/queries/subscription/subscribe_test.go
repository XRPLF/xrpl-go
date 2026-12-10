package subscribe

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestSubscribeRequest(t *testing.T) {
	domain := "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF"
	s := Request{
		Streams:          []string{"abc", "def"},
		Accounts:         []types.Address{"ghi", "jkl"},
		AccountsProposed: []types.Address{"bcd", "efg"},
		Books: []streamtypes.OrderBook{
			{
				TakerGets: ledger.Asset{
					Currency: "EUR",
				},
				TakerPays: ledger.Asset{
					MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB",
				},
				Taker:  "jkl",
				Domain: &domain,
			},
		},
	}

	j := `{
	"streams": [
		"abc",
		"def"
	],
	"accounts": [
		"ghi",
		"jkl"
	],
	"accounts_proposed": [
		"bcd",
		"efg"
	],
	"books": [
		{
			"taker_gets": {
				"currency": "EUR"
			},
			"taker_pays": {
				"mpt_issuance_id": "00000123456789ABCDEF0123456789ABCDEF0123456789AB"
			},
			"taker": "jkl",
			"domain": "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF"
		}
	]
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestSubscribeResponseBookSnapshotsAndMetadata(t *testing.T) {
	networkID := uint32(0)
	payload := `{
  "hostid": "NODE-1",
  "network_id": 0,
  "server_status": "full",
  "offers": [
    {
      "Account": "rOffer1",
      "LedgerEntryType": "Offer",
      "owner_funds": "500000",
      "taker_gets_funded": "100000",
      "taker_pays_funded": "50000",
      "quality": "0.5"
    }
  ],
  "bids": [
    {
      "Account": "rBid1",
      "LedgerEntryType": "Offer",
      "owner_funds": "250000"
    }
  ],
  "asks": [
    {
      "Account": "rAsk1",
      "LedgerEntryType": "Offer",
      "owner_funds": "750000"
    }
  ]
}`

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got Response
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, "NODE-1", got.HostID)
	require.NotNil(t, got.NetworkID)
	require.Equal(t, networkID, *got.NetworkID)
	require.Equal(t, []pathtypes.BookOffer{{
		Account:         "rOffer1",
		LedgerEntryType: ledger.OfferEntry,
		OwnerFunds:      "500000",
		TakerGetsFunded: "100000",
		TakerPaysFunded: "50000",
		Quality:         "0.5",
	}}, got.Offers)
	require.Len(t, got.Bids, 1)
	require.Equal(t, "250000", got.Bids[0].OwnerFunds)
	require.Len(t, got.Asks, 1)
	require.Equal(t, "750000", got.Asks[0].OwnerFunds)
}

func TestSubscribeResponse(t *testing.T) {
	s := Response{
		LoadBase:         10,
		LoadFactor:       10,
		Random:           "abc",
		ServerStatus:     "def",
		FeeBase:          123,
		FeeRef:           456,
		LedgerHash:       "ghi",
		LedgerIndex:      123,
		LedgerTime:       567,
		ReserveBase:      56,
		ReserveInc:       78,
		ValidatedLedgers: "123-456",
	}

	j := `{
	"load_base": 10,
	"load_factor": 10,
	"random": "abc",
	"server_status": "def",
	"fee_base": 123,
	"fee_ref": 456,
	"ledger_hash": "ghi",
	"ledger_index": 123,
	"ledger_time": 567,
	"reserve_base": 56,
	"reserve_inc": 78,
	"validated_ledgers": "123-456"
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}
