package oracle

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/oracle/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestGetAggregatePriceRequest(t *testing.T) {
	s := GetAggregatePriceRequest{
		BaseAsset:  "XRP",
		QuoteAsset: "USD",
		Oracles: []types.Oracle{
			{
				Account:          "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
				OracleDocumentID: "123",
			},
		},
		Trim:          10,
		TimeThreshold: 3600,
		LedgerIndex:   common.Validated,
	}

	j := `{
	"base_asset": "XRP",
	"quote_asset": "USD",
	"oracles": [
		{
			"account": "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
			"oracle_document_id": "123"
		}
	],
	"trim": 10,
	"time_threshold": 3600,
	"ledger_index": "validated"
}`
	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestGetAggregatePriceRequestLedgerSelectors(t *testing.T) {
	hashReq := GetAggregatePriceRequest{
		BaseAsset:  "XRP",
		QuoteAsset: "USD",
		Oracles:    []types.Oracle{{Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu", OracleDocumentID: "123"}},
		LedgerHash: "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
	}
	encoded, err := json.Marshal(hashReq)
	require.NoError(t, err)
	require.JSONEq(t, `{"base_asset":"XRP","quote_asset":"USD","oracles":[{"account":"rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu","oracle_document_id":"123"}],"ledger_hash":"842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"}`, string(encoded))

	var numeric GetAggregatePriceRequest
	require.NoError(t, json.Unmarshal([]byte(`{"base_asset":"XRP","quote_asset":"USD","oracles":[],"ledger_index":54321}`), &numeric))
	require.Equal(t, common.LedgerIndex(54321), numeric.LedgerIndex)

	var named GetAggregatePriceRequest
	require.NoError(t, json.Unmarshal([]byte(`{"base_asset":"XRP","quote_asset":"USD","oracles":[],"ledger_index":"validated"}`), &named))
	require.Equal(t, common.Validated, named.LedgerIndex)

	var invalid GetAggregatePriceRequest
	require.ErrorIs(t, json.Unmarshal([]byte(`{"base_asset":"XRP","quote_asset":"USD","oracles":[],"ledger_index":"bogus"}`), &invalid), common.ErrInvalidLedgerSpecifier)

	existing := GetAggregatePriceRequest{BaseAsset: "KEEP", LedgerIndex: common.Closed}
	require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
	require.Equal(t, GetAggregatePriceRequest{BaseAsset: "KEEP", LedgerIndex: common.Closed}, existing)

	var nilReq *GetAggregatePriceRequest
	var inv *json.InvalidUnmarshalError
	require.ErrorAs(t, nilReq.UnmarshalJSON([]byte(`{}`)), &inv)
}

func getAggregatePriceResponseFixture() (GetAggregatePriceResponse, string) {
	s := GetAggregatePriceResponse{
		EntireSet: types.Set{
			Mean:              "0.5123",
			Size:              10,
			StandardDeviation: "0.0123",
		},
		TrimmedSet: types.Set{
			Mean:              "0.5100",
			Size:              8,
			StandardDeviation: "0.0100",
		},
		Median:             "0.5110",
		Time:               1609459200,
		LedgerCurrentIndex: 54321,
		Validated:          true,
	}
	j := `{
	"entire_set": {
		"mean": "0.5123",
		"size": 10,
		"standard_deviation": "0.0123"
	},
	"trimmed_set": {
		"mean": "0.5100",
		"size": 8,
		"standard_deviation": "0.0100"
	},
	"median": "0.5110",
	"time": 1609459200,
	"ledger_current_index": 54321,
	"validated": true
}`
	return s, j
}

func TestGetAggregatePriceResponseSerialize(t *testing.T) {
	value, payload := getAggregatePriceResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestGetAggregatePriceResponseJSONDecode(t *testing.T) {
	want, payload := getAggregatePriceResponseFixture()
	var got GetAggregatePriceResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestGetAggregatePriceResponseClientDecode(t *testing.T) {
	want, payload := getAggregatePriceResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got GetAggregatePriceResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestGetAggregatePriceClosedLedgerFields(t *testing.T) {
	payload := `{
  "entire_set": {"mean": "0.5", "size": 1, "standard_deviation": "0"},
  "median": "0.5",
  "time": 1609459200,
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54321,
  "validated": true
}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got GetAggregatePriceResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, common.LedgerHash("842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"), got.LedgerHash)
	require.Equal(t, common.LedgerIndex(54321), got.LedgerIndex)
	require.True(t, got.Validated)
}
