package server_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func featureAllResponseFixture() (server.FeatureAllResponse, string) {
	r := server.FeatureAllResponse{
		Features: map[string]types.FeatureStatus{
			"feature1": {Enabled: true, Majority: 770472000, Name: "feature1", Supported: true},
			"feature2": {Enabled: false, Name: "feature2", Supported: false},
		},
	}
	s := `{
	"features": {
		"feature1": {
			"enabled": true,
			"majority": 770472000,
			"name": "feature1",
			"supported": true
		},
		"feature2": {
			"enabled": false,
			"name": "feature2",
			"supported": false
		}
	}
}`
	return r, s
}

func TestFeatureAllResponseSerialize(t *testing.T) {
	value, payload := featureAllResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestFeatureAllResponseJSONDecode(t *testing.T) {
	want, payload := featureAllResponseFixture()
	var got server.FeatureAllResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestFeatureAllResponseClientDecode(t *testing.T) {
	want, payload := featureAllResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got server.FeatureAllResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestFeatureOneRequest(t *testing.T) {
	r := server.FeatureOneRequest{
		Feature: "feature1",
	}

	s := `{
	"feature": "feature1"
}`

	if err := testutil.Serialize(t, r, s); err != nil {
		t.Fatal(err)
	}
}

func featureOneResponseFixture() (server.FeatureResponse, string) {
	r := server.FeatureResponse{
		"feature1": {Enabled: true, Name: "feature1", Supported: true},
	}
	s := `{
	"feature1": {
		"enabled": true,
		"name": "feature1",
		"supported": true
	}
}`
	return r, s
}

func TestFeatureOneResponseSerialize(t *testing.T) {
	value, payload := featureOneResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestFeatureOneResponseJSONDecode(t *testing.T) {
	want, payload := featureOneResponseFixture()
	var got server.FeatureResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestFeatureOneResponseClientDecode(t *testing.T) {
	want, payload := featureOneResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got server.FeatureResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}

func TestFeatureOneResponseTopLevelMajorityDecode(t *testing.T) {
	tests := []struct {
		name    string
		payload string
	}{
		{
			name: "websocket result with top-level majority",
			payload: `{
  "4C97EBA926031A7CF7D7B36FDE3ED66DDA5421192D63DE53FFB46E43B9DC8373": {
    "enabled": false,
    "name": "MultiSignReserve",
    "supported": true
  },
  "majority": 770472000
}`,
		},
		{
			name: "http json-rpc result with status and top-level majority",
			payload: `{
  "4C97EBA926031A7CF7D7B36FDE3ED66DDA5421192D63DE53FFB46E43B9DC8373": {
    "enabled": false,
    "name": "MultiSignReserve",
    "supported": true
  },
  "majority": 770472000,
  "status": "success"
}`,
		},
		{
			name: "clio result with ledger metadata and api_version",
			payload: `{
  "4C97EBA926031A7CF7D7B36FDE3ED66DDA5421192D63DE53FFB46E43B9DC8373": {
    "enabled": false,
    "name": "MultiSignReserve",
    "supported": true
  },
  "majority": 770472000,
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54300932,
  "validated": true,
  "api_version": 2
}`,
		},
	}

	want := server.FeatureResponse{
		"4C97EBA926031A7CF7D7B36FDE3ED66DDA5421192D63DE53FFB46E43B9DC8373": {
			Enabled:   false,
			Majority:  770472000,
			Name:      "MultiSignReserve",
			Supported: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotJSON server.FeatureResponse
			require.NoError(t, json.Unmarshal([]byte(tt.payload), &gotJSON))
			require.Equal(t, want, gotJSON)

			var raw map[string]any
			dec := json.NewDecoder(strings.NewReader(tt.payload))
			dec.UseNumber()
			require.NoError(t, dec.Decode(&raw))

			var gotClient server.FeatureResponse
			require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
			require.Equal(t, want, gotClient)
		})
	}

	var nilResp *server.FeatureResponse
	var inv *json.InvalidUnmarshalError
	require.ErrorAs(t, nilResp.UnmarshalJSON([]byte(`{}`)), &inv)

	nonNil := server.FeatureResponse{"k": {Name: "keep"}}
	require.NoError(t, json.Unmarshal([]byte(`null`), &nonNil))
	require.Nil(t, nonNil)
}
