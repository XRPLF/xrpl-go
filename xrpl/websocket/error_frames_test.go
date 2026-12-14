package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	"github.com/XRPLF/xrpl-go/xrpl/websocket/testutil"
	gorillaws "github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func TestClientResponse_UnmarshalAndCheckError(t *testing.T) {
	tests := []struct {
		name            string
		raw             string
		wantErrType     string
		wantErrCode     int
		wantErrMessage  string
		wantErrText     string
		wantRequestKey  string
		wantRequestVal  any
		wantEmbeddedID  uint64
		wantHasEmbedded bool
	}{
		{
			name:            "type error envelope without status/code/message correlates JSON string value",
			raw:             `{"type":"error","error":"jsonInvalid","value":"{\"id\":7,\"command\":\"submit\"}"}`,
			wantErrType:     "jsonInvalid",
			wantErrText:     "jsonInvalid",
			wantRequestKey:  "command",
			wantRequestVal:  "submit",
			wantEmbeddedID:  7,
			wantHasEmbedded: true,
		},
		{
			name:            "type error correlates embedded id even when another field overflows float64",
			raw:             `{"type":"error","error":"jsonInvalid","value":"{\"id\":7,\"amount\":1e400}"}`,
			wantErrType:     "jsonInvalid",
			wantErrText:     "jsonInvalid",
			wantEmbeddedID:  7,
			wantHasEmbedded: true,
		},
		{
			name:            "type error with JSON string value keeps Error() equal to Type",
			raw:             `{"type":"error","status":"error","error":"jsonInvalid","error_code":31,"error_message":"Invalid JSON.","value":"{\"id\":7,\"command\":\"submit\"}"}`,
			wantErrType:     "jsonInvalid",
			wantErrCode:     31,
			wantErrMessage:  "Invalid JSON.",
			wantErrText:     "jsonInvalid",
			wantRequestKey:  "command",
			wantRequestVal:  "submit",
			wantEmbeddedID:  7,
			wantHasEmbedded: true,
		},
		{
			name:            "type error with JSON object value",
			raw:             `{"type":"error","error":"jsonInvalid","value":{"id":8,"command":"ping"}}`,
			wantErrType:     "jsonInvalid",
			wantErrText:     "jsonInvalid",
			wantRequestKey:  "command",
			wantRequestVal:  "ping",
			wantEmbeddedID:  8,
			wantHasEmbedded: true,
		},
		{
			name:            "type error with large uint64 id above 2^53",
			raw:             `{"type":"error","error":"jsonInvalid","value":"{\"id\":9007199254740993}"}`,
			wantErrType:     "jsonInvalid",
			wantErrText:     "jsonInvalid",
			wantEmbeddedID:  9007199254740993,
			wantHasEmbedded: true,
		},
		{
			name:            "rippled-exact jsonInvalid frame with malformed string value does not fail unmarshal",
			raw:             `{"type":"error","error":"jsonInvalid","value":"not valid json"}`,
			wantErrType:     "jsonInvalid",
			wantErrText:     "jsonInvalid",
			wantHasEmbedded: false,
		},
		{
			name:           "response error with request object preserves request and keeps verbatim Error()",
			raw:            `{"id":3,"type":"response","status":"error","error":"entryNotFound","error_code":21,"error_message":"Entry not found.","request":{"command":"ledger_entry"}}`,
			wantErrType:    "entryNotFound",
			wantErrCode:    21,
			wantErrMessage: "Entry not found.",
			wantErrText:    "entryNotFound",
			wantRequestKey: "command",
			wantRequestVal: "ledger_entry",
		},
		{
			name:        "response error with non-object string request does not fail unmarshal",
			raw:         `{"id":5,"type":"response","status":"error","error":"slowDown","request":"unparsed request text"}`,
			wantErrType: "slowDown",
			wantErrText: "slowDown",
		},
		{
			name:           "typeless error frame preserves error and error_message",
			raw:            `{"error":"slowDown","error_message":"You are placing too much load on the server."}`,
			wantErrType:    "slowDown",
			wantErrMessage: "You are placing too much load on the server.",
			wantErrText:    "slowDown",
		},
		{
			name:            "type error without error field still produces error",
			raw:             `{"type":"error","value":"{\"id\":5}"}`,
			wantErrType:     "",
			wantErrText:     "error",
			wantEmbeddedID:  5,
			wantHasEmbedded: true,
		},
		{
			name:           "error_message without error or type falls back to ErrorMessage",
			raw:            `{"status":"error","error_message":"Unexpected server error."}`,
			wantErrType:    "",
			wantErrMessage: "Unexpected server error.",
			wantErrText:    "Unexpected server error.",
		},
		{
			name:           "type response with status error and error_message without error falls back to ErrorMessage",
			raw:            `{"id":7,"type":"response","status":"error","error_message":"Unexpected server error."}`,
			wantErrType:    "",
			wantErrMessage: "Unexpected server error.",
			wantErrText:    "Unexpected server error.",
		},
		{
			name:        "type response with status error and no error or message falls back to generic error",
			raw:         `{"id":7,"type":"response","status":"error"}`,
			wantErrType: "",
			wantErrText: "error",
		},
		{
			name:           "type error with error_message and no error code falls back to ErrorMessage",
			raw:            `{"type":"error","error_message":"Invalid JSON."}`,
			wantErrType:    "",
			wantErrMessage: "Invalid JSON.",
			wantErrText:    "Invalid JSON.",
		},
		{
			name:        "JSON-RPC 2.0 object error field does not fail unmarshal",
			raw:         `{"id":7,"error":{"code":-32601,"message":"Method not found"}}`,
			wantErrType: `{"code":-32601,"message":"Method not found"}`,
			wantErrText: `{"code":-32601,"message":"Method not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var res ClientResponse
			require.NoError(t, json.Unmarshal([]byte(tt.raw), &res))

			require.Equal(t, tt.wantHasEmbedded, res.embeddedRequestID != 0)
			require.Equal(t, tt.wantEmbeddedID, res.embeddedRequestID)

			err := res.CheckError()
			require.Error(t, err)
			var wsErr *ErrorWebsocketClientXrplResponse
			require.ErrorAs(t, err, &wsErr)
			require.Equal(t, tt.wantErrType, wsErr.Type)
			require.Equal(t, tt.wantErrCode, wsErr.ErrorCode)
			require.Equal(t, tt.wantErrMessage, wsErr.ErrorMessage)
			require.EqualError(t, err, tt.wantErrText)
			if tt.wantRequestKey != "" {
				require.NotNil(t, wsErr.Request)
				require.Equal(t, tt.wantRequestVal, wsErr.Request[tt.wantRequestKey])
			}
		})
	}

	t.Run("failed decode leaves existing ClientResponse unchanged", func(t *testing.T) {
		existing := ClientResponse{ID: 99, Error: "keep"}
		require.Error(t, json.Unmarshal([]byte(`{"id":"bad"}`), &existing))
		require.Equal(t, uint64(99), existing.ID)
		require.Equal(t, "keep", existing.Error)
	})

	t.Run("null JSON leaves existing ClientResponse unchanged", func(t *testing.T) {
		existing := ClientResponse{ID: 99, Error: "keep"}
		require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
		require.Equal(t, uint64(99), existing.ID)
		require.Equal(t, "keep", existing.Error)
	})
}

func TestClientResponse_UnmarshalJSONNilEmbeddedPointer(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{
			name: "valid JSON object",
			raw:  `{"id":7,"type":"response","status":"success"}`,
		},
		{
			name: "null JSON",
			raw:  `null`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapper := &struct {
				*ClientResponse
			}{}
			var err error
			require.NotPanics(t, func() {
				err = json.Unmarshal([]byte(tt.raw), wrapper)
			})
			var invalidErr *json.InvalidUnmarshalError
			require.ErrorAs(t, err, &invalidErr)
		})
	}
}

func TestClientResponse_UnmarshalJSONDefinedTypeEmbedding(t *testing.T) {
	type Fields ClientResponse
	type wrapper struct {
		Fields
		Extra string `json:"extra"`
	}

	raw := `{"id":7,"type":"response","status":"success","extra":"kept"}`

	var wrapped wrapper
	require.NoError(t, json.Unmarshal([]byte(raw), &wrapped))
	require.Equal(t, uint64(7), wrapped.ID)
	require.Equal(t, "response", wrapped.Type)
	require.Equal(t, "success", wrapped.Status)
	require.Equal(t, "kept", wrapped.Extra)

	var direct ClientResponse
	require.NoError(t, json.Unmarshal([]byte(raw), &direct))
	require.Equal(t, uint64(7), direct.ID)
	require.Equal(t, "response", direct.Type)
	require.Equal(t, "success", direct.Status)
}

func TestClient_RequestFailsImmediatelyOnTypeErrorFrame(t *testing.T) {
	tests := []struct {
		name           string
		buildReply     func(reqID uint64) map[string]any
		wantErrType    string
		wantErrCode    int
		wantErrMessage string
		wantErrText    string
	}{
		{
			name: "JSON string value with embedded numeric id",
			buildReply: func(reqID uint64) map[string]any {
				return map[string]any{
					"type":          "error",
					"status":        "error",
					"error":         "jsonInvalid",
					"error_code":    31,
					"error_message": "Invalid JSON.",
					"value":         fmt.Sprintf(`{"id":%d,"command":"account_channels"}`, reqID),
				}
			},
			wantErrType:    "jsonInvalid",
			wantErrCode:    31,
			wantErrMessage: "Invalid JSON.",
			wantErrText:    "jsonInvalid",
		},
		{
			name: "JSON object value with embedded numeric id",
			buildReply: func(reqID uint64) map[string]any {
				return map[string]any{
					"type":  "error",
					"error": "wsTextRequired",
					"value": map[string]any{
						"id":      reqID,
						"command": "account_channels",
					},
				}
			},
			wantErrType: "wsTextRequired",
			wantErrText: "wsTextRequired",
		},
		{
			name: "correlated response with status error and error_message only",
			buildReply: func(reqID uint64) map[string]any {
				return map[string]any{
					"id":            reqID,
					"type":          "response",
					"status":        "error",
					"error_message": "Backend unavailable.",
				}
			},
			wantErrType:    "",
			wantErrMessage: "Backend unavailable.",
			wantErrText:    "Backend unavailable.",
		},
		{
			name: "correlated JSON-RPC 2.0 object error fails request immediately",
			buildReply: func(reqID uint64) map[string]any {
				return map[string]any{
					"id": reqID,
					"error": map[string]any{
						"code":    -32601,
						"message": "Method not found",
					},
				}
			},
			wantErrType: `{"code":-32601,"message":"Method not found"}`,
			wantErrText: `{"code":-32601,"message":"Method not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upgrader := gorillaws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()

				_, msg, err := conn.ReadMessage()
				if err != nil {
					return
				}
				var req struct {
					ID uint64 `json:"id"`
				}
				if err := json.Unmarshal(msg, &req); err != nil {
					return
				}
				if err := conn.WriteJSON(tt.buildReply(req.ID)); err != nil {
					return
				}
				for {
					if _, _, err := conn.ReadMessage(); err != nil {
						return
					}
				}
			}))
			t.Cleanup(server.Close)

			client := newPendingRequestTestClient(t, server.URL, 0)
			require.NoError(t, client.Connect())
			t.Cleanup(func() { _ = client.Disconnect() })

			started := time.Now()
			res, err := client.Request(newAccountChannelsRequest())
			require.Nil(t, res)
			require.Less(t, time.Since(started), time.Second, "request should fail immediately instead of timing out")

			var wsErr *ErrorWebsocketClientXrplResponse
			require.ErrorAs(t, err, &wsErr)
			require.Equal(t, tt.wantErrType, wsErr.Type)
			require.Equal(t, tt.wantErrCode, wsErr.ErrorCode)
			require.Equal(t, tt.wantErrMessage, wsErr.ErrorMessage)
			require.EqualError(t, err, tt.wantErrText)
			require.Zero(t, pendingResponseCount(client))
		})
	}
}

func TestClient_HandleMessageReportsUnmatchedAndTypelessErrors(t *testing.T) {
	tests := []struct {
		name           string
		message        string
		wantErrType    string
		wantErrMessage string
		wantErrText    string
	}{
		{
			name:        "type error with no value",
			message:     `{"type":"error","error":"jsonInvalid"}`,
			wantErrType: "jsonInvalid",
		},
		{
			name:        "type error with value missing id",
			message:     `{"type":"error","error":"jsonInvalid","value":"{\"command\":\"submit\"}"}`,
			wantErrType: "jsonInvalid",
		},
		{
			name:        "type error with value JSON null",
			message:     `{"type":"error","error":"jsonInvalid","value":"null"}`,
			wantErrType: "jsonInvalid",
		},
		{
			name:        "type error with malformed JSON string value",
			message:     `{"type":"error","error":"jsonInvalid","value":"{bad json"}`,
			wantErrType: "jsonInvalid",
		},
		{
			name:        "type error with non-numeric id in value",
			message:     `{"type":"error","error":"jsonInvalid","value":"{\"id\":\"abc\"}"}`,
			wantErrType: "jsonInvalid",
		},
		{
			name:        "type error with unmatched pending id",
			message:     `{"type":"error","error":"jsonInvalid","value":"{\"id\":999}"}`,
			wantErrType: "jsonInvalid",
		},
		{
			name:        "type error with unmatched outer id and no embedded id",
			message:     `{"id":999,"type":"error","error":"jsonInvalid"}`,
			wantErrType: "jsonInvalid",
		},
		{
			name:        "typeless slowDown frame",
			message:     `{"error":"slowDown"}`,
			wantErrType: "slowDown",
		},
		{
			name:           "typeless slowDown frame with error_message",
			message:        `{"error":"slowDown","error_message":"You are placing too much load on the server."}`,
			wantErrType:    "slowDown",
			wantErrMessage: "You are placing too much load on the server.",
		},
		{
			name:        "typeless tooBusy frame",
			message:     `{"error":"tooBusy"}`,
			wantErrType: "tooBusy",
		},
		{
			name:           "uncorrelated status error with error_message only",
			message:        `{"status":"error","error_message":"overloaded"}`,
			wantErrType:    "",
			wantErrMessage: "overloaded",
			wantErrText:    "overloaded",
		},
		{
			name:           "uncorrelated response status error with error_message only",
			message:        `{"type":"response","status":"error","error_message":"overloaded"}`,
			wantErrType:    "",
			wantErrMessage: "overloaded",
			wantErrText:    "overloaded",
		},
		{
			name:        "uncorrelated JSON-RPC 2.0 object error",
			message:     `{"error":{"code":-32000,"message":"overloaded"}}`,
			wantErrType: `{"code":-32000,"message":"overloaded"}`,
			wantErrText: `{"code":-32000,"message":"overloaded"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(*NewClientConfig())
			ctx := client.resetLifecycle()
			defer client.cancelLifecycle()

			receivedErr := make(chan error, 1)
			client.OnError(func(err error) {
				select {
				case receivedErr <- err:
				case <-t.Context().Done():
				}
			})

			client.handleMessage(ctx, []byte(tt.message))

			wantText := tt.wantErrText
			if wantText == "" {
				wantText = tt.wantErrType
			}
			select {
			case err := <-receivedErr:
				var unknownErr ErrUnknownStreamType
				require.NotErrorAs(t, err, &unknownErr)

				var wsErr *ErrorWebsocketClientXrplResponse
				require.ErrorAs(t, err, &wsErr)
				require.Equal(t, tt.wantErrType, wsErr.Type)
				require.Equal(t, tt.wantErrMessage, wsErr.ErrorMessage)
				require.EqualError(t, err, wantText)
			case <-time.After(time.Second):
				t.Fatal("timed out waiting for OnError callback")
			}
		})
	}
}

func TestClient_InvalidEmbeddedIDsDoNotResolveActivePendingRequest(t *testing.T) {
	tests := []struct {
		name    string
		message string
	}{
		{
			name:    "decimal embedded id 7.0",
			message: `{"type":"error","error":"jsonInvalid","value":"{\"id\":7.0}"}`,
		},
		{
			name:    "negative embedded id",
			message: `{"type":"error","error":"jsonInvalid","value":"{\"id\":-1}"}`,
		},
		{
			name:    "zero embedded id",
			message: `{"type":"error","error":"jsonInvalid","value":"{\"id\":0}"}`,
		},
		{
			name:    "mismatched embedded id",
			message: `{"type":"error","error":"jsonInvalid","value":"{\"id\":999}"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(*NewClientConfig())
			ctx := client.resetLifecycle()
			defer client.cancelLifecycle()

			pending := client.registerPendingResponse(7)
			defer client.unregisterPendingResponse(7)

			receivedErr := make(chan error, 1)
			client.OnError(func(err error) {
				select {
				case receivedErr <- err:
				case <-t.Context().Done():
				}
			})

			client.handleMessage(ctx, []byte(tt.message))

			select {
			case err := <-receivedErr:
				var unknownErr ErrUnknownStreamType
				require.NotErrorAs(t, err, &unknownErr)
				var wsErr *ErrorWebsocketClientXrplResponse
				require.ErrorAs(t, err, &wsErr)
				require.Equal(t, "jsonInvalid", wsErr.Type)
			case <-time.After(time.Second):
				t.Fatal("timed out waiting for OnError callback")
			}

			select {
			case result := <-pending.result:
				t.Fatalf("active pending request was unexpectedly resolved by invalid embedded ID: %+v", result)
			default:
			}

			client.handleMessage(ctx, []byte(`{"id":7,"type":"response","status":"success","result":{"ok":true}}`))
			awaitCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			res, err := client.awaitResponse(awaitCtx, pending)
			require.NoError(t, err)
			require.NotNil(t, res)
			require.Equal(t, true, res.Result["ok"])
		})
	}
}

func TestClient_OuterIDTakesPrecedenceOverEmbeddedID(t *testing.T) {
	client := NewClient(*NewClientConfig())
	ctx := client.resetLifecycle()
	defer client.cancelLifecycle()

	receivedErr := make(chan error, 1)
	client.OnError(func(err error) {
		select {
		case receivedErr <- err:
		case <-t.Context().Done():
		}
	})

	pending1 := client.registerPendingResponse(1)
	pending2 := client.registerPendingResponse(2)

	// Unmatched outer id must NOT hijack pending request 1 via embedded value id.
	client.handleMessage(ctx, []byte(`{"id":999,"type":"error","error":"jsonInvalid","value":"{\"id\":1}"}`))
	select {
	case err := <-receivedErr:
		var wsErr *ErrorWebsocketClientXrplResponse
		require.ErrorAs(t, err, &wsErr)
		require.Equal(t, "jsonInvalid", wsErr.Type)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for OnError callback on unmatched outer id")
	}

	// Conflicting outer id 2 vs embedded id 1 must resolve pending request 2 only.
	client.handleMessage(ctx, []byte(`{"id":2,"type":"error","error":"wsTextRequired","value":"{\"id\":1}"}`))
	awaitCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	res2, err := client.awaitResponse(awaitCtx, pending2)
	require.NoError(t, err)
	require.NotNil(t, res2)
	require.Equal(t, "wsTextRequired", res2.Error)

	// Pending request 1 must still be intact and complete with its real response.
	select {
	case result := <-pending1.result:
		t.Fatalf("pending request 1 was unexpectedly resolved: %+v", result)
	default:
	}
	client.handleMessage(ctx, []byte(`{"id":1,"type":"response","status":"success","result":{"ok":true}}`))
	res1, err := client.awaitResponse(awaitCtx, pending1)
	require.NoError(t, err)
	require.NotNil(t, res1)
	require.Equal(t, true, res1.Result["ok"])
	// Late type:"response" error for a non-pending request ID is ignored (not reported to OnError).
	client.handleMessage(ctx, []byte(`{"id":777,"type":"response","status":"error","error":"entryNotFound"}`))
	select {
	case err := <-receivedErr:
		t.Fatalf("late response error for unknown id was unexpectedly reported to OnError: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestClient_PathFindEchoedIDDoesNotResolveActivePendingRequest(t *testing.T) {
	upgrader := gorillaws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var req struct {
			ID uint64 `json:"id"`
		}
		if err := json.Unmarshal(msg, &req); err != nil {
			return
		}

		// First send a path_find stream frame with the same numeric id as the pending request.
		if err := conn.WriteJSON(map[string]any{
			"type":                "path_find",
			"id":                  req.ID,
			"source_account":      "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
			"destination_account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"destination_amount":  "1000000",
			"full_reply":          true,
			"alternatives":        []any{},
		}); err != nil {
			return
		}

		// Then send the actual command response for that same id.
		if err := conn.WriteJSON(map[string]any{
			"id":     req.ID,
			"type":   "response",
			"status": "success",
			"result": map[string]any{"matched": true},
		}); err != nil {
			return
		}

		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)

	client := newPendingRequestTestClient(t, server.URL, 0)
	pathFindCh := make(chan *streamtypes.PathFindStream, 1)
	client.OnPathFind(func(pf *streamtypes.PathFindStream) {
		select {
		case pathFindCh <- pf:
		case <-t.Context().Done():
		}
	})

	require.NoError(t, client.Connect())
	t.Cleanup(func() { _ = client.Disconnect() })

	res, err := client.Request(newAccountChannelsRequest())
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, true, res.Result["matched"])

	select {
	case pf := <-pathFindCh:
		require.Equal(t, streamtypes.PathFindStreamType, pf.Type)
		require.Equal(t, strconv.FormatUint(res.ID, 10), string(pf.ID))
		require.True(t, pf.FullReply)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for OnPathFind callback")
	}
}

func TestClient_ConnectFailsImmediatelyOnHandshakeErrorFrames(t *testing.T) {
	tests := []struct {
		name           string
		buildReply     func(reqID uint64) map[string]any
		wantErrType    string
		wantErrMessage string
		wantErrText    string
	}{
		{
			name: "type error with string value containing handshake id",
			buildReply: func(reqID uint64) map[string]any {
				return map[string]any{
					"type":  "error",
					"error": "jsonInvalid",
					"value": fmt.Sprintf(`{"id":%d,"command":"server_info"}`, reqID),
				}
			},
			wantErrType: "jsonInvalid",
		},
		{
			name: "uncorrelated typeless slowDown error during handshake",
			buildReply: func(_ uint64) map[string]any {
				return map[string]any{
					"error":         "slowDown",
					"error_message": "You are placing too much load on the server.",
				}
			},
			wantErrType:    "slowDown",
			wantErrMessage: "You are placing too much load on the server.",
		},
		{
			name: "uncorrelated status error with error_message only during handshake",
			buildReply: func(_ uint64) map[string]any {
				return map[string]any{
					"status":        "error",
					"error_message": "overloaded",
				}
			},
			wantErrType:    "",
			wantErrMessage: "overloaded",
			wantErrText:    "overloaded",
		},
		{
			name: "type error with truncated value during handshake",
			buildReply: func(reqID uint64) map[string]any {
				return map[string]any{
					"type":  "error",
					"error": "jsonInvalid",
					"value": fmt.Sprintf(`{"id":%d,"command":"server_info","trunc`, reqID),
				}
			},
			wantErrType: "jsonInvalid",
		},
		{
			name: "type error with no value during handshake",
			buildReply: func(_ uint64) map[string]any {
				return map[string]any{
					"type":  "error",
					"error": "tooBusy",
				}
			},
			wantErrType: "tooBusy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upgrader := gorillaws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()

				_, msg, err := conn.ReadMessage()
				if err != nil {
					return
				}
				var req struct {
					ID uint64 `json:"id"`
				}
				if err := json.Unmarshal(msg, &req); err != nil {
					return
				}
				if err := conn.WriteJSON(tt.buildReply(req.ID)); err != nil {
					return
				}
				for {
					if _, _, err := conn.ReadMessage(); err != nil {
						return
					}
				}
			}))
			t.Cleanup(server.Close)

			url, err := testutil.ConvertHTTPToWS(server.URL)
			require.NoError(t, err)
			client := NewClient(NewClientConfig().WithHost(url).WithTimeout(5 * time.Second))
			t.Cleanup(func() { _ = client.Disconnect() })

			started := time.Now()
			err = client.Connect()
			require.Less(t, time.Since(started), time.Second, "handshake should fail immediately instead of timing out")

			wantText := tt.wantErrText
			if wantText == "" {
				wantText = tt.wantErrType
			}
			var wsErr *ErrorWebsocketClientXrplResponse
			require.ErrorAs(t, err, &wsErr)
			require.Equal(t, tt.wantErrType, wsErr.Type)
			require.Equal(t, tt.wantErrMessage, wsErr.ErrorMessage)
			require.EqualError(t, err, wantText)
		})
	}
}

func TestClient_DiscoverNetworkIdentityStopsWhenContextCanceledAmidStreamFrames(t *testing.T) {
	client := NewClient(NewClientConfig().WithTimeout(5 * time.Second))
	socket := newFakeWebsocketConnection()
	socket.readRelease = make(chan struct{})
	socket.readResults = make(chan fakeReadResult, 2)
	socket.readResults <- fakeReadResult{message: []byte(`{"type":"path_find","id":"pf-1","full_reply":false}`)}
	socket.readResults <- fakeReadResult{err: errors.New("read continued after context cancellation")}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Cancel ctx while the first read is blocked, then release it. The loop
	// must check ctx.Err() before starting a second read instead of consuming
	// the queued sentinel error.
	released := make(chan struct{})
	go func() {
		<-socket.readStarted
		cancel()
		close(socket.readRelease)
		close(released)
	}()

	_, buffered, err := client.discoverNetworkIdentity(ctx, socket)
	<-released
	require.ErrorIs(t, err, context.Canceled)
	require.Len(t, buffered, 1)
}

func TestClient_ConnectBuffersPathFindFramesDuringHandshake(t *testing.T) {
	upgrader := gorillaws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	handshakeIDCh := make(chan uint64, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var req struct {
			ID uint64 `json:"id"`
		}
		if err := json.Unmarshal(msg, &req); err != nil {
			return
		}
		handshakeIDCh <- req.ID

		// Send a path_find with a string ID and one with the exact numeric handshake ID before server_info.
		if err := conn.WriteJSON(map[string]any{
			"type":       "path_find",
			"id":         "pf-str",
			"full_reply": false,
		}); err != nil {
			return
		}
		if err := conn.WriteJSON(map[string]any{
			"type":       "path_find",
			"id":         req.ID,
			"full_reply": true,
		}); err != nil {
			return
		}
		if err := conn.WriteJSON(map[string]any{
			"id":     req.ID,
			"type":   "response",
			"status": "success",
			"result": map[string]any{
				"info": map[string]any{
					"build_version": "2.4.0",
					"network_id":    0,
				},
			},
		}); err != nil {
			return
		}
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)

	url, err := testutil.ConvertHTTPToWS(server.URL)
	require.NoError(t, err)
	client := NewClient(NewClientConfig().WithHost(url).WithTimeout(5 * time.Second))
	t.Cleanup(func() { _ = client.Disconnect() })

	pathFindCh := make(chan *streamtypes.PathFindStream, 2)
	client.OnPathFind(func(pf *streamtypes.PathFindStream) {
		select {
		case pathFindCh <- pf:
		case <-t.Context().Done():
		}
	})

	require.NoError(t, client.Connect())
	handshakeID := <-handshakeIDCh

	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	seenIDs := make([]json.RawMessage, 0, 2)
	for range 2 {
		select {
		case pf := <-pathFindCh:
			seenIDs = append(seenIDs, pf.ID)
		case <-timer.C:
			t.Fatal("timed out waiting for buffered path_find frame")
		}
	}
	require.Equal(t, []json.RawMessage{
		json.RawMessage(`"pf-str"`),
		json.RawMessage(strconv.FormatUint(handshakeID, 10)),
	}, seenIDs)
}

func TestClient_InvalidUTF8TextFramesDoNotCrashReader(t *testing.T) {
	upgrader := gorillaws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		// 1. Send a malformed non-JSON frame with invalid UTF-8 bytes; reader must report error and stay alive.
		badJSONFrame := []byte{0xff, 0xfe, '{'}
		if err := conn.WriteMessage(gorillaws.TextMessage, badJSONFrame); err != nil {
			return
		}

		// 2. Send a path_find stream frame with an invalid UTF-8 byte inside a JSON string.
		pathFindFrame := append([]byte(`{"type":"path_find","source_account":"r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59","destination_account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","destination_amount":"100`), 0xff)
		pathFindFrame = append(pathFindFrame, []byte(`","full_reply":true,"alternatives":[]}`)...)
		if err := conn.WriteMessage(gorillaws.TextMessage, pathFindFrame); err != nil {
			return
		}

		// 3. Respond to a request with a text frame containing an invalid UTF-8 byte inside result JSON.
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var req struct {
			ID uint64 `json:"id"`
		}
		if err := json.Unmarshal(msg, &req); err != nil {
			return
		}
		respFrame := append(fmt.Appendf(nil, `{"id":%d,"type":"response","status":"success","result":{"message":"`, req.ID), 0xff)
		respFrame = append(respFrame, []byte(`"}}`)...)
		if err := conn.WriteMessage(gorillaws.TextMessage, respFrame); err != nil {
			return
		}

		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)

	client := newPendingRequestTestClient(t, server.URL, 0)

	errCh := make(chan error, 1)
	client.OnError(func(err error) {
		select {
		case errCh <- err:
		case <-t.Context().Done():
		}
	})
	pathFindCh := make(chan *streamtypes.PathFindStream, 1)
	client.OnPathFind(func(pf *streamtypes.PathFindStream) {
		select {
		case pathFindCh <- pf:
		case <-t.Context().Done():
		}
	})

	require.NoError(t, client.Connect())
	t.Cleanup(func() { _ = client.Disconnect() })

	select {
	case err := <-errCh:
		require.Error(t, err)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for error from malformed invalid UTF-8 frame")
	}

	select {
	case pf := <-pathFindCh:
		require.Equal(t, streamtypes.PathFindStreamType, pf.Type)
		require.Equal(t, "100\ufffd", pf.DestinationAmount)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for path_find frame with invalid UTF-8 string bytes")
	}

	res, err := client.Request(newAccountChannelsRequest())
	require.NoError(t, err)
	require.Equal(t, "\ufffd", res.Result["message"])
	require.True(t, client.IsConnected())
}
