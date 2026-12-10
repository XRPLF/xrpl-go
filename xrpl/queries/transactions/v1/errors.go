package v1

import "errors"

var (
	// ErrNoTxBlob is returned when no TxBlob is defined in the SubmitRequest.
	ErrNoTxBlob = errors.New("no TxBlob defined")
	// ErrNoTxHash is returned when no TxHash is defined in the EntryRequest.
	ErrNoTxHash = errors.New("no tx_hash defined")
	// ErrInvalidTxRequest is returned unless exactly one of transaction or ctid is specified in TxRequest.
	ErrInvalidTxRequest = errors.New("tx: exactly one of transaction or ctid must be specified")
)
