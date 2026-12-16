package subscribe

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

func TestUnsubscribeRequest(t *testing.T) {
	domain := "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF"
	s := UnsubscribeRequest{
		Streams:          []string{"ledger", "server", "transactions", "transactions_proposed"},
		Accounts:         []types.Address{"rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"},
		AccountsProposed: []types.Address{"rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"},
		Books: []UnsubscribeOrderBook{
			{
				TakerGets: ledger.Asset{
					Issuer:   "rUQTpMqAF5jhykj4FExVeXakrZpiKF6cQV",
					Currency: "USD",
				},
				TakerPays: ledger.Asset{
					MPTIssuanceID: "00000123456789ABCDEF0123456789ABCDEF0123456789AB",
				},
				Both:   true,
				Domain: &domain,
			},
		},
	}

	j := `{
	"streams": [
		"ledger",
		"server",
		"transactions",
		"transactions_proposed"
	],
	"accounts": [
		"rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
	],
	"accounts_proposed": [
		"rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
	],
	"books": [
		{
			"taker_gets": {
				"currency": "USD",
				"issuer": "rUQTpMqAF5jhykj4FExVeXakrZpiKF6cQV"
			},
			"taker_pays": {
				"mpt_issuance_id": "00000123456789ABCDEF0123456789ABCDEF0123456789AB"
			},
			"both": true,
			"domain": "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF"
		}
	]
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}
