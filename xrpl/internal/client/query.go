package client

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"

	"github.com/XRPLF/xrpl-go/pkg/decodehook"
	"github.com/go-viper/mapstructure/v2"
)

// IsNilRequest reports whether req is nil or holds a typed-nil pointer.
func IsNilRequest(req any) bool {
	return isNilPointer(req)
}

// ValidateRequest validates req and rejects untyped or typed-nil requests before
// transport access. For a typed-nil request whose Validate returns a
// request-specific sentinel (such as SimulateRequest or TxRequest), that
// sentinel is preserved; otherwise ErrInvalidRequestPayload is returned.
func ValidateRequest(req interface{ Validate() error }) error {
	if req == nil {
		return ErrInvalidRequestPayload
	}
	if IsNilRequest(req) {
		return validateTypedNilRequest(req)
	}
	return req.Validate()
}

func validateTypedNilRequest(req interface{ Validate() error }) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = ErrInvalidRequestPayload
		}
	}()
	if err = req.Validate(); err != nil {
		return err
	}
	return ErrInvalidRequestPayload
}

func isNilPointer(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

// Request is the request contract shared client helpers need. Its method set
// is the union of the RPC and WebSocket client request interfaces, so a value of
// this type is assignable to either client's request parameter.
type Request interface {
	Method() string
	Validate() error
	APIVersion() int
	SetAPIVersion(apiVersion int)
}

// RequestResultFunc issues a request over a client's transport and decodes the
// response result into result.
type RequestResultFunc func(ctx context.Context, req Request, result any) error

// ResponseDecoder decodes a transport response payload into a typed result.
// Both the RPC and WebSocket client responses satisfy it.
type ResponseDecoder interface {
	GetResult(v any) error
}

// DecodeResult handles a query's request error and decodes its response.
// It returns the original error and no result if either step fails, including
// when decoding partially populated the result. A successful request must
// provide a response decoder.
func DecodeResult[T any](response ResponseDecoder, requestErr error) (*T, error) {
	if requestErr != nil {
		return nil, requestErr
	}
	var result T
	if err := response.GetResult(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

// MarshalRequestObject marshals req to JSON and verifies that it is non-nil and
// encodes as a JSON object.
func MarshalRequestObject(req any) ([]byte, error) {
	if IsNilRequest(req) {
		return nil, ErrInvalidRequestPayload
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, ErrInvalidRequestPayload
	}
	return trimmed, nil
}

// DecodeResultInto decodes an unpacked query result using JSON field names and
// the JSON and text unmarshaling hooks shared by both client transports.
// It decodes into a fresh zero value of the target's element type and replaces
// the target atomically on success so reusing a destination never retains stale fields.
//
// Global Squash is intentionally left false: mapstructure's global Squash flattens
// even explicitly tagged anonymous fields (such as `AccountRoot json:"account_data"`),
// silently dropping nested JSON objects that encoding/json preserves. Types that
// want flattened embedded structs should use per-field `json:",squash"` instead.
func DecodeResultInto(data any, result any) error {
	target := result
	var dstElem reflect.Value
	var fresh reflect.Value
	if result != nil {
		rv := reflect.ValueOf(result)
		if rv.Kind() == reflect.Pointer && !rv.IsNil() {
			dstElem = rv.Elem()
			fresh = reflect.New(dstElem.Type())
			target = fresh.Interface()
		}
	}
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		TagName: "json",
		Result:  target,
		DecodeHook: mapstructure.ComposeDecodeHookFunc(
			decodehook.JSON(),
			mapstructure.TextUnmarshallerHookFunc(),
		),
	})
	if err != nil {
		return err
	}
	if err := decoder.Decode(data); err != nil {
		return err
	}
	if fresh.IsValid() {
		dstElem.Set(fresh.Elem())
	}
	return nil
}
