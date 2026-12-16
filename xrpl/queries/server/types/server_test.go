package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStateUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		json     string
		expected *uint32
		wantErr  bool
	}{
		{
			name:     "validator_list_expires as number zero",
			json:     `{"validator_list_expires": 0}`,
			expected: new(uint32(0)),
		},
		{
			name:     "validator_list_expires as nonzero number",
			json:     `{"validator_list_expires": 740944800}`,
			expected: new(uint32(740944800)),
		},
		{
			name:     "validator_list_expires absent",
			json:     `{}`,
			expected: nil,
		},
		{
			name:     "validator_list_expires null",
			json:     `{"validator_list_expires": null}`,
			expected: nil,
		},
		{
			name:    "validator_list_expires string rejected",
			json:    `{"validator_list_expires": "2025-Jan-01 00:00:00 UTC"}`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s State
			err := json.Unmarshal([]byte(tc.json), &s)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, s.ValidatorListExpires)
		})
	}
}

func TestStateWireParityFields(t *testing.T) {
	payload := `{
		"closed_ledger": {
			"base_fee": 10,
			"close_time": 770472000,
			"hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
			"reserve_base": 10000000,
			"reserve_inc": 2000000,
			"seq": 54321
		},
		"network_id": 0,
		"network_ledger": "waiting",
		"peer_disconnects": "12",
		"peer_disconnects_resources": "3",
		"server_domain": "example.com",
		"validator_list_expires": 0
	}`
	var s State
	require.NoError(t, json.Unmarshal([]byte(payload), &s))
	require.Equal(t, uint(770472000), s.ClosedLedger.CloseTime)
	require.NotNil(t, s.NetworkID)
	require.Equal(t, uint32(0), *s.NetworkID)
	require.Equal(t, "waiting", s.NetworkLedger)
	require.Equal(t, "12", s.PeerDisconnects)
	require.Equal(t, "3", s.PeerDisconnectsResources)
	require.Equal(t, "example.com", s.ServerDomain)
	require.NotNil(t, s.ValidatorListExpires)
	require.Equal(t, uint32(0), *s.ValidatorListExpires)

	encoded, err := json.Marshal(s)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"validator_list_expires":0`)
	require.Contains(t, string(encoded), `"close_time":770472000`)

	// ClosedLedgerState.CloseTime: 0 must not be omitted.
	zeroClose, err := json.Marshal(ClosedLedgerState{Seq: 1, CloseTime: 0})
	require.NoError(t, err)
	require.Contains(t, string(zeroClose), `"close_time":0`)
	require.Contains(t, string(encoded), `"server_domain":"example.com"`)
	require.Contains(t, string(encoded), `"network_ledger":"waiting"`)
}
