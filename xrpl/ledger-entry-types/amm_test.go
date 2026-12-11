package ledger

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/assert"
)

func TestAMM_EntryType(t *testing.T) {
	entry := &AMM{}
	assert.Equal(t, AMMEntry, entry.EntryType())
}

func TestAuthAccounts_Flatten(t *testing.T) {
	authAccount := AuthAccount{
		Account: "rExampleAccount",
	}

	authAccounts := AuthAccounts{
		AuthAccount: authAccount,
	}

	expectedJSON := `{
	"AuthAccount": {
		"Account": "rExampleAccount"
	}
}`

	if err := testutil.CompareFlattenAndExpected(authAccounts.Flatten(), []byte(expectedJSON)); err != nil {
		t.Error(err)
	}
}

func TestAuthAccount_Flatten(t *testing.T) {
	authAccount := AuthAccount{
		Account: "rExampleAccount",
	}

	expectedJSON := `{
	"Account": "rExampleAccount"
}`

	if err := testutil.CompareFlattenAndExpected(authAccount.Flatten(), []byte(expectedJSON)); err != nil {
		t.Error(err)
	}
}

func TestAMM_Serialization(t *testing.T) {
	tests := []struct {
		name     string
		amm      *AMM
		expected string
	}{
		{
			name: "pass - non-zero fees and OwnerNode",
			amm: &AMM{
				LedgerEntryType: "AMM",
				Flags:           0,
				Account:         "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				Asset:           Asset{Currency: "XRP"},
				Asset2:          Asset{Currency: "TST", Issuer: "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"},
				OwnerNode:       "0",
				TradingFee:      600,
				AuctionSlot: AuctionSlot{
					Account:       "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					DiscountedFee: 60,
					Expiration:    721870180,
				},
				VoteSlots: []VoteSlots{
					{
						VoteEntry: VoteEntry{
							Account:    "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
							TradingFee: 600,
							VoteWeight: 100000,
						},
					},
				},
			},
			expected: `{
	"LedgerEntryType": "AMM",
	"Flags": 0,
	"Account": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
	"Asset": {
		"currency": "XRP"
	},
	"Asset2": {
		"currency": "TST",
		"issuer": "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"
	},
	"AuctionSlot": {
		"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		"DiscountedFee": 60,
		"Price": null,
		"Expiration": 721870180
	},
	"LPTokenBalance": null,
	"OwnerNode": "0",
	"TradingFee": 600,
	"VoteSlots": [
		{
			"VoteEntry": {
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"TradingFee": 600,
				"VoteWeight": 100000
			}
		}
	]
}`,
		},
		{
			name: "pass - zero fee fields omitted",
			amm: &AMM{
				LedgerEntryType: "AMM",
				Flags:           0,
				Account:         "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				Asset:           Asset{Currency: "XRP"},
				Asset2:          Asset{Currency: "TST", Issuer: "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"},
				OwnerNode:       "0000000000000000",
				AuctionSlot: AuctionSlot{
					Account:    "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					Expiration: 721870180,
				},
				VoteSlots: []VoteSlots{
					{
						VoteEntry: VoteEntry{
							Account:    "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
							VoteWeight: 100000,
						},
					},
				},
			},
			expected: `{
	"LedgerEntryType": "AMM",
	"Flags": 0,
	"Account": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
	"Asset": {
		"currency": "XRP"
	},
	"Asset2": {
		"currency": "TST",
		"issuer": "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"
	},
	"AuctionSlot": {
		"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		"Price": null,
		"Expiration": 721870180
	},
	"LPTokenBalance": null,
	"OwnerNode": "0000000000000000",
	"VoteSlots": [
		{
			"VoteEntry": {
				"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"VoteWeight": 100000
			}
		}
	]
}`,
		},
		{
			name: "pass - zero AuctionSlot omitted and required OwnerNode preserved",
			amm: &AMM{
				LedgerEntryType: "AMM",
				Flags:           0,
				Account:         "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				Asset:           Asset{Currency: "XRP"},
				Asset2:          Asset{Currency: "TST", Issuer: "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"},
			},
			expected: `{
	"LedgerEntryType": "AMM",
	"Flags": 0,
	"Account": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
	"Asset": {
		"currency": "XRP"
	},
	"Asset2": {
		"currency": "TST",
		"issuer": "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"
	},
	"LPTokenBalance": null,
	"OwnerNode": ""
}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := testutil.SerializeAndDeserialize(t, test.amm, test.expected); err != nil {
				t.Error(err)
			}
		})
	}
}
