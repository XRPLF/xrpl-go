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
		expected string
	}{
		{
			name:     "validator_list_expires as string",
			json:     `{"validator_list_expires": "2025-Jan-01 00:00:00 UTC"}`,
			expected: "2025-Jan-01 00:00:00 UTC",
		},
		{
			name:     "validator_list_expires as number zero",
			json:     `{"validator_list_expires": 0}`,
			expected: "0",
		},
		{
			name:     "validator_list_expires as nonzero number",
			json:     `{"validator_list_expires": 740944800}`,
			expected: "740944800",
		},
		{
			name:     "validator_list_expires absent",
			json:     `{}`,
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s State
			err := json.Unmarshal([]byte(tc.json), &s)
			require.NoError(t, err)
			require.Equal(t, tc.expected, s.ValidatorListExpires)
		})
	}
}

func TestStateWireParityFields(t *testing.T) {
	payload := `{
		"network_id": 0,
		"peer_disconnects": "12",
		"peer_disconnects_resources": "3",
		"validator_list_expires": 0
	}`
	var s State
	require.NoError(t, json.Unmarshal([]byte(payload), &s))
	require.NotNil(t, s.NetworkID)
	require.Equal(t, uint32(0), *s.NetworkID)
	require.Equal(t, "12", s.PeerDisconnects)
	require.Equal(t, "3", s.PeerDisconnectsResources)
	require.Equal(t, "0", s.ValidatorListExpires)
}
