// Package server contains server-related queries for XRPL.
package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
)

const amendmentIDHexLen = 64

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
// It contains a map of amendment IDs to their FeatureStatus plus optional Clio ledger metadata.
type FeatureAllResponse struct {
	Features    map[string]types.FeatureStatus `json:"features"`
	LedgerHash  common.LedgerHash              `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerIndex             `json:"ledger_index,omitempty"`
	Validated   *bool                          `json:"validated,omitempty"`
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
// It keeps the amendment map separate from top-level envelope metadata (majority and Clio
// ledger provenance) so decoding and encoding remain symmetric.
type FeatureResponse struct {
	Features    map[string]types.FeatureStatus `json:"-"`
	Majority    *uint32                        `json:"majority,omitempty"`
	LedgerHash  common.LedgerHash              `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerIndex             `json:"ledger_index,omitempty"`
	Validated   *bool                          `json:"validated,omitempty"`
}

// UnmarshalJSON decodes a single-feature response, separating known envelope metadata
// (majority, Clio ledger fields, and HTTP transport metadata) from 64-hex amendment entries.
// Unknown non-amendment keys are ignored for forward compatibility with new server fields.
func (r *FeatureResponse) UnmarshalJSON(data []byte) error {
	if r == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*FeatureResponse]()}
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	decoded := FeatureResponse{
		Features: make(map[string]types.FeatureStatus, len(raw)),
	}

	for k, v := range raw {
		switch k {
		case "majority":
			if err := json.Unmarshal(v, &decoded.Majority); err != nil {
				return fmt.Errorf("%w: %s: %w", ErrInvalidFeatureResponse, k, err)
			}
		case "ledger_hash":
			if err := json.Unmarshal(v, &decoded.LedgerHash); err != nil {
				return fmt.Errorf("%w: %s: %w", ErrInvalidFeatureResponse, k, err)
			}
		case "ledger_index":
			if err := json.Unmarshal(v, &decoded.LedgerIndex); err != nil {
				return fmt.Errorf("%w: %s: %w", ErrInvalidFeatureResponse, k, err)
			}
		case "validated":
			if err := json.Unmarshal(v, &decoded.Validated); err != nil {
				return fmt.Errorf("%w: %s: %w", ErrInvalidFeatureResponse, k, err)
			}
		case "status", "api_version", "warning", "warnings", "forwarded":
			continue
		default:
			if !isAmendmentID(k) {
				continue
			}
			trimmed := bytes.TrimSpace(v)
			if len(trimmed) == 0 || trimmed[0] != '{' {
				return fmt.Errorf("%w: amendment %q must be a JSON object", ErrInvalidFeatureResponse, k)
			}
			var status types.FeatureStatus
			if err := json.Unmarshal(trimmed, &status); err != nil {
				return fmt.Errorf("%w: amendment %q: %w", ErrInvalidFeatureResponse, k, err)
			}
			decoded.Features[k] = status
		}
	}

	*r = decoded
	return nil
}

// MarshalJSON encodes a single-feature response symmetrically with amendment entries and
// optional envelope fields at the top level.
func (r FeatureResponse) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, len(r.Features)+4)
	for k, v := range r.Features {
		if !isAmendmentID(k) {
			return nil, fmt.Errorf("%w: invalid amendment key %q", ErrInvalidFeatureResponse, k)
		}
		out[k] = v
	}
	if r.Majority != nil {
		out["majority"] = *r.Majority
	}
	if r.LedgerHash != "" {
		out["ledger_hash"] = r.LedgerHash
	}
	if r.LedgerIndex != 0 {
		out["ledger_index"] = r.LedgerIndex
	}
	if r.Validated != nil {
		out["validated"] = *r.Validated
	}
	return json.Marshal(out)
}

func isAmendmentID(id string) bool {
	return len(id) == amendmentIDHexLen && typecheck.IsHex(id)
}
