//revive:disable:var-naming
package types

import "errors"

var (
	// ErrInvalidSubscribeRequest is returned when a subscribe Request receiver is nil.
	ErrInvalidSubscribeRequest = errors.New("subscribe: request is nil")
	// ErrInvalidUnsubscribeRequest is returned when an UnsubscribeRequest receiver is nil.
	ErrInvalidUnsubscribeRequest = errors.New("unsubscribe: request is nil")
)
