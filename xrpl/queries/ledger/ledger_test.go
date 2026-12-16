package ledger_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	ledgerquery "github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	ledgertypes "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestLedgerRequest(t *testing.T) {
	s := ledgerquery.Request{
		LedgerHash:  "abc",
		LedgerIndex: common.LedgerIndex(123),
	}
	j := `{
	"ledger_hash": "abc",
	"ledger_index": 123
}`
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func ledgerResponseFixture() (ledgerquery.Response, string) {
	s := ledgerquery.Response{
		Ledger: &ledgertypes.BaseLedger{
			AccountHash:         "53BD4650A024E27DEB52DBB6A52EDB26528B987EC61C895C48D1EB44CEDD9AD3",
			CloseTime:           638329241,
			CloseTimeHuman:      "2020-Mar-24 01:40:41.000000000 UTC",
			CloseTimeResolution: 10,
			Closed:              true,
			LedgerHash:          "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B",
			LedgerIndex:         54300932,
			ParentCloseTime:     638329240,
			ParentHash:          "DF68B3BCABD31097634BABF0BDC87932D43D26E458BFEEFD36ADF2B3D94998C0",
			TotalCoins:          types.XRPCurrencyAmount(99999999999999997),
			TransactionHash:     "50B3A8FE2C5620E43AA57564209AEDFEA3E868CFA2F6E4AB4B9E55A7A62AAF7B",
		},
		LedgerHash:  "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B",
		LedgerIndex: 54300932,
		Validated:   new(true),
	}
	j := `{
	"ledger": {
		"account_hash": "53BD4650A024E27DEB52DBB6A52EDB26528B987EC61C895C48D1EB44CEDD9AD3",
		"close_flags": 0,
		"close_time": 638329241,
		"close_time_human": "2020-Mar-24 01:40:41.000000000 UTC",
		"close_time_resolution": 10,
		"closed": true,
		"ledger_hash": "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B",
		"ledger_index": 54300932,
		"parent_close_time": 638329240,
		"parent_hash": "DF68B3BCABD31097634BABF0BDC87932D43D26E458BFEEFD36ADF2B3D94998C0",
		"total_coins": "99999999999999997",
		"transaction_hash": "50B3A8FE2C5620E43AA57564209AEDFEA3E868CFA2F6E4AB4B9E55A7A62AAF7B"
	},
	"ledger_hash": "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B",
	"ledger_index": 54300932,
	"validated": true
}`
	return s, j
}

func TestLedgerResponseSerialize(t *testing.T) {
	value, payload := ledgerResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestLedgerResponseJSONDecode(t *testing.T) {
	want, payload := ledgerResponseFixture()
	var got ledgerquery.Response
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestLedgerResponseClientDecode(t *testing.T) {
	want, payload := ledgerResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got ledgerquery.Response
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestLedgerResponseVariants(t *testing.T) {
	payload := `{
  "ledger": {
    "account_hash": "53BD4650A024E27DEB52DBB6A52EDB26528B987EC61C895C48D1EB44CEDD9AD3",
    "accountState": [
      "2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4D92FCEE0821C0201E2E9A8",
      {"LedgerEntryType": "AccountRoot", "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"}
    ],
    "close_flags": 0,
    "close_time": 638329241,
    "close_time_estimated": true,
    "close_time_human": "2020-Mar-24 01:40:41.000000000 UTC",
    "close_time_iso": "2020-03-24T01:40:41Z",
    "close_time_resolution": 10,
    "closed": false,
    "ledger_data": "DEADBEEF",
    "ledger_hash": "",
    "ledger_index": 54300933,
    "parent_close_time": 638329240,
    "parent_hash": "DF68B3BCABD31097634BABF0BDC87932D43D26E458BFEEFD36ADF2B3D94998C0",
    "total_coins": "99999999999999997",
    "transaction_hash": "0000000000000000000000000000000000000000000000000000000000000000"
  },
  "ledger_current_index": 54300933,
  "queue_data": [
    {
      "account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
      "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
      "tx_json": {"TransactionType": "OfferCreate", "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"},
      "owner_funds": "5000000",
      "validated": false,
      "retries_remaining": 10,
      "preflight_result": "tesSUCCESS",
      "LastLedgerSequence": 54300950
    },
    {
      "account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
      "hash": "A08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
      "tx_blob": "120000",
      "retries_remaining": 9,
      "preflight_result": "tesSUCCESS",
      "LastLedgerSequence": 54300951
    }
  ]
}`

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got ledgerquery.Response
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, common.LedgerIndex(54300933), got.LedgerCurrentIndex)
	require.Equal(t, "2020-03-24T01:40:41Z", got.Ledger.CloseTimeISO)
	require.True(t, got.Ledger.CloseTimeEstimated)
	require.Equal(t, "DEADBEEF", got.Ledger.LedgerData)
	require.Len(t, got.Ledger.AccountState, 2)
	require.Equal(t, "2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4D92FCEE0821C0201E2E9A8", got.Ledger.AccountState[0])
	require.Len(t, got.QueueData, 2)
	require.Equal(t, types.Hash256("E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"), got.QueueData[0].Hash)
	require.Equal(t, "OfferCreate", got.QueueData[0].TxJSON["TransactionType"])
	require.Equal(t, "5000000", got.QueueData[0].OwnerFunds)
	require.NotNil(t, got.QueueData[0].Validated)
	require.False(t, *got.QueueData[0].Validated)
	require.Empty(t, got.QueueData[0].TxBlob)
	require.Equal(t, uint32(54300950), got.QueueData[0].LastLedgerSequence)
	require.Equal(t, types.Hash256("A08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"), got.QueueData[1].Hash)
	require.Equal(t, "120000", got.QueueData[1].TxBlob)
	require.Nil(t, got.QueueData[1].Validated)
	require.Nil(t, got.QueueData[1].TxJSON)
	require.Equal(t, uint32(54300951), got.QueueData[1].LastLedgerSequence)

	encodedQueue, err := json.Marshal(got.QueueData)
	require.NoError(t, err)
	require.Contains(t, string(encodedQueue), `"validated":false`)
}

func TestLedgerResponsePairedOpenClosedAndHeaderShapes(t *testing.T) {
	t.Run("paired open and closed without selector", func(t *testing.T) {
		payload := `{
  "closed": {
    "ledger": {
      "account_hash": "53BD4650A024E27DEB52DBB6A52EDB26528B987EC61C895C48D1EB44CEDD9AD3",
      "close_flags": 0,
      "close_time": 638329241,
      "close_time_resolution": 10,
      "closed": true,
      "ledger_hash": "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B",
      "ledger_index": 100,
      "parent_close_time": 638329240,
      "parent_hash": "DF68B3BCABD31097634BABF0BDC87932D43D26E458BFEEFD36ADF2B3D94998C0",
      "total_coins": "1000000",
      "transaction_hash": "50B3A8FE2C5620E43AA57564209AEDFEA3E868CFA2F6E4AB4B9E55A7A62AAF7B"
    }
  },
  "open": {
    "ledger": {
      "closed": false,
      "ledger_index": 101,
      "parent_hash": "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B"
    }
  }
}`
		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		require.NoError(t, dec.Decode(&raw))

		var got ledgerquery.Response
		require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
		require.Nil(t, got.Ledger)
		require.Nil(t, got.Validated)
		require.NotNil(t, got.Closed)
		require.NotNil(t, got.Open)
		require.Equal(t, common.LedgerIndex(100), got.Closed.Ledger.LedgerIndex)
		require.True(t, got.Closed.Ledger.Closed)
		require.Equal(t, common.LedgerIndex(101), got.Open.Ledger.LedgerIndex)
		require.False(t, got.Open.Ledger.Closed)

		encoded, err := json.Marshal(got)
		require.NoError(t, err)
		require.JSONEq(t, payload, string(encoded))
	})

	t.Run("open binary header omits fabricated zero fields", func(t *testing.T) {
		payload := `{"ledger":{"closed":false,"transactions":[]},"ledger_current_index":101,"validated":false}`
		var got ledgerquery.Response
		require.NoError(t, json.Unmarshal([]byte(payload), &got))
		require.NotNil(t, got.Ledger)
		require.NotNil(t, got.Validated)
		require.False(t, *got.Validated)
		encoded, err := json.Marshal(got)
		require.NoError(t, err)
		require.JSONEq(t, payload, string(encoded))
	})

	t.Run("open full JSON header omits closed field", func(t *testing.T) {
		payload := `{"account_hash":"AA","close_flags":0,"close_time":0,"close_time_resolution":10,"ledger_hash":"BB","ledger_index":101,"parent_close_time":0,"parent_hash":"CC","total_coins":"100","transaction_hash":"DD"}`
		var got ledgertypes.BaseLedger
		require.NoError(t, json.Unmarshal([]byte(payload), &got))
		require.False(t, got.Closed)
		encoded, err := json.Marshal(got)
		require.NoError(t, err)
		require.JSONEq(t, payload, string(encoded))
	})
}
