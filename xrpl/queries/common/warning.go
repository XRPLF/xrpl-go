// Package common provides shared types and utilities for XRPL queries and responses.
//
//revive:disable:var-naming
package common

// ResponseWarning represents a warning returned by an XRPL server in a response
// or subscription stream notification.
type ResponseWarning struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}
