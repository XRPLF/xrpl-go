package types

import (
	"encoding/json"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	"github.com/stretchr/testify/require"
)

func TestMessage_IsRequest(t *testing.T) {
	tests := []struct {
		name    string
		message Message
		want    bool
	}{
		{
			name: "message with ID is request",
			message: Message{
				ID: 1,
			},
			want: true,
		},
		{
			name: "message without ID is not request",
			message: Message{
				Type: types.LedgerStreamType,
			},
			want: false,
		},
		{
			name: "path_find stream with echoed ID is not request",
			message: Message{
				Type: types.PathFindStreamType,
				ID:   5,
			},
			want: false,
		},
		{
			name: "type error message with ID is not request",
			message: Message{
				Type:  "error",
				ID:    5,
				Error: "jsonInvalid",
			},
			want: false,
		},
		{
			name: "typeless error message with ID is not request",
			message: Message{
				ID:    5,
				Error: "slowDown",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.message.IsRequest())
		})
	}
}

func TestMessage_IsError(t *testing.T) {
	tests := []struct {
		name    string
		message Message
		want    bool
	}{
		{
			name: "message with type error is error",
			message: Message{
				Type:  "error",
				Error: "jsonInvalid",
			},
			want: true,
		},
		{
			name: "typeless message with error field is error",
			message: Message{
				Error: "slowDown",
			},
			want: true,
		},
		{
			name: "stream message without error is not error",
			message: Message{
				Type: types.LedgerStreamType,
			},
			want: false,
		},
		{
			name:    "empty message is not error",
			message: Message{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.message.IsError())
		})
	}
}

func TestMessage_IsStream(t *testing.T) {
	tests := []struct {
		name    string
		message Message
		want    bool
	}{
		{
			name: "message with stream type is stream",
			message: Message{
				Type: types.LedgerStreamType,
			},
			want: true,
		},
		{
			name: "message without stream type is not stream",
			message: Message{
				ID: 1,
			},
			want: false,
		},
		{
			name: "message with type error is not stream",
			message: Message{
				Type:  "error",
				Error: "jsonInvalid",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.message.IsStream())
		})
	}
}

func TestMessage_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Message
		wantErr bool
	}{
		{
			name: "path_find with string ID succeeds",
			raw:  `{"type":"path_find","id":"req-1"}`,
			want: Message{Type: types.PathFindStreamType},
		},
		{
			name: "path_find with numeric ID preserves ID",
			raw:  `{"type":"path_find","id":42}`,
			want: Message{Type: types.PathFindStreamType, ID: 42},
		},
		{
			name: "typeless error frame populates Error",
			raw:  `{"error":"slowDown"}`,
			want: Message{Error: "slowDown"},
		},
		{
			name:    "non-path_find message with string ID returns error",
			raw:     `{"type":"response","id":"req-1"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Message
			err := json.Unmarshal([]byte(tt.raw), &got)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}

	t.Run("null JSON leaves existing Message unchanged", func(t *testing.T) {
		existing := Message{Type: types.LedgerStreamType, ID: 9, Error: "keep"}
		require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
		require.Equal(t, Message{Type: types.LedgerStreamType, ID: 9, Error: "keep"}, existing)
	})
}
