package oracle

import "errors"

var (
	// ErrInvalidGetAggregatePriceRequest is returned when a GetAggregatePriceRequest receiver is nil.
	ErrInvalidGetAggregatePriceRequest = errors.New("get_aggregate_price: request is nil")
	// ErrMissingBaseAsset is returned when base_asset is empty.
	ErrMissingBaseAsset = errors.New("get_aggregate_price: base_asset is required")
	// ErrMissingQuoteAsset is returned when quote_asset is empty.
	ErrMissingQuoteAsset = errors.New("get_aggregate_price: quote_asset is required")
	// ErrInvalidOracleCount is returned when oracles is empty or exceeds 200 entries.
	ErrInvalidOracleCount = errors.New("get_aggregate_price: oracles must contain between 1 and 200 entries")
	// ErrInvalidOracle is returned when an oracle entry has an empty account or invalid oracle_document_id.
	ErrInvalidOracle = errors.New("get_aggregate_price: invalid oracle entry")
	// ErrInvalidTrim is returned when trim exceeds 25.
	ErrInvalidTrim = errors.New("get_aggregate_price: trim must be between 1 and 25")
)
