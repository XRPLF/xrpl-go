// Package server contains server-related queries for XRPL.
package server

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
)

// ############################################################################
// Feature All Request
// ############################################################################

// FeatureAllRequest is the request type for the feature command.
// It returns information about amendments this server knows about,
// including whether they are enabled.
type FeatureAllRequest struct {
	common.BaseRequest
}

// Method returns the JSON-RPC method name for the FeatureAllRequest.
func (*FeatureAllRequest) Method() string {
	return "feature"
}

// APIVersion returns the API version required by the FeatureAllRequest.
func (*FeatureAllRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate verifies the FeatureAllRequest parameters.
// TODO: implement V2 validation logic.
func (*FeatureAllRequest) Validate() error {
	return nil
}

// ############################################################################
// Feature All Response
// ############################################################################

// FeatureAllResponse is the response type returned by the feature command.
// It contains a map of amendment names to their FeatureStatus.
type FeatureAllResponse struct {
	Features map[string]types.FeatureStatus `json:"features"`
}

// ############################################################################
// Feature One Request
// ############################################################################

// FeatureOneRequest is the request type for the feature command for a single amendment.
// It specifies which amendment to query.
type FeatureOneRequest struct {
	common.BaseRequest
	Feature string `json:"feature"`
}

// Method returns the JSON-RPC method name for the FeatureOneRequest.
func (*FeatureOneRequest) Method() string {
	return "feature"
}

// APIVersion returns the API version required by the FeatureOneRequest.
func (*FeatureOneRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate verifies the FeatureOneRequest parameters.
// TODO: implement V2 validation logic.
func (*FeatureOneRequest) Validate() error {
	return nil
}

// ############################################################################
// Feature One Response
// ############################################################################

// FeatureResponse is the response type returned by the feature command for a single amendment.
// It maps the amendment ID to its FeatureStatus. When xrpld returns a top-level numeric
// "majority" field alongside the amendment entry, UnmarshalJSON propagates it onto the entry's Majority field.
type FeatureResponse map[string]types.FeatureStatus

// UnmarshalJSON decodes a single-feature response, decoding object-valued amendment entries,
// propagating xrpld's top-level numeric "majority" field, and ignoring non-object envelope metadata.
func (r *FeatureResponse) UnmarshalJSON(data []byte) error {
	if r == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*FeatureResponse]()}
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*r = nil
		return nil
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	var majority uint32
	if v, ok := raw["majority"]; ok {
		if err := json.Unmarshal(v, &majority); err != nil {
			return err
		}
	}

	decoded := make(FeatureResponse, len(raw))
	for k, v := range raw {
		trimmed := bytes.TrimSpace(v)
		if len(trimmed) == 0 || trimmed[0] != '{' {
			continue
		}
		var status types.FeatureStatus
		if err := json.Unmarshal(trimmed, &status); err != nil {
			return err
		}
		if majority != 0 && status.Majority == 0 {
			status.Majority = majority
		}
		decoded[k] = status
	}

	*r = decoded
	return nil
}
