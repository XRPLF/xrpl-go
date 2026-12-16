package faucet

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingFaucetHost is returned when a faucet request has no target host.
	ErrMissingFaucetHost = errors.New("faucet host must not be empty")
	// ErrInvalidFaucetHost is returned when a faucet host is not a valid bare host or host:port authority.
	ErrInvalidFaucetHost = errors.New("invalid faucet host")
	// ErrInvalidFaucetPath is returned when a faucet path contains query, fragment, backslash, whitespace, or control characters.
	ErrInvalidFaucetPath = errors.New("invalid faucet path")
	// ErrInvalidFaucetProtocol is returned when a faucet protocol is neither "http" nor "https".
	ErrInvalidFaucetProtocol = errors.New("faucet protocol must be http or https")
)

// ErrMarshalPayload is returned when the faucet payload cannot be marshaled to JSON.
type ErrMarshalPayload struct {
	Err error
}

// Error implements the error interface for ErrMarshalPayload.
func (e ErrMarshalPayload) Error() string {
	return fmt.Sprintf("failed to marshal faucet payload: %v", e.Err)
}

// Unwrap returns the underlying marshaling error.
func (e ErrMarshalPayload) Unwrap() error {
	return e.Err
}

// ErrCreateRequest is returned when the faucet request cannot be created.
type ErrCreateRequest struct {
	Err error
}

// Error implements the error interface for ErrCreateRequest.
func (e ErrCreateRequest) Error() string {
	return fmt.Sprintf("failed to create faucet request: %v", e.Err)
}

// Unwrap returns the underlying request-creation error.
func (e ErrCreateRequest) Unwrap() error {
	return e.Err
}

// ErrSendRequest is returned when the faucet request cannot be sent.
type ErrSendRequest struct {
	Err error
}

// Error implements the error interface for ErrSendRequest.
func (e ErrSendRequest) Error() string {
	return fmt.Sprintf("failed to send POST request to faucet: %v", e.Err)
}

// Unwrap returns the underlying transport error.
func (e ErrSendRequest) Unwrap() error {
	return e.Err
}

// ErrUnexpectedStatusCode is returned when the faucet responds with an unexpected
// HTTP status code (non-200 for legacy FundWallet, or non-2xx for Fund and FundWalletWithOptions).
type ErrUnexpectedStatusCode struct {
	Code int
}

// Error implements the error interface for ErrUnexpectedStatusCode
func (e ErrUnexpectedStatusCode) Error() string {
	return fmt.Sprintf("unexpected faucet response status code: %d", e.Code)
}

// ErrUnexpectedContentType is returned when a faucet response includes a non-JSON Content-Type header.
type ErrUnexpectedContentType struct {
	ContentType string
}

// Error implements the error interface for ErrUnexpectedContentType.
func (e ErrUnexpectedContentType) Error() string {
	return fmt.Sprintf("unexpected faucet response content type: %q", e.ContentType)
}
