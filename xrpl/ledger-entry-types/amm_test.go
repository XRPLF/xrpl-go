package ledger

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	lpTokenBalance := types.IssuedCurrencyAmount{
		Currency: "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
		Issuer:   "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		Value:    "71150.53584131501",
	}
	auctionPrice := types.IssuedCurrencyAmount{
		Currency: "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
		Issuer:   "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		Value:    "0.8696263565463045",
	}

	tests := []struct {
		name     string
		amm      *AMM
		expected string
	}{
		{
			name: "pass - non-zero fees, OwnerNode, and issued LP amounts",
			amm: &AMM{
				LedgerEntryType: "AMM",
				Flags:           0,
				Account:         "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				Asset:           Asset{Currency: "XRP"},
				Asset2:          Asset{Currency: "TST", Issuer: "rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"},
				LPTokenBalance:  lpTokenBalance,
				OwnerNode:       "0",
				TradingFee:      600,
				AuctionSlot: AuctionSlot{
					Account:       "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					DiscountedFee: 60,
					Price:         auctionPrice,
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
		"Price": {
			"currency": "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
			"issuer": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
			"value": "0.8696263565463045"
		},
		"Expiration": 721870180
	},
	"LPTokenBalance": {
		"currency": "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
		"issuer": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		"value": "71150.53584131501"
	},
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
				LPTokenBalance:  lpTokenBalance,
				OwnerNode:       "0000000000000000",
				AuctionSlot: AuctionSlot{
					Account:    "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					Price:      auctionPrice,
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
		"Price": {
			"currency": "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
			"issuer": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
			"value": "0.8696263565463045"
		},
		"Expiration": 721870180
	},
	"LPTokenBalance": {
		"currency": "039C99CD9AB0B70B32ECDA51EAAE471625608EA2",
		"issuer": "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		"value": "71150.53584131501"
	},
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
			encoded, err := json.Marshal(test.amm)
			require.NoError(t, err)
			require.JSONEq(t, test.expected, string(encoded))

			object, err := EmptyLedgerObject("AMM")
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal([]byte(test.expected), object))
			require.Equal(t, test.amm, object)
		})
	}
}

func TestAMMUnmarshalAmounts(t *testing.T) {
	tests := []struct {
		name        string
		lpBalance   string
		wantBalance types.CurrencyAmount
		price       string
		wantPrice   types.CurrencyAmount
	}{
		{
			name:        "XRP",
			lpBalance:   `"9007199254740993"`,
			wantBalance: types.XRPCurrencyAmount(9007199254740993),
			price:       `"9007199254740994"`,
			wantPrice:   types.XRPCurrencyAmount(9007199254740994),
		},
		{
			name:        "IOU",
			lpBalance:   `{"currency":"039C99CD9AB0B70B32ECDA51EAAE471625608EA2","issuer":"rE54zDvgnghAoPopCgvtiqWNq3dU5y836S","value":"71150.53584131501"}`,
			wantBalance: types.IssuedCurrencyAmount{Currency: "039C99CD9AB0B70B32ECDA51EAAE471625608EA2", Issuer: "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S", Value: "71150.53584131501"},
			price:       `{"currency":"039C99CD9AB0B70B32ECDA51EAAE471625608EA2","issuer":"rE54zDvgnghAoPopCgvtiqWNq3dU5y836S","value":"0.8696263565463045"}`,
			wantPrice:   types.IssuedCurrencyAmount{Currency: "039C99CD9AB0B70B32ECDA51EAAE471625608EA2", Issuer: "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S", Value: "0.8696263565463045"},
		},
		{
			name:        "MPT",
			lpBalance:   `{"mpt_issuance_id":"00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC","value":"10"}`,
			wantBalance: types.MPTCurrencyAmount{MPTIssuanceID: "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC", Value: "10"},
			price:       `{"mpt_issuance_id":"00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC","value":"25"}`,
			wantPrice:   types.MPTCurrencyAmount{MPTIssuanceID: "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC", Value: "25"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := fmt.Sprintf(`{
				"LedgerEntryType":"AMM",
				"Account":"rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				"Asset":{"currency":"XRP"},
				"Asset2":{"currency":"TST","issuer":"rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd"},
				"LPTokenBalance":%s,
				"AuctionSlot":{
					"Account":"rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					"Price":%s,
					"Expiration":721870180
				}
			}`, tt.lpBalance, tt.price)

			var got AMM
			require.NoError(t, json.Unmarshal([]byte(fixture), &got))
			require.Equal(t, tt.wantBalance, got.LPTokenBalance)
			require.Equal(t, tt.wantPrice, got.AuctionSlot.Price)

			var slot AuctionSlot
			slotFixture := fmt.Sprintf(`{"Account":"rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD","Price":%s,"Expiration":721870180}`, tt.price)
			require.NoError(t, json.Unmarshal([]byte(slotFixture), &slot))
			require.Equal(t, tt.wantPrice, slot.Price)
		})
	}
}

func TestAMMUnmarshalEmptyAndNull(t *testing.T) {
	t.Run("AMM omitted and null LPTokenBalance", func(t *testing.T) {
		for _, fixture := range []string{`{}`, `{"LPTokenBalance":null}`, "{\"LPTokenBalance\": \n null }"} {
			amm := AMM{
				Account:        "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				LPTokenBalance: types.XRPCurrencyAmount(10),
				AuctionSlot: AuctionSlot{
					Account: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					Price:   types.XRPCurrencyAmount(5),
				},
			}
			require.NoError(t, json.Unmarshal([]byte(fixture), &amm))
			require.Equal(t, AMM{}, amm)
		}
	})

	t.Run("AuctionSlot omitted and null Price", func(t *testing.T) {
		for _, fixture := range []string{`{}`, `{"Price":null}`, "{\"Price\": \n null }"} {
			slot := AuctionSlot{
				Account:    "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				Price:      types.XRPCurrencyAmount(5),
				Expiration: 721870180,
			}
			require.NoError(t, json.Unmarshal([]byte(fixture), &slot))
			require.Equal(t, AuctionSlot{}, slot)
		}
	})

	t.Run("AMM top-level null leaves receiver unchanged", func(t *testing.T) {
		for _, fixture := range []string{"null", " \n null\t "} {
			amm := AMM{
				Account:        "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				LPTokenBalance: types.XRPCurrencyAmount(10),
			}
			before, err := json.Marshal(amm)
			require.NoError(t, err)
			require.NoError(t, amm.UnmarshalJSON([]byte(fixture)))
			require.NoError(t, json.Unmarshal([]byte(fixture), &amm))
			after, err := json.Marshal(amm)
			require.NoError(t, err)
			require.Equal(t, string(before), string(after))
		}
	})

	t.Run("AuctionSlot top-level null leaves receiver unchanged", func(t *testing.T) {
		for _, fixture := range []string{"null", " \n null\t "} {
			slot := AuctionSlot{
				Account:    "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				Price:      types.XRPCurrencyAmount(5),
				Expiration: 721870180,
			}
			before, err := json.Marshal(slot)
			require.NoError(t, err)
			require.NoError(t, slot.UnmarshalJSON([]byte(fixture)))
			require.NoError(t, json.Unmarshal([]byte(fixture), &slot))
			after, err := json.Marshal(slot)
			require.NoError(t, err)
			require.Equal(t, string(before), string(after))
		}
	})
}

func TestAMMUnmarshalErrors(t *testing.T) {
	tests := []struct {
		name       string
		fixture    string
		wantErr    error
		wantPrefix string
	}{
		{"invalid LPTokenBalance XRP", `{"TradingFee":600,"LPTokenBalance":"bad"}`, strconv.ErrSyntax, "AMM.LPTokenBalance: "},
		{"array LPTokenBalance", `{"TradingFee":600,"LPTokenBalance":[]}`, nil, "AMM.LPTokenBalance: "},
		{"mixed LPTokenBalance fields", `{"LPTokenBalance":{"currency":"USD","mpt_issuance_id":"id"}}`, types.ErrMixedCurrencyAmountFields, "AMM.LPTokenBalance: "},
		{"invalid nested AuctionSlot Price", `{"LPTokenBalance":"10","AuctionSlot":{"Price":"bad"}}`, strconv.ErrSyntax, "AuctionSlot.Price: "},
		{"ordinary field error", `{"LPTokenBalance":"10","TradingFee":"bad"}`, nil, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amm := AMM{
				Account:        "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
				TradingFee:     500,
				LPTokenBalance: types.XRPCurrencyAmount(10),
				AuctionSlot: AuctionSlot{
					Account: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					Price:   types.XRPCurrencyAmount(5),
				},
			}
			before, err := json.Marshal(amm)
			require.NoError(t, err)
			err = json.Unmarshal([]byte(tt.fixture), &amm)
			require.Error(t, err)
			if tt.wantPrefix != "" {
				require.True(t, strings.HasPrefix(err.Error(), tt.wantPrefix), "unexpected error: %v", err)
			}
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			}
			after, err := json.Marshal(amm)
			require.NoError(t, err)
			require.Equal(t, string(before), string(after))
		})
	}
}
