package ledger

import (
	"errors"
	"fmt"
)

var (
	// ledger object

	// ErrEntryTypeMismatch is returned when the LedgerEntryType of a ledger object is missing or differs from the requested ledger entry type.
	ErrEntryTypeMismatch = errors.New("ledger entry type mismatch")
	// ErrInvalidDecodeDestination is returned when the destination of FlatLedgerObject.DecodeInto is nil or is not a pointer.
	ErrInvalidDecodeDestination = errors.New("invalid decode destination")

	// oracle

	// ErrPriceDataAssetPriceAndScale is returned when a non-zero scale is set without an asset price.
	ErrPriceDataAssetPriceAndScale = errors.New("scale cannot be set without asset price")
	// ErrPriceDataAssetPrice is returned when an AssetPrice JSON value cannot be parsed.
	ErrPriceDataAssetPrice = errors.New("invalid asset price")
	// ErrPriceDataBaseAsset is returned when the base asset is required but not set.
	ErrPriceDataBaseAsset = errors.New("base asset is required")
	// ErrPriceDataQuoteAsset is returned when the quote asset is required but not set.
	ErrPriceDataQuoteAsset = errors.New("quote asset is required")
)

// ErrPriceDataScale is returned when the scale is greater than the maximum allowed.
type ErrPriceDataScale struct {
	Value uint8
	Limit uint8
}

// Error implements the error interface for ErrPriceDataScale
func (e ErrPriceDataScale) Error() string {
	return fmt.Sprintf("invalid price data scale: got %d, must be less than %d", e.Value, e.Limit)
}

// ErrUnrecognizedLedgerObjectType is returned when a ledger object type is unrecognized or missing.
type ErrUnrecognizedLedgerObjectType struct {
	Type any
}

// Error implements the error interface for ErrUnrecognizedLedgerObjectType
func (e ErrUnrecognizedLedgerObjectType) Error() string {
	if e.Type == "" {
		return "unrecognized Ledger Object type: the LedgerEntryType string is missing or empty"
	}
	return fmt.Sprintf("unrecognized Ledger Object type: %v", e.Type)
}
