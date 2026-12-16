package v1

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestLedgerDataRequest(t *testing.T) {
	s := DataRequest{
		LedgerIndex: common.Closed,
		Binary:      true,
		Limit:       5,
	}
	j := `{
	"ledger_index": "closed",
	"binary": true,
	"limit": 5
}`
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestLedgerDataResponseV1(t *testing.T) {
	t.Run("first page binary header", func(t *testing.T) {
		payload := `{
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 6,
  "validated": true,
  "ledger": {
    "closed": true,
    "ledger_data": "ABCD1234"
  },
  "state": [
    {
      "data": "0000000000000000",
      "index": "1B8590C01B0006EDFA9ED60296DD052DC5E90F99147FE0D93"
    }
  ]
}`
		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		require.NoError(t, dec.Decode(&raw))

		var got DataResponse
		require.NoError(t, clientinternal.DecodeResultInto(raw, &got))
		require.Equal(t, uint32(6), got.LedgerIndex)
		require.True(t, got.Validated)
		require.NotNil(t, got.Ledger)
		require.True(t, got.Ledger.Closed)
		require.Equal(t, "ABCD1234", got.Ledger.LedgerData)
		require.Len(t, got.State, 1)
		require.Equal(t, "0000000000000000", got.State[0].Data)

		encoded, err := json.Marshal(got)
		require.NoError(t, err)
		require.JSONEq(t, payload, string(encoded))
	})

	t.Run("later page without header and current index", func(t *testing.T) {
		payload := `{
  "ledger_current_index": 7,
  "marker": "NEXT_PAGE",
  "state": [
    {
      "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
      "LedgerEntryType": "AccountRoot",
      "index": "2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4D92FCEE0821C0201E2E9A8"
    }
  ],
  "validated": false
}`
		var got DataResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &got))
		require.Equal(t, common.LedgerIndex(7), got.LedgerCurrentIndex)
		require.Nil(t, got.Ledger)
		require.Equal(t, "NEXT_PAGE", got.Marker)
		require.Len(t, got.State, 1)
		require.Equal(t, "AccountRoot", string(got.State[0].LedgerEntryType))

		encoded, err := json.Marshal(got)
		require.NoError(t, err)
		require.JSONEq(t, payload, string(encoded))
	})
}
