package server_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server/types"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

const testAmendmentID = "4C97EBA926031A7CF7D7B36FDE3ED66DDA5421192D63DE53FFB46E43B9DC8373"

func featureAllResponseFixture() (server.FeatureAllResponse, string) {
	r := server.FeatureAllResponse{
		Features: map[string]types.FeatureStatus{
			"feature1": {
				Enabled:     true,
				Majority:    770472000,
				Name:        "feature1",
				Supported:   true,
				Vetoed:      types.FeatureVetoed{Bool: new(false)},
				Count:       new(uint32(0)),
				Threshold:   new(uint32(28)),
				Validations: new(uint32(35)),
			},
			"feature2": {
				Enabled:   false,
				Name:      "feature2",
				Supported: false,
				Vetoed:    types.FeatureVetoed{Text: "Obsolete"},
			},
		},
		LedgerHash:  "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
		LedgerIndex: 54300932,
		Validated:   new(true),
	}
	s := `{
	"features": {
		"feature1": {
			"enabled": true,
			"majority": 770472000,
			"name": "feature1",
			"supported": true,
			"vetoed": false,
			"count": 0,
			"threshold": 28,
			"validations": 35
		},
		"feature2": {
			"enabled": false,
			"name": "feature2",
			"supported": false,
			"vetoed": "Obsolete"
		}
	},
	"ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
	"ledger_index": 54300932,
	"validated": true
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
		Features: map[string]types.FeatureStatus{
			testAmendmentID: {
				Enabled:   true,
				Name:      "feature1",
				Supported: true,
				Vetoed:    types.FeatureVetoed{Bool: new(false)},
			},
		},
	}
	s := `{
	"` + testAmendmentID + `": {
		"enabled": true,
		"name": "feature1",
		"supported": true,
		"vetoed": false
	}
}`
	return r, s
}

func TestFeatureOneResponseSerialize(t *testing.T) {
	value, payload := featureOneResponseFixture()
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	require.JSONEq(t, payload, string(encoded))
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
		want    server.FeatureResponse
	}{
		{
			name: "websocket result with top-level majority",
			payload: `{
  "` + testAmendmentID + `": {
    "enabled": false,
    "name": "MultiSignReserve",
    "supported": true,
    "vetoed": false
  },
  "majority": 770472000
}`,
			want: server.FeatureResponse{
				Features: map[string]types.FeatureStatus{
					testAmendmentID: {
						Enabled:   false,
						Name:      "MultiSignReserve",
						Supported: true,
						Vetoed:    types.FeatureVetoed{Bool: new(false)},
					},
				},
				Majority: new(uint32(770472000)),
			},
		},
		{
			name: "zero majority and null validated preserved cleanly",
			payload: `{
  "` + testAmendmentID + `": {
    "enabled": false,
    "name": "MultiSignReserve",
    "supported": true
  },
  "majority": 0,
  "validated": null
}`,
			want: server.FeatureResponse{
				Features: map[string]types.FeatureStatus{
					testAmendmentID: {
						Enabled:   false,
						Name:      "MultiSignReserve",
						Supported: true,
					},
				},
				Majority:  new(uint32(0)),
				Validated: nil,
			},
		},
		{
			name: "http json-rpc result with status, warnings, and top-level majority",
			payload: `{
  "` + testAmendmentID + `": {
    "enabled": false,
    "name": "MultiSignReserve",
    "supported": true
  },
  "majority": 770472000,
  "status": "success",
  "warnings": [{"id": 1004, "message": "test"}]
}`,
			want: server.FeatureResponse{
				Features: map[string]types.FeatureStatus{
					testAmendmentID: {
						Enabled:   false,
						Name:      "MultiSignReserve",
						Supported: true,
					},
				},
				Majority: new(uint32(770472000)),
			},
		},
		{
			name: "clio result with ledger metadata and api_version",
			payload: `{
  "` + testAmendmentID + `": {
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
			want: server.FeatureResponse{
				Features: map[string]types.FeatureStatus{
					testAmendmentID: {
						Enabled:   false,
						Name:      "MultiSignReserve",
						Supported: true,
					},
				},
				Majority:    new(uint32(770472000)),
				LedgerHash:  common.LedgerHash("842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"),
				LedgerIndex: 54300932,
				Validated:   new(true),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotJSON server.FeatureResponse
			require.NoError(t, json.Unmarshal([]byte(tt.payload), &gotJSON))
			require.Equal(t, tt.want, gotJSON)

			// Round-trip keeps majority at top level, not duplicated into the amendment entry.
			reEncoded, err := json.Marshal(gotJSON)
			require.NoError(t, err)
			var top map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(reEncoded, &top))
			require.Contains(t, top, "majority")
			require.NotContains(t, string(top[testAmendmentID]), `"majority"`)

			var raw map[string]any
			dec := json.NewDecoder(strings.NewReader(tt.payload))
			dec.UseNumber()
			require.NoError(t, dec.Decode(&raw))

			var gotClient server.FeatureResponse
			require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
			require.Equal(t, tt.want, gotClient)
		})
	}

	// Reject malformed 64-hex amendment values and include field names in envelope decode errors.
	var bad server.FeatureResponse
	err := json.Unmarshal([]byte(`{"`+testAmendmentID+`":false}`), &bad)
	require.ErrorIs(t, err, server.ErrInvalidFeatureResponse)
	require.Contains(t, err.Error(), testAmendmentID)

	err = json.Unmarshal([]byte(`{"majority":"bad"}`), &bad)
	require.ErrorIs(t, err, server.ErrInvalidFeatureResponse)
	require.Contains(t, err.Error(), "majority")

	// Ignore unknown non-amendment object keys for forward compatibility.
	var withUnknown server.FeatureResponse
	require.NoError(t, json.Unmarshal([]byte(`{"`+testAmendmentID+`":{"enabled":true,"supported":true},"future_metadata":{"nested":1}}`), &withUnknown))
	require.Len(t, withUnknown.Features, 1)
	require.True(t, withUnknown.Features[testAmendmentID].Enabled)

	var nilResp *server.FeatureResponse
	var inv *json.InvalidUnmarshalError
	require.ErrorAs(t, nilResp.UnmarshalJSON([]byte(`{}`)), &inv)

	// Top-level null leaves the receiver unchanged, matching encoding/json and UnmarshalStruct.
	nonNil := server.FeatureResponse{Features: map[string]types.FeatureStatus{testAmendmentID: {Name: "keep"}}}
	require.NoError(t, json.Unmarshal([]byte(`null`), &nonNil))
	require.Equal(t, "keep", nonNil.Features[testAmendmentID].Name)
}
