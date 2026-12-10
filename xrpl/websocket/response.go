package websocket

import (
	"bytes"
	"encoding/json"
	"strconv"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
)

// ResponseWarning represents a warning returned in a WebSocket response.
type ResponseWarning struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ErrorWebsocketClientXrplResponse represents an error returned by the XRPL WebSocket client.
type ErrorWebsocketClientXrplResponse struct {
	Type         string
	ErrorCode    int
	ErrorMessage string
	Request      map[string]any
}

// Error returns the error type string for the WebSocket client XRPL response,
// falling back to ErrorMessage when Type is empty.
func (e *ErrorWebsocketClientXrplResponse) Error() string {
	if e.Type != "" {
		return e.Type
	}
	return e.ErrorMessage
}

// ClientResponse represents a generic XRPL WebSocket client response, including status, result, and warnings.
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
	RawValue     json.RawMessage   `json:"-"`
	Warning      string            `json:"warning,omitempty"`
	Warnings     []ResponseWarning `json:"warnings,omitempty"`
	Forwarded    bool              `json:"forwarded,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler for ClientResponse.
// It accepts "value" and "request" as either JSON objects or JSON strings
// (such as rippled's type:"error" responses where "value" is the stringified
// request payload, or Clio responses with a raw string "request").
// Non-object or malformed "value" payloads are preserved in RawValue without
// failing unmarshaling.
func (r *ClientResponse) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	type Alias ClientResponse
	aux := struct {
		Request json.RawMessage `json:"request,omitempty"`
		Value   json.RawMessage `json:"value,omitempty"`
		Alias
	}{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	res := ClientResponse(aux.Alias)
	if trimmed := bytes.TrimSpace(aux.Request); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		res.Request = decodeClientResponseValue(trimmed)
	}
	if trimmed := bytes.TrimSpace(aux.Value); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		res.RawValue = append(json.RawMessage(nil), trimmed...)
		res.Value = decodeClientResponseValue(trimmed)
	}
	*r = res
	return nil
}

// GetResult decodes the Result field into the provided variable v using mapstructure.
func (r *ClientResponse) GetResult(v any) error {
	return clientinternal.DecodeResultInto(r.Result, v)
}

// CheckError checks if the response contains an error and returns an ErrorWebsocketClientXrplResponse if found.
func (r *ClientResponse) CheckError() error {
	if r.Error != "" || r.ErrorMessage != "" || r.Type == "error" || r.Status == "error" {
		errType := r.Error
		if errType == "" && r.ErrorMessage == "" {
			errType = "error"
		}
		req := r.Value
		if req == nil {
			req = r.Request
		}
		return &ErrorWebsocketClientXrplResponse{
			Type:         errType,
			ErrorCode:    r.ErrorCode,
			ErrorMessage: r.ErrorMessage,
			Request:      req,
		}
	}
	return nil
}

// correlatedRequestID returns the request ID associated with an error frame:
// an explicit outer ID when present, or the embedded uint64 ID inside RawValue
// for type:"error" frames that carry no outer ID.
func (r *ClientResponse) correlatedRequestID() (uint64, bool) {
	if r.ID != 0 {
		return r.ID, true
	}
	if r.Type == "error" {
		return extractEmbeddedRequestID(r.RawValue)
	}
	return 0, false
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
		inner := bytes.TrimSpace([]byte(s))
		if len(inner) == 0 || inner[0] != '{' {
			return nil, false
		}
		return inner, true
	default:
		return nil, false
	}
}

func extractEmbeddedRequestID(rawValue json.RawMessage) (uint64, bool) {
	objBytes, ok := unwrapValueObject(rawValue)
	if !ok {
		return 0, false
	}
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
