package v1

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	ledgertypesv1 "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/v1/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestLedgerRequest(t *testing.T) {
	s := Request{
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

func TestLedgerResponse(t *testing.T) {
	s := Response{
		Ledger: &ledgertypesv1.BaseLedger{
			AccountHash:         "53BD4650A024E27DEB52DBB6A52EDB26528B987EC61C895C48D1EB44CEDD9AD3",
			CloseTime:           638329241,
			CloseTimeHuman:      "2020-Mar-24 01:40:41.000000000 UTC",
			CloseTimeResolution: 10,
			Closed:              true,
			LedgerHash:          "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B",
			LedgerIndex:         "54300932",
			ParentCloseTime:     638329240,
			ParentHash:          "DF68B3BCABD31097634BABF0BDC87932D43D26E458BFEEFD36ADF2B3D94998C0",
			TotalCoins:          types.XRPCurrencyAmount(99991024049648900),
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
		"ledger_index": "54300932",
		"parent_close_time": 638329240,
		"parent_hash": "DF68B3BCABD31097634BABF0BDC87932D43D26E458BFEEFD36ADF2B3D94998C0",
		"total_coins": "99991024049648900",
		"transaction_hash": "50B3A8FE2C5620E43AA57564209AEDFEA3E868CFA2F6E4AB4B9E55A7A62AAF7B"
	},
	"ledger_hash": "1723099E269C77C4BDE86C83FA6415D71CF20AA5CB4A94E5C388ED97123FB55B",
	"ledger_index": 54300932,
	"validated": true
}`
	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestLedgerV1UnexpandedAccountStateAndQueue(t *testing.T) {
	payload := `{
  "ledger": {
    "accountState": ["2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4D92FCEE0821C0201E2E9A8"],
    "closed": false,
    "ledger_index": "54300933",
    "close_time_iso": "2020-03-24T01:40:41Z",
    "close_time_estimated": true,
    "ledger_data": "AABBCC"
  },
  "ledger_current_index": 54300933,
  "queue_data": [
    {
      "account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
      "tx": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
      "retries_remaining": 10,
      "preflight_result": "tesSUCCESS",
      "LastLedgerSequence": 54300950
    }
  ]
}`
	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var got Response
	require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
	require.Equal(t, common.LedgerIndex(54300933), got.LedgerCurrentIndex)
	require.Equal(t, []any{"2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4D92FCEE0821C0201E2E9A8"}, got.Ledger.AccountState)
	require.Equal(t, "AABBCC", got.Ledger.LedgerData)
	require.Len(t, got.QueueData, 1)
	require.Equal(t, "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F", got.QueueData[0].Tx)
	require.Equal(t, uint32(54300950), got.QueueData[0].LastLedgerSequence)

	t.Run("paired open and closed v1 response", func(t *testing.T) {
		paired := `{"closed":{"ledger":{"closed":true,"ledger_data":"AABB"}},"open":{"ledger":{"closed":false,"ledger_index":"101","parent_hash":"CC"}}}`
		var pairedRaw map[string]any
		d := json.NewDecoder(strings.NewReader(paired))
		d.UseNumber()
		require.NoError(t, d.Decode(&pairedRaw))
		var resp Response
		require.NoError(t, clientinternal.DecodeResultInto(pairedRaw, &resp))
		require.Nil(t, resp.Ledger)
		require.NotNil(t, resp.Closed)
		require.NotNil(t, resp.Open)
		require.Equal(t, "AABB", resp.Closed.Ledger.LedgerData)
		require.Equal(t, "101", resp.Open.Ledger.LedgerIndex)
	})

	t.Run("open v1 ledger marshal preserves populated fields without hashes", func(t *testing.T) {
		in := ledgertypesv1.BaseLedger{
			LedgerIndex: "5",
			CloseTime:   77,
			TotalCoins:  types.XRPCurrencyAmount(100),
		}
		encoded, err := json.Marshal(in)
		require.NoError(t, err)
		var decoded ledgertypesv1.BaseLedger
		require.NoError(t, json.Unmarshal(encoded, &decoded))
		require.Equal(t, in, decoded)
	})
}
