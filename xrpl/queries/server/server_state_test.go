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

func TestServerStateReserveIncPresence(t *testing.T) {
	tests := []struct {
		name     string
		response string
		expected uint64
		present  bool
	}{
		{name: "missing", response: `{"state":{"validated_ledger":{}}}`},
		{name: "null", response: `{"state":{"validated_ledger":{"reserve_inc":null}}}`},
		{name: "explicit zero", response: `{"state":{"validated_ledger":{"reserve_inc":0}}}`, present: true},
		{name: "positive", response: `{"state":{"validated_ledger":{"reserve_inc":5000000}}}`, expected: 5000000, present: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var response server.StateResponse
			require.NoError(t, json.Unmarshal([]byte(tt.response), &response))
			reserveInc := response.State.ValidatedLedger.ReserveInc
			actual, present := uint64(0), reserveInc != nil
			if present {
				actual = *reserveInc
			}
			require.Equal(t, tt.present, present)
			require.Equal(t, tt.expected, actual)
		})
	}
}

func TestServerStateClosedLedgerFeePrecisionAndPresence(t *testing.T) {
	tests := []struct {
		name       string
		reserveInc string
		expected   uint64
		present    bool
	}{
		{name: "missing"},
		{name: "null", reserveInc: `,"reserve_inc":null`},
		{name: "explicit zero", reserveInc: `,"reserve_inc":0`, present: true},
		{name: "positive", reserveInc: `,"reserve_inc":5000001`, expected: 5000001, present: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			responseJSON := `{"state":{"closed_ledger":{"base_fee":16777217,"reserve_base":20000001` +
				tt.reserveInc + `}}}`
			var response server.StateResponse
			require.NoError(t, json.Unmarshal([]byte(responseJSON), &response))
			require.Equal(t, uint64(16777217), response.State.ClosedLedger.BaseFee)
			require.Equal(t, uint64(20000001), response.State.ClosedLedger.ReserveBase)

			reserveInc := response.State.ClosedLedger.ReserveInc
			actual, present := uint64(0), reserveInc != nil
			if present {
				actual = *reserveInc
			}
			require.Equal(t, tt.present, present)
			require.Equal(t, tt.expected, actual)
		})
	}
}

func serverStateResponseFixture() (server.StateResponse, string) {
	reserveInc := uint64(5000000)
	s := server.StateResponse{
		State: servertypes.State{
			BuildVersion:    "1.7.2",
			CompleteLedgers: "64572720-65887201",
			IOLatencyMS:     1,
			JQTransOverflow: "0",
			LastClose: servertypes.CloseState{
				ConvergeTime: 3005,
				Proposers:    41,
			},
			LoadBase:                256,
			LoadFactor:              256,
			LoadFactorFeeEscelation: 256,
			LoadFactorFeeQueue:      256,
			LoadFactorFeeReference:  256,
			LoadFactorServer:        256,
			Peers:                   216,
			PubkeyNode:              "n9MozjnGB3tpULewtTsVtuudg5JqYFyV3QFdAtVLzJaxHcBaxuXD",
			ServerState:             "full",
			ServerStateDurationUS:   "3588969453592",
			StateAccounting: servertypes.StateAccountingFinal{
				Connected: servertypes.InfoAccounting{
					DurationUS:  "301410595",
					Transitions: "2",
				},
				Disconnected: servertypes.InfoAccounting{
					DurationUS:  "1207534",
					Transitions: "2",
				},
				Full: servertypes.InfoAccounting{
					DurationUS:  "3589171798767",
					Transitions: "2",
				},
				Syncing: servertypes.InfoAccounting{
					DurationUS:  "6182323",
					Transitions: "2",
				},
				Tracking: servertypes.InfoAccounting{
					DurationUS:  "43",
					Transitions: "2",
				},
			},
			Time:   "2021-Aug-24 20:44:43.466048 UTC",
			Uptime: 3589480,
			ValidatedLedger: servertypes.LedgerState{
				BaseFee:     10,
				CloseTime:   683153081,
				Hash:        "B52AC3876412A152FE9C0442801E685D148D05448D0238587DBA256330A98FD3",
				ReserveBase: 20000000,
				ReserveInc:  &reserveInc,
				Seq:         65887201,
			},
			ValidationQuorum: 33,
		},
	}
	j := `{
	"state": {
		"build_version": "1.7.2",
		"complete_ledgers": "64572720-65887201",
		"io_latency_ms": 1,
		"jq_trans_overflow": "0",
		"last_close": {
			"converge_time": 3005,
			"proposers": 41
		},
		"load_base": 256,
		"load_factor": 256,
		"load_factor_fee_escalation": 256,
		"load_factor_fee_queue": 256,
		"load_factor_fee_reference": 256,
		"load_factor_server": 256,
		"peers": 216,
		"pubkey_node": "n9MozjnGB3tpULewtTsVtuudg5JqYFyV3QFdAtVLzJaxHcBaxuXD",
		"server_state": "full",
		"server_state_duration_us": "3588969453592",
		"state_accounting": {
			"disconnected": {
				"duration_us": "1207534",
				"transitions": "2"
			},
			"connected": {
				"duration_us": "301410595",
				"transitions": "2"
			},
			"full": {
				"duration_us": "3589171798767",
				"transitions": "2"
			},
			"syncing": {
				"duration_us": "6182323",
				"transitions": "2"
			},
			"tracking": {
				"duration_us": "43",
				"transitions": "2"
			}
		},
		"time": "2021-Aug-24 20:44:43.466048 UTC",
		"uptime": 3589480,
		"validated_ledger": {
			"base_fee": 10,
			"close_time": 683153081,
			"hash": "B52AC3876412A152FE9C0442801E685D148D05448D0238587DBA256330A98FD3",
			"reserve_base": 20000000,
			"reserve_inc": 5000000,
			"seq": 65887201
		},
		"validation_quorum": 33
	}
}`
	return s, j
}

func TestServerStateResponseSerialize(t *testing.T) {
	value, payload := serverStateResponseFixture()
	require.NoError(t, testutil.Serialize(t, value, payload))
}

func TestServerStateResponseJSONDecode(t *testing.T) {
	want, payload := serverStateResponseFixture()
	var got server.StateResponse
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&got))
	require.Equal(t, want, got)
}

func TestServerStateResponseClientDecode(t *testing.T) {
	want, payload := serverStateResponseFixture()
	var data map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&data))
	var got server.StateResponse
	require.NoError(t, clientinternal.DecodeResultInto(data, &got))
	require.Equal(t, want, got)
}
