package websocket

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
)

// ResponseWarning aliases common.ResponseWarning for warnings returned in a WebSocket response.
type ResponseWarning = common.ResponseWarning

// ErrorWebsocketClientXrplResponse describes a server error. Type is the
// error token. ErrorCode, ErrorMessage and Request provide additional details
// when the server includes them.
type ErrorWebsocketClientXrplResponse struct {
	Type         string
	ErrorCode    int
	ErrorMessage string
	Request      map[string]any
}

// Error returns the error type string for the WebSocket client XRPL response,
// falling back to ErrorMessage and then "error" when Type is empty.
func (e *ErrorWebsocketClientXrplResponse) Error() string {
	if e.Type != "" {
		return e.Type
	}
	if e.ErrorMessage != "" {
		return e.ErrorMessage
	}
	return "error"
}

// ClientResponse holds a WebSocket response and its optional warnings.
// Use [ClientResponse.CheckError] for server errors and [ClientResponse.GetResult]
// to decode the result. *ClientResponse implements json.Unmarshaler. Embedding it
// anonymously promotes that method and can skip other fields in the wrapper.
type ClientResponse struct {
	ID           uint64            `json:"id"`
	Status       string            `json:"status"`
	Type         string            `json:"type"`
	Error        string            `json:"error,omitempty"`
	ErrorCode    int               `json:"error_code,omitempty"`
	ErrorMessage string            `json:"error_message,omitempty"`
	Result       map[string]any    `json:"result,omitempty"`
	Request      map[string]any    `json:"request,omitempty"`
	Value        map[string]any    `json:"value,omitempty"`
	Warning      string            `json:"warning,omitempty"`
	Warnings     []ResponseWarning `json:"warnings,omitempty"`
	Forwarded    bool              `json:"forwarded,omitempty"`

	embeddedRequestID uint64
}

// UnmarshalJSON implements json.Unmarshaler for ClientResponse.
// It accepts "value" and "request" as either JSON objects or JSON strings
// (such as rippled's type:"error" responses where "value" is the stringified
// request payload, or Clio responses with a raw string "request").
// Non-string "error" values (such as JSON-RPC 2.0 error objects) are preserved
// as raw JSON text without failing unmarshaling.
func (r *ClientResponse) UnmarshalJSON(data []byte) error {
	if r == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*ClientResponse]()}
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	type Alias ClientResponse
	aux := struct {
		ID      json.RawMessage `json:"id"`
		Error   json.RawMessage `json:"error,omitempty"`
		Request json.RawMessage `json:"request,omitempty"`
		Value   json.RawMessage `json:"value,omitempty"`
		Alias
	}{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	res := ClientResponse(aux.Alias)
	if trimmed := bytes.TrimSpace(aux.ID); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		id, err := strconv.ParseUint(string(trimmed), 10, 64)
		if err != nil {
			return fmt.Errorf("decode websocket response id: %w", err)
		}
		res.ID = id
	}
	if trimmed := bytes.TrimSpace(aux.Error); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if trimmed[0] == '"' {
			if err := json.Unmarshal(trimmed, &res.Error); err != nil {
				return fmt.Errorf("decode websocket response error: %w", err)
			}
		} else {
			res.Error = string(trimmed)
		}
	}
	if trimmed := bytes.TrimSpace(aux.Request); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		res.Request = decodeClientResponseValue(trimmed)
	}
	if trimmed := bytes.TrimSpace(aux.Value); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if objBytes, ok := unwrapValueObject(trimmed); ok {
			var m map[string]any
			if err := json.Unmarshal(objBytes, &m); err == nil {
				res.Value = m
			}
			if id, ok := extractEmbeddedRequestIDFromObject(objBytes); ok {
				res.embeddedRequestID = id
			}
		}
	}
	*r = res
	return nil
}

// GetResult decodes the Result field into the provided variable v using mapstructure.
func (r *ClientResponse) GetResult(v any) error {
	return clientinternal.DecodeResultInto(r.Result, v)
}

func (r *ClientResponse) isError() bool {
	return r.Error != "" || r.ErrorMessage != "" || r.Type == "error" || r.Status == "error"
}

// CheckError checks if the response contains an error and returns an ErrorWebsocketClientXrplResponse if found.
func (r *ClientResponse) CheckError() error {
	if !r.isError() {
		return nil
	}
	req := r.Value
	if req == nil {
		req = r.Request
	}
	return &ErrorWebsocketClientXrplResponse{
		Type:         r.Error,
		ErrorCode:    r.ErrorCode,
		ErrorMessage: r.ErrorMessage,
		Request:      req,
	}
}

// correlatedRequestID returns the request ID associated with an error frame:
// an explicit outer ID when present, or the embedded uint64 ID inside "value"
// for type:"error" frames that carry no outer ID.
func (r *ClientResponse) correlatedRequestID() (uint64, bool) {
	if r.ID != 0 {
		return r.ID, true
	}
	if r.Type == "error" && r.embeddedRequestID != 0 {
		return r.embeddedRequestID, true
	}
	return 0, false
}

type frameKind uint8

const (
	frameUnknown frameKind = iota
	frameResponse
	frameError
	frameStream
)

type decodedFrame struct {
	kind       frameKind
	streamType streamtypes.Type
	response   *ClientResponse
}

func decodeFrame(data []byte) (decodedFrame, error) {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return decodedFrame{}, nil
	}
	var header struct {
		Type streamtypes.Type `json:"type"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return decodedFrame{}, fmt.Errorf("decode websocket frame: %w", err)
	}
	if header.Type != "" && header.Type != "response" && header.Type != "error" {
		return decodedFrame{
			kind:       frameStream,
			streamType: header.Type,
		}, nil
	}

	var res ClientResponse
	if err := res.UnmarshalJSON(data); err != nil {
		return decodedFrame{}, fmt.Errorf("decode websocket response: %w", err)
	}
	if res.Type == "error" || (res.isError() && (res.Type == "" || res.ID == 0)) {
		return decodedFrame{
			kind:     frameError,
			response: &res,
		}, nil
	}
	if res.ID != 0 {
		return decodedFrame{
			kind:     frameResponse,
			response: &res,
		}, nil
	}
	return decodedFrame{}, nil
}

func decodeClientResponseValue(raw json.RawMessage) map[string]any {
	objBytes, ok := unwrapValueObject(raw)
	if !ok {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal(objBytes, &m); err != nil {
		return nil
	}
	return m
}

func unwrapValueObject(raw json.RawMessage) ([]byte, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, false
	}
	switch trimmed[0] {
	case '{':
		return trimmed, true
	case '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, false
		}
		s = strings.TrimSpace(s)
		if len(s) == 0 || s[0] != '{' {
			return nil, false
		}
		return []byte(s), true
	default:
		return nil, false
	}
}

func extractEmbeddedRequestIDFromObject(objBytes []byte) (uint64, bool) {
	var envelope struct {
		ID json.RawMessage `json:"id"`
	}
	if err := json.Unmarshal(objBytes, &envelope); err != nil {
		return 0, false
	}
	trimmed := bytes.TrimSpace(envelope.ID)
	if len(trimmed) == 0 {
		return 0, false
	}
	id, err := strconv.ParseUint(string(trimmed), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return id, true
}
