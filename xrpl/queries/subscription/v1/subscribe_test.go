package v1

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	subtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/v1/types"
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
					Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
				},
				TakerPays: ledger.Asset{
					MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB",
				},
				Taker:  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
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
				"currency": "EUR",
				"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
			},
			"taker_pays": {
				"mpt_issuance_id": "00000123456789ABCDEF0123456789ABCDEF0123456789AB"
			},
			"taker": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"domain": "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF"
		}
	]
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
	require.NoError(t, s.Validate())

	bad := Request{
		Books: []streamtypes.OrderBook{{
			TakerGets: ledger.Asset{Currency: "USD", MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB"},
			TakerPays: ledger.Asset{Currency: "XRP"},
		}},
	}
	err := bad.Validate()
	require.ErrorIs(t, err, common.ErrConflictingBookAsset)
	require.Contains(t, err.Error(), "books[0]: taker_gets")

	badUnsub := UnsubscribeRequest{
		Books: []UnsubscribeOrderBook{{
			TakerGets: ledger.Asset{Currency: "XRP"},
			TakerPays: ledger.Asset{Issuer: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B", MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB"},
		}},
	}
	err = badUnsub.Validate()
	require.ErrorIs(t, err, common.ErrConflictingBookAsset)
	require.Contains(t, err.Error(), "books[0]: taker_pays")

	var nilSub *Request
	require.ErrorIs(t, nilSub.Validate(), subtypes.ErrInvalidSubscribeRequest)
	var nilUnsub *UnsubscribeRequest
	require.ErrorIs(t, nilUnsub.Validate(), subtypes.ErrInvalidUnsubscribeRequest)
}

func TestSubscribeResponseV1SnapshotsAndMetadata(t *testing.T) {
	payload := `{
  "hostid": "NODE-V1",
  "network_id": 0,
  "offers": [
    {
      "Account": "rOffer1",
      "LedgerEntryType": "Offer",
      "TakerGets": "500000",
      "owner_funds": "500000",
      "taker_gets_funded": "100000"
    }
  ],
  "bids": [{"Account": "rBid1", "LedgerEntryType": "Offer", "owner_funds": "250000"}],
  "asks": [{"Account": "rAsk1", "LedgerEntryType": "Offer", "owner_funds": "750000"}]
}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got Response
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, "NODE-V1", got.HostID)
	require.NotNil(t, got.NetworkID)
	require.Equal(t, uint32(0), *got.NetworkID)
	require.Len(t, got.Offers, 1)
	require.Equal(t, types.XRPCurrencyAmount(500000), got.Offers[0].TakerGets)
	require.Equal(t, types.XRPCurrencyAmount(100000), got.Offers[0].TakerGetsFunded)
	require.Len(t, got.Bids, 1)
	require.Len(t, got.Asks, 1)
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
