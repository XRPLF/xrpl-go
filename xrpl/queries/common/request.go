//revive:disable:var-naming
package common

// BaseRequest stores an optional api_version for direct JSON marshaling.
// The RPC and WebSocket clients set the wire version from the concrete
// request's APIVersion method without changing the request.
type BaseRequest struct {
	Version int `json:"api_version,omitempty"`
}

// APIVersion returns the API version set on the BaseRequest.
func (r *BaseRequest) APIVersion() int {
	return r.Version
}

// SetAPIVersion sets Version. It does not override a concrete request's
// APIVersion method. Use a v1 request type to select API v1.
func (r *BaseRequest) SetAPIVersion(apiVersion int) {
	r.Version = apiVersion
}
