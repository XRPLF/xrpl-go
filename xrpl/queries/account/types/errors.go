// Package types contains data structures for account query types.
// revive:disable:var-naming
package types

import "errors"

var (
	// ErrNoAccountID is returned when no account ID is specified.
	ErrNoAccountID = errors.New("no account ID specified")
	// ErrInvalidTransactionsRequest is returned when a TransactionsRequest receiver is nil.
	ErrInvalidTransactionsRequest = errors.New("account_tx: request is nil")
	// ErrInvalidDelegateFilter is returned when delegate_filter is not "actor" or "authorizer".
	ErrInvalidDelegateFilter = errors.New(`account_tx: delegate_filter must be "actor" or "authorizer"`)
	// ErrInvalidDelegateCounterParty is returned when delegate.counter_party is not a valid classic address.
	ErrInvalidDelegateCounterParty = errors.New("account_tx: delegate counter_party must be a valid classic address")
)
