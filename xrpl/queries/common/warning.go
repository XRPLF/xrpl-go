//revive:disable:var-naming
package common

// ResponseWarning carries a server or client warning in a response or stream.
// Check both ID and Message because different sources can reuse a numeric ID.
type ResponseWarning struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}
