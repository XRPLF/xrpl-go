package currency

import "errors"

var (
	// ErrInvalidNativeAmount indicates an invalid native XRP amount.
	ErrInvalidNativeAmount = errors.New("invalid native amount")
	// ErrNegativeNativeAmount indicates a negative native XRP amount.
	ErrNegativeNativeAmount = errors.New("native amount cannot be negative")
	// ErrInvalidDecimalMultiplier indicates a malformed, negative, or out-of-range
	// decimal multiplier.
	ErrInvalidDecimalMultiplier = errors.New("invalid decimal multiplier")
	// ErrFractionalDrops indicates an amount that is not a whole number of drops.
	ErrFractionalDrops = errors.New("amount contains fractional drops")
	// ErrDropsDivisionByZero indicates a drops ratio with a zero denominator.
	ErrDropsDivisionByZero = errors.New("drops ratio denominator cannot be zero")

	// ErrXrpToDropsInvalidValue indicates an invalid XRP amount.
	ErrXrpToDropsInvalidValue = errors.New("xrp to drops: invalid value")
	// ErrXrpToDropsNegativeValue indicates a negative XRP amount.
	ErrXrpToDropsNegativeValue = errors.New("xrp to drops: value cannot be negative")
	// ErrXrpToDropsTooManyDecimals indicates an XRP amount with more than six decimal places.
	ErrXrpToDropsTooManyDecimals = errors.New("xrp to drops: value has too many decimals")
	// ErrXrpToDropsExceedsMax indicates an XRP amount above the maximum native supply.
	ErrXrpToDropsExceedsMax = errors.New("xrp to drops: value exceeds maximum XRP supply")

	// ErrDropsToXrpInvalidValue indicates an invalid drops amount.
	ErrDropsToXrpInvalidValue = errors.New("drops to xrp: invalid value")
	// ErrDropsToXrpNegativeValue indicates a negative drops amount.
	ErrDropsToXrpNegativeValue = errors.New("drops to xrp: value cannot be negative")
	// ErrDropsToXrpFractionalDrops indicates a drops amount with a fractional value.
	ErrDropsToXrpFractionalDrops = errors.New("drops to xrp: value cannot contain fractional drops")
	// ErrDropsToXrpExceedsMax indicates a drops amount above the maximum native supply.
	ErrDropsToXrpExceedsMax = errors.New("drops to xrp: value exceeds maximum XRP supply")

	// ErrInvalidDecimalValue indicates a string that cannot be parsed as a decimal number.
	ErrInvalidDecimalValue = errors.New("value is not a valid decimal number")
	// ErrInvalidPercentValue indicates a percent string that does not end with a single '%'.
	ErrInvalidPercentValue = errors.New("percent value must end with a single '%'")
	// ErrTransferRateOutOfRange indicates a transfer rate decimal outside [0, 1.00].
	ErrTransferRateOutOfRange = errors.New("transfer rate decimal value must be between 0 and 1.00")
	// ErrTransferRateExceedsPrecision indicates a transfer rate with more than nine decimal places.
	ErrTransferRateExceedsPrecision = errors.New("transfer rate decimal exceeds maximum precision")
	// ErrNegativeTransferRate indicates a non-zero transfer rate below one billion.
	ErrNegativeTransferRate = errors.New("negative transfer rate")
	// ErrNegativeQuality indicates a negative quality value.
	ErrNegativeQuality = errors.New("quality cannot be negative")
	// ErrZeroQuality indicates a zero quality value, which XRPL cannot represent because 0 encodes parity (1.00).
	ErrZeroQuality = errors.New("quality cannot be zero")
	// ErrQualityExceedsPrecision indicates a quality with more than nine decimal places.
	ErrQualityExceedsPrecision = errors.New("quality decimal exceeds maximum precision")
	// ErrQualityOutOfRange indicates a quality value that exceeds the maximum uint32 billionths representation.
	ErrQualityOutOfRange = errors.New("quality exceeds maximum uint32 billionths value")
)
