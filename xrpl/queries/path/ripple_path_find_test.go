package path_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"

	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestRipplePathFindRequest(t *testing.T) {
	s := path.RipplePathFindRequest{
		SourceAccount:      "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		DestinationAccount: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		DestinationAmount: types.IssuedCurrencyAmount{
			Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			Currency: "USD",
			Value:    "0.001",
		},
		SourceCurrencies: []pathtypes.RipplePathFindCurrency{
			{
				Currency: "XRP",
			},
			{
				Currency: "USD",
			},
		},
	}

	j := `{
	"source_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
	"destination_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
	"destination_amount": {
		"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
		"currency": "USD",
		"value": "0.001"
	},
	"source_currencies": [
		{
			"currency": "XRP"
		},
		{
			"currency": "USD"
		}
	]
}`
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestRipplePathFindRequestWithDomain(t *testing.T) {
	domain := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	s := path.RipplePathFindRequest{
		SourceAccount:      "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		DestinationAccount: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		DestinationAmount: types.IssuedCurrencyAmount{
			Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			Currency: "USD",
			Value:    "0.001",
		},
		SourceCurrencies: []pathtypes.RipplePathFindCurrency{
			{
				Currency: "XRP",
			},
			{
				Currency: "USD",
			},
		},
		Domain: &domain,
	}

	j := `{
	"source_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
	"destination_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
	"destination_amount": {
		"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
		"currency": "USD",
		"value": "0.001"
	},
	"source_currencies": [
		{
			"currency": "XRP"
		},
		{
			"currency": "USD"
		}
	],
	"domain": "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
}`
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func ripplePathFindResponseFixture() (path.RipplePathFindResponse, string) {
	s := path.RipplePathFindResponse{
		Alternatives: []pathtypes.RippleAlternative{
			{
				PathsComputed: [][]transaction.PathStep{
					{
						{
							Currency: "USD",
							Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
						},
						{
							Account: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
						},
					},
					{
						{
							Currency: "USD",
							Issuer:   "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1",
						},
						{
							Account: "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1",
						},
						{
							Account: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
						},
					},
					{
						{
							Currency: "USD",
							Issuer:   "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1",
						},
						{
							Account: "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1",
						},
						{
							Account: "rLpq4LgabRfm1xEX5dpWfJovYBH6g7z99q",
						},
						{
							Account: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
						},
					},
					{
						{
							Currency: "USD",
							Issuer:   "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1",
						},
						{
							Account: "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1",
						},
						{
							Account: "rPuBoajMjFoDjweJBrtZEBwUMkyruxpwwV",
						},
						{
							Account: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
						},
					},
				},
				SourceAmount: "256987",
			},
		},
		DestinationAccount: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		SourceAccount:      "rMAZ5ZnK73nyNUL4foAvaxdreczCkG3vA6",
		FullReply:          true,
		DestinationCurrencies: []string{
			"015841551A748AD2C1F76FF6ECB0CCCD00000000",
			"JOE",
			"DYM",
			"EUR",
			"CNY",
			"MXN",
			"BTC",
			"USD",
			"XRP",
		},
	}
	j := `{
	"alternatives": [
		{
			"paths_computed": [
				[
					{
						"currency": "USD",
						"issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
					},
					{
						"account": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
					}
				],
				[
					{
						"currency": "USD",
						"issuer": "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
					},
					{
						"account": "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
					},
					{
						"account": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
					}
				],
				[
					{
						"currency": "USD",
						"issuer": "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
					},
					{
						"account": "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
					},
					{
						"account": "rLpq4LgabRfm1xEX5dpWfJovYBH6g7z99q"
					},
					{
						"account": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
					}
				],
				[
					{
						"currency": "USD",
						"issuer": "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
					},
					{
						"account": "rrpNnNLKrartuEqfJGpqyDwPj1AFPg9vn1"
					},
					{
						"account": "rPuBoajMjFoDjweJBrtZEBwUMkyruxpwwV"
					},
					{
						"account": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
					}
				]
			],
			"source_amount": "256987"
		}
	],
	"destination_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
	"destination_currencies": [
		"015841551A748AD2C1F76FF6ECB0CCCD00000000",
		"JOE",
		"DYM",
		"EUR",
		"CNY",
		"MXN",
		"BTC",
		"USD",
		"XRP"
	],
	"full_reply": true,
	"source_account": "rMAZ5ZnK73nyNUL4foAvaxdreczCkG3vA6",
	"validated": false
}`
	return s, j
}

func TestRipplePathFindResponseSerialize(t *testing.T) {
	value, payload := ripplePathFindResponseFixture()
	value.Alternatives[0].SourceAmount = types.XRPCurrencyAmount(256987)
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestRipplePathFindResponseJSONDecode(t *testing.T) {
	want, payload := ripplePathFindResponseFixture()
	var got path.RipplePathFindResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestRipplePathFindResponseClientDecode(t *testing.T) {
	want, payload := ripplePathFindResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got path.RipplePathFindResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func ripplePathFindResponseIssuedSourceAmountFixture() (path.RipplePathFindResponse, string) {
	expected := path.RipplePathFindResponse{
		Alternatives: []pathtypes.RippleAlternative{
			{
				PathsComputed: [][]transaction.PathStep{
					{
						{
							Currency: "USD",
							Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
							Account:  "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
						},
					},
				},
				SourceAmount: map[string]any{
					"currency": "USD",
					"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
					"value":    "100",
				},
			},
		},
		DestinationAccount:    "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		DestinationCurrencies: []string{"USD"},
		SourceAccount:         "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		FullReply:             true,
	}
	payload := `{
  "alternatives": [
    {
      "paths_computed": [
        [
          {
            "currency": "USD",
            "issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
            "account": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
          }
        ]
      ],
      "source_amount": {
        "currency": "USD",
        "issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
        "value": "100"
      }
    }
  ],
  "destination_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
  "destination_currencies": [
    "USD"
  ],
  "source_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
  "full_reply": true,
  "validated": false
}`
	return expected, payload
}

func TestRipplePathFindResponseIssuedSourceAmountSerialize(t *testing.T) {
	value, payload := ripplePathFindResponseIssuedSourceAmountFixture()
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	require.JSONEq(t, payload, string(encoded))
}

func TestRipplePathFindResponseIssuedSourceAmountJSONDecode(t *testing.T) {
	want, payload := ripplePathFindResponseIssuedSourceAmountFixture()
	var got path.RipplePathFindResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestRipplePathFindResponseIssuedSourceAmountClientDecode(t *testing.T) {
	want, payload := ripplePathFindResponseIssuedSourceAmountFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got path.RipplePathFindResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestRipplePathFindResponseWireParityFields(t *testing.T) {
	payload := `{
  "alternatives": [
    {
      "destination_amount": {"currency": "USD", "issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B", "value": "1"},
      "paths_computed": [],
      "source_amount": "1000000"
    }
  ],
  "destination_account": "rDest",
  "destination_amount": "-1",
  "destination_currencies": ["USD"],
  "id": "req-1",
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54321,
  "source_account": "rSrc",
  "validated": true
}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got path.RipplePathFindResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, "-1", got.DestinationAmount)
	require.Len(t, got.Alternatives, 1)
	require.Equal(t, map[string]any{"currency": "USD", "issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B", "value": "1"}, got.Alternatives[0].DestinationAmount)
	require.Equal(t, "req-1", got.ID)
	require.Equal(t, common.LedgerHash("842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"), got.LedgerHash)
	require.Equal(t, common.LedgerIndex(54321), got.LedgerIndex)
}
