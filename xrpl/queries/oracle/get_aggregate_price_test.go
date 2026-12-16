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
		TimeThreshold: new(uint32(3600)),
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
	require.NoError(t, s.Validate())
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}

	t.Run("explicit zero time_threshold is serialized while nil is omitted", func(t *testing.T) {
		zeroReq := s
		zeroReq.TimeThreshold = new(uint32(0))
		encZero, err := json.Marshal(zeroReq)
		require.NoError(t, err)
		require.Contains(t, string(encZero), `"time_threshold":0`)

		nilReq := s
		nilReq.TimeThreshold = nil
		encNil, err := json.Marshal(nilReq)
		require.NoError(t, err)
		require.NotContains(t, string(encNil), `"time_threshold"`)
	})

	t.Run("stateless validation bounds", func(t *testing.T) {
		require.ErrorIs(t, (&GetAggregatePriceRequest{QuoteAsset: "USD", Oracles: s.Oracles}).Validate(), ErrMissingBaseAsset)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", Oracles: s.Oracles}).Validate(), ErrMissingQuoteAsset)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD"}).Validate(), ErrInvalidOracleCount)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: make([]types.Oracle, 201)}).Validate(), ErrInvalidOracleCount)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{}}}).Validate(), ErrInvalidOracle)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{Account: "rA", OracleDocumentID: -1}}}).Validate(), ErrInvalidOracle)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{Account: "rA", OracleDocumentID: json.Number("01")}}}).Validate(), ErrInvalidOracle)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{Account: "rA", OracleDocumentID: "+"}}}).Validate(), ErrInvalidOracle)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{Account: "rA", OracleDocumentID: "++7"}}}).Validate(), ErrInvalidOracle)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{Account: "rA", OracleDocumentID: "+-7"}}}).Validate(), ErrInvalidOracle)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{Account: "rA", OracleDocumentID: "-0"}}}).Validate(), ErrInvalidOracle)
		type customDocID uint32
		type customDocIDString string
		var nilDocID *uint32
		require.NoError(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{
			{Account: "rA", OracleDocumentID: 0},
			{Account: "rB", OracleDocumentID: float64(5)},
			{Account: "rC", OracleDocumentID: new(uint32(4))},
			{Account: "rD", OracleDocumentID: customDocID(7)},
			{Account: "rE", OracleDocumentID: "+7"},
			{Account: "rF", OracleDocumentID: customDocIDString("+7")},
		}, Trim: 25}).Validate())
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: []types.Oracle{{Account: "rA", OracleDocumentID: nilDocID}}}).Validate(), ErrInvalidOracle)
		require.ErrorIs(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: s.Oracles, Trim: 26}).Validate(), ErrInvalidTrim)
		// Clio accepts both ledger_hash and ledger_index (prioritizing ledger_hash).
		require.NoError(t, (&GetAggregatePriceRequest{BaseAsset: "XRP", QuoteAsset: "USD", Oracles: s.Oracles, LedgerHash: "AA", LedgerIndex: common.Validated}).Validate())
	})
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

	indexReq := GetAggregatePriceRequest{
		BaseAsset:   "XRP",
		QuoteAsset:  "USD",
		Oracles:     []types.Oracle{{Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu", OracleDocumentID: uint32(123)}},
		LedgerIndex: common.LedgerIndex(54321),
	}
	encoded, err = json.Marshal(indexReq)
	require.NoError(t, err)
	require.JSONEq(t, `{"base_asset":"XRP","quote_asset":"USD","oracles":[{"account":"rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu","oracle_document_id":123}],"ledger_index":54321}`, string(encoded))

	namedReq := GetAggregatePriceRequest{
		BaseAsset:   "XRP",
		QuoteAsset:  "USD",
		Oracles:     []types.Oracle{{Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu", OracleDocumentID: json.Number("7")}},
		LedgerIndex: common.Validated,
	}
	require.NoError(t, namedReq.Validate())
	encoded, err = json.Marshal(namedReq)
	require.NoError(t, err)
	require.JSONEq(t, `{"base_asset":"XRP","quote_asset":"USD","oracles":[{"account":"rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu","oracle_document_id":7}],"ledger_index":"validated"}`, string(encoded))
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
