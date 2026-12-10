package v1

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/v1/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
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
