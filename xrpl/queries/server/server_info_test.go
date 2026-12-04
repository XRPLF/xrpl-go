package server_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/Patel-Raj11/xrpl-go/xrpl/internal/client"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/server"
	servertypes "github.com/Patel-Raj11/xrpl-go/xrpl/queries/server/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestServerInfoNetworkIDPresence(t *testing.T) {
	tests := []struct {
		name     string
		response string
		expected uint32
		present  bool
	}{
		{name: "missing", response: `{"info":{"build_version":"1.10.0"}}`},
		{name: "explicit zero", response: `{"info":{"network_id":0,"build_version":"1.12.0"}}`, present: true},
		{name: "restricted", response: `{"info":{"network_id":21337,"build_version":"1.12.0"}}`, expected: 21337, present: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var response server.InfoResponse
			require.NoError(t, json.Unmarshal([]byte(tt.response), &response))
			if !tt.present {
				require.Nil(t, response.Info.NetworkID)
				return
			}
			require.NotNil(t, response.Info.NetworkID)
			require.Equal(t, tt.expected, *response.Info.NetworkID)
		})
	}
}

func TestServerInfoVersionParsing(t *testing.T) {
	tests := []struct {
		name                   string
		response               string
		expectedBuildVersion   string
		expectedRippledVersion string
		expectedServerVersion  string
	}{
		{
			name:                  "rippled build version",
			response:              `{"info":{"build_version":"2.5.0","network_id":0}}`,
			expectedBuildVersion:  "2.5.0",
			expectedServerVersion: "2.5.0",
		},
		{
			name:                   "Clio rippled version fallback",
			response:               `{"info":{"rippled_version":"2.4.0","network_id":1}}`,
			expectedRippledVersion: "2.4.0",
			expectedServerVersion:  "2.4.0",
		},
		{
			name:                   "build version preferred",
			response:               `{"info":{"build_version":"2.5.0","rippled_version":"2.4.0","network_id":2}}`,
			expectedBuildVersion:   "2.5.0",
			expectedRippledVersion: "2.4.0",
			expectedServerVersion:  "2.5.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var response server.InfoResponse
			require.NoError(t, json.Unmarshal([]byte(tt.response), &response))
			require.Equal(t, tt.expectedBuildVersion, response.Info.BuildVersion)
			require.Equal(t, tt.expectedRippledVersion, response.Info.RippledVersion)
			require.Equal(t, tt.expectedServerVersion, response.Info.ServerVersion())
		})
	}
}

func TestServerInfoLoadFactor(t *testing.T) {
	tests := []struct {
		name     string
		response string
		expected float64
	}{
		{name: "missing defaults to one", response: `{"info":{}}`, expected: 1},
		{name: "fractional", response: `{"info":{"load_factor":1.5}}`, expected: 1.5},
		{name: "explicit zero", response: `{"info":{"load_factor":0}}`, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var response server.InfoResponse
			require.NoError(t, json.Unmarshal([]byte(tt.response), &response))
			require.InDelta(t, tt.expected, response.Info.LoadFactor, 0)
		})
	}
}

func TestServerInfoOptionalLoadFactors(t *testing.T) {
	responseJSON := `{"info":{
		"load_factor_local":1.00390625,
		"load_factor_net":1.0078125,
		"load_factor_cluster":1.015625,
		"load_factor_fee_escalation":1.25,
		"load_factor_fee_queue":1.5,
		"load_factor_server":1.03125
	}}`

	var response server.InfoResponse
	require.NoError(t, json.Unmarshal([]byte(responseJSON), &response))
	require.InDelta(t, 1.00390625, response.Info.LoadFactorLocal, 0)
	require.InDelta(t, 1.0078125, response.Info.LoadFactorNet, 0)
	require.InDelta(t, 1.015625, response.Info.LoadFactorCluster, 0)
	require.InDelta(t, 1.25, response.Info.LoadFactorFeeEscalation, 0)
	require.InDelta(t, 1.5, response.Info.LoadFactorFeeQueue, 0)
	require.InDelta(t, 1.03125, response.Info.LoadFactorServer, 0)
}

func TestServerInfoBaseFeeXRPPresence(t *testing.T) {
	tests := []struct {
		name     string
		response string
		expected float64
		present  bool
	}{
		{name: "missing", response: `{"info":{"validated_ledger":{}}}`},
		{name: "null", response: `{"info":{"validated_ledger":{"base_fee_xrp":null}}}`},
		{name: "explicit zero", response: `{"info":{"validated_ledger":{"base_fee_xrp":0}}}`, present: true},
		{name: "positive", response: `{"info":{"validated_ledger":{"base_fee_xrp":0.00001}}}`, expected: 0.00001, present: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var response server.InfoResponse
			require.NoError(t, json.Unmarshal([]byte(tt.response), &response))
			actual := response.Info.ValidatedLedger.BaseFeeXRP
			if !tt.present {
				require.Nil(t, actual)
				return
			}
			require.NotNil(t, actual)
			require.InDelta(t, tt.expected, *actual, 0)
		})
	}
}

func serverInfoResponseFixture() (server.InfoResponse, string) {
	baseFeeXRP := 0.00001
	s := server.InfoResponse{
		Info: servertypes.Info{
			BuildVersion:    "1.9.4",
			CompleteLedgers: "32570-75801736",
			HostID:          "ARMY",
			IOLatencyMS:     1,
			JQTransOverflow: "2282",
			LastClose: servertypes.ServerClose{
				ConvergeTimeS: 3.002,
				Proposers:     35,
			},
			LoadFactor:            1,
			Peers:                 20,
			PubkeyNode:            "n9KKBZvwPZ95rQi4BP3an1MRctTyavYkZiLpQwasmFYTE6RYdeX3",
			ServerState:           "full",
			ServerStateDurationUS: "69205850392",
			StateAccounting: servertypes.StateAccountingFinal{
				Connected: servertypes.InfoAccounting{
					DurationUS:  "141058919",
					Transitions: "7",
				},
				Disconnected: servertypes.InfoAccounting{
					DurationUS:  "514136273",
					Transitions: "3",
				},
				Full: servertypes.InfoAccounting{
					DurationUS:  "4360230140761",
					Transitions: "32",
				},
				Syncing: servertypes.InfoAccounting{
					DurationUS:  "50606510",
					Transitions: "30",
				},
				Tracking: servertypes.InfoAccounting{
					DurationUS:  "40245486",
					Transitions: "34",
				},
			},
			Time:   "2022-Nov-16 21:50:22.711679 UTC",
			Uptime: 4360976,
			ValidatedLedger: servertypes.ClosedLedger{
				Age:            1,
				BaseFeeXRP:     &baseFeeXRP,
				Hash:           "3147A41F5F013209581FCDCBBB7A87A4F01EF6842963E13B2B14C8565E00A22B",
				ReserveBaseXRP: 10,
				ReserveIncXRP:  2,
				Seq:            75801736,
			},
			ValidationQuorum: 28,
		},
	}
	j := `{
	"info": {
		"build_version": "1.9.4",
		"complete_ledgers": "32570-75801736",
		"hostid": "ARMY",
		"io_latency_ms": 1,
		"jq_trans_overflow": "2282",
		"last_close": {
			"converge_time_s": 3.002,
			"proposers": 35
		},
		"load_factor": 1,
		"peers": 20,
		"pubkey_node": "n9KKBZvwPZ95rQi4BP3an1MRctTyavYkZiLpQwasmFYTE6RYdeX3",
		"server_state": "full",
		"server_state_duration_us": "69205850392",
		"state_accounting": {
			"disconnected": {
				"duration_us": "514136273",
				"transitions": "3"
			},
			"connected": {
				"duration_us": "141058919",
				"transitions": "7"
			},
			"full": {
				"duration_us": "4360230140761",
				"transitions": "32"
			},
			"syncing": {
				"duration_us": "50606510",
				"transitions": "30"
			},
			"tracking": {
				"duration_us": "40245486",
				"transitions": "34"
			}
		},
		"time": "2022-Nov-16 21:50:22.711679 UTC",
		"uptime": 4360976,
		"validated_ledger": {
			"age": 1,
			"base_fee_xrp": 0.00001,
			"hash": "3147A41F5F013209581FCDCBBB7A87A4F01EF6842963E13B2B14C8565E00A22B",
			"reserve_base_xrp": 10,
			"reserve_inc_xrp": 2,
			"seq": 75801736
		},
		"validation_quorum": 28
	}
}`
	return s, j
}

func TestServerInfoResponseSerialize(t *testing.T) {
	value, payload := serverInfoResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestServerInfoResponseJSONDecode(t *testing.T) {
	want, payload := serverInfoResponseFixture()
	var got server.InfoResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestServerInfoResponseClientDecode(t *testing.T) {
	want, payload := serverInfoResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got server.InfoResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}
