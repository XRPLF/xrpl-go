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
	"github.com/stretchr/testify/require"
)

func TestLedgerDataRequest(t *testing.T) {
	s := ledgerquery.DataRequest{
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

func ledgerDataResponseFixture() (ledgerquery.DataResponse, string) {
	payload := `{
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 6,
  "validated": true,
  "state": [
    {
      "data": "0000000000000000",
      "index": "1B8590C01B0006EDFA9ED60296DD052DC5E90F99147FE0D93"
    }
  ]
}`
	expected := ledgerquery.DataResponse{
		LedgerHash:  "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
		LedgerIndex: 6,
		Validated:   true,
		State: []ledgertypes.State{
			{
				Data:  "0000000000000000",
				Index: "1B8590C01B0006EDFA9ED60296DD052DC5E90F99147FE0D93",
			},
		},
	}
	return expected, payload
}

func TestLedgerDataResponseJSONMode(t *testing.T) {
	payload := `{
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 6,
  "validated": true,
  "ledger": {
    "account_hash": "53BD4650A024E27DEB52DBB6A52EDB26528B987EC61C895C48D1EB44CEDD9AD3",
    "close_flags": 0,
    "close_time": 638329241,
    "close_time_human": "2020-Mar-24 01:40:41.000000000 UTC",
    "close_time_iso": "2020-03-24T01:40:41Z",
    "close_time_resolution": 10,
    "closed": true,
    "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
    "ledger_index": 6,
    "parent_close_time": 638329240,
    "parent_hash": "DF68B3BCABD31097634BABF0BDC87932D43D26E458BFEEFD36ADF2B3D94998C0",
    "total_coins": "99999999999999997",
    "transaction_hash": "50B3A8FE2C5620E43AA57564209AEDFEA3E868CFA2F6E4AB4B9E55A7A62AAF7B"
  },
  "state": [
    {
      "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
      "Balance": "100000000",
      "Flags": 0,
      "LedgerEntryType": "AccountRoot",
      "index": "2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4D92FCEE0821C0201E2E9A8"
    }
  ]
}`

	var gotJSON ledgerquery.DataResponse
	require.NoError(t, json.Unmarshal([]byte(payload), &gotJSON))
	require.Equal(t, common.LedgerIndex(6), gotJSON.LedgerIndex)
	require.True(t, gotJSON.Validated)
	require.NotNil(t, gotJSON.Ledger)
	require.Equal(t, "2020-03-24T01:40:41Z", gotJSON.Ledger.CloseTimeISO)
	require.Len(t, gotJSON.State, 1)
	require.Equal(t, "2B6AC232AA4C4BE41BF49D2459FA4A0347E1B543A4D92FCEE0821C0201E2E9A8", gotJSON.State[0].Index)
	require.Equal(t, "AccountRoot", string(gotJSON.State[0].LedgerEntryType))
	require.Equal(t, "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", gotJSON.State[0].LedgerObject["Account"])
	require.Equal(t, "100000000", gotJSON.State[0].LedgerObject["Balance"])

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))
	var gotClient ledgerquery.DataResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
	require.Equal(t, gotJSON.LedgerIndex, gotClient.LedgerIndex)
	require.Equal(t, gotJSON.State[0].Index, gotClient.State[0].Index)
	require.Equal(t, gotJSON.State[0].LedgerEntryType, gotClient.State[0].LedgerEntryType)
	require.Equal(t, "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", gotClient.State[0].LedgerObject["Account"])
	require.Equal(t, "100000000", gotClient.State[0].LedgerObject["Balance"])

	roundTrip, err := json.Marshal(gotJSON)
	require.NoError(t, err)
	require.JSONEq(t, payload, string(roundTrip))
}

func TestLedgerDataResponseSerialize(t *testing.T) {
	value, payload := ledgerDataResponseFixture()
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	require.JSONEq(t, payload, string(encoded))
}

func TestLedgerDataResponseJSONDecode(t *testing.T) {
	want, payload := ledgerDataResponseFixture()
	var got ledgerquery.DataResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestLedgerDataResponseClientDecode(t *testing.T) {
	want, payload := ledgerDataResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got ledgerquery.DataResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestLedgerDataResponseBinaryFirstPageHeader(t *testing.T) {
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
	var got ledgerquery.DataResponse
	require.NoError(t, json.Unmarshal([]byte(payload), &got))
	require.NotNil(t, got.Ledger)
	require.True(t, got.Ledger.Closed)
	require.Equal(t, "ABCD1234", got.Ledger.LedgerData)

	encoded, err := json.Marshal(got)
	require.NoError(t, err)
	require.JSONEq(t, payload, string(encoded))
}

func TestStateCodecEdgeCases(t *testing.T) {
	t.Run("nil receiver returns InvalidUnmarshalError", func(t *testing.T) {
		var s *ledgertypes.State
		var inv *json.InvalidUnmarshalError
		err := s.UnmarshalJSON([]byte(`{"index":"AAA"}`))
		require.ErrorAs(t, err, &inv)
	})

	t.Run("top-level null leaves receiver unchanged", func(t *testing.T) {
		s := ledgertypes.State{Data: "BEEF", Index: "AAA"}
		require.NoError(t, json.Unmarshal([]byte(`null`), &s))
		require.Equal(t, ledgertypes.State{Data: "BEEF", Index: "AAA"}, s)
	})

	t.Run("wrong field types and null fields return error without mutating receiver", func(t *testing.T) {
		orig := ledgertypes.State{Data: "BEEF", Index: "AAA"}
		for _, bad := range []string{
			`{"index":123}`,
			`{"index":null}`,
			`{"data":false}`,
			`{"data":null}`,
			`{"LedgerEntryType":[]}`,
			`{"LedgerEntryType":null}`,
		} {
			s := orig
			require.ErrorIs(t, json.Unmarshal([]byte(bad), &s), ledgertypes.ErrInvalidStateField, bad)
			require.Equal(t, orig, s)
		}
	})

	t.Run("empty lowercase data is rejected", func(t *testing.T) {
		s := ledgertypes.State{Index: "KEEP", Data: "AABB"}
		require.ErrorIs(t, json.Unmarshal([]byte(`{"data":"","index":"AAA"}`), &s), ledgertypes.ErrInvalidStateField)
		require.Equal(t, ledgertypes.State{Index: "KEEP", Data: "AABB"}, s)
	})

	t.Run("uppercase Data field on DID stays JSON mode", func(t *testing.T) {
		payload := `{"Account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","Data":"ABCD","LedgerEntryType":"DID","index":"AAA"}`
		var s ledgertypes.State
		require.NoError(t, json.Unmarshal([]byte(payload), &s))
		require.Empty(t, s.Data)
		require.Equal(t, "DID", string(s.LedgerEntryType))
		require.Equal(t, "ABCD", s.LedgerObject["Data"])
	})

	t.Run("index-only state round trips", func(t *testing.T) {
		raw, err := json.Marshal(ledgertypes.State{Index: "AAA"})
		require.NoError(t, err)
		require.JSONEq(t, `{"index":"AAA"}`, string(raw))
		var decoded ledgertypes.State
		require.NoError(t, json.Unmarshal(raw, &decoded))
		require.Equal(t, "AAA", decoded.Index)
	})

	t.Run("struct fields override stale LedgerObject keys on marshal", func(t *testing.T) {
		var s ledgertypes.State
		require.NoError(t, json.Unmarshal([]byte(`{"Account":"rA","LedgerEntryType":"AccountRoot","index":"old"}`), &s))
		s.Index = "new"
		s.LedgerEntryType = "Offer"

		encoded, err := json.Marshal(s)
		require.NoError(t, err)
		require.JSONEq(t, `{"Account":"rA","LedgerEntryType":"Offer","index":"new"}`, string(encoded))
		require.Equal(t, "old", s.LedgerObject["index"])
		require.Equal(t, "AccountRoot", s.LedgerObject["LedgerEntryType"])
	})
}
