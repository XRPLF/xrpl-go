package currency

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/XRPLF/xrpl-go/xrpl/internal/decimal"
)

const (
	oneBillion            = 1_000_000_000
	twoBillion            = 2_000_000_000
	maxQualityRatExponent = 32
)

var (
	oneHundredRat = big.NewRat(100, 1)
	oneBillionRat = big.NewRat(oneBillion, 1)
	twoBillionRat = big.NewRat(twoBillion, 1)
	maxUint32Rat  = big.NewRat(math.MaxUint32, 1)
)

// DecimalToTransferRate converts a decimal string in [0, 1.00] to the XRPL
// TransferRate billionths format (0 for 0%, or 1_000_000_001..2_000_000_000).
func DecimalToTransferRate(value string) (uint32, error) {
	dec, ok := decimal.Parse(value, maxQualityRatExponent)
	if !ok {
		return 0, ErrInvalidDecimalValue
	}
	return ratToTransferRate(dec)
}

// PercentToTransferRate converts a percent string in [0%, 100%] (for example "1%")
// to the XRPL TransferRate billionths format.
func PercentToTransferRate(percent string) (uint32, error) {
	dec, err := parsePercentToDecimal(percent)
	if err != nil {
		return 0, err
	}
	return ratToTransferRate(dec)
}

// TransferRateToDecimal converts an XRPL TransferRate in billionths format to a
// plain fixed-point decimal string (for example 1010000000 -> "0.01", 1000000001 -> "0.000000001", 0 -> "0").
// Non-zero rates below one billion return ErrNegativeTransferRate; rates above two billion
// are decoded to support historical AccountRoot entries set before fix1201.
func TransferRateToDecimal(rate uint32) (string, error) {
	if rate == 0 {
		return "0", nil
	}
	if rate < oneBillion {
		return "", ErrNegativeTransferRate
	}

	return formatBillionths(uint64(rate - oneBillion)), nil
}

// DecimalToQuality converts a positive decimal string to the XRPL
// QualityIn/QualityOut billionths format (0 for 1.00 / parity).
func DecimalToQuality(value string) (uint32, error) {
	dec, ok := decimal.Parse(value, maxQualityRatExponent)
	if !ok {
		return 0, ErrInvalidDecimalValue
	}
	return ratToQuality(dec)
}

// PercentToQuality converts a positive percent string (for example "99%" or "101%")
// to the XRPL QualityIn/QualityOut billionths format (0 for 100% / parity).
func PercentToQuality(percent string) (uint32, error) {
	dec, err := parsePercentToDecimal(percent)
	if err != nil {
		return 0, err
	}
	return ratToQuality(dec)
}

// QualityToDecimal converts an XRPL QualityIn/QualityOut value in billionths format
// to a plain fixed-point decimal string (for example 1010000000 -> "1.01", 1 -> "0.000000001", 0 -> "1").
func QualityToDecimal(quality uint32) string {
	if quality == 0 {
		return "1"
	}

	return formatBillionths(uint64(quality))
}

func formatBillionths(n uint64) string {
	whole := n / oneBillion
	frac := n % oneBillion
	if frac == 0 {
		return strconv.FormatUint(whole, 10)
	}
	return strconv.FormatUint(whole, 10) + "." + strings.TrimRight(fmt.Sprintf("%09d", frac), "0")
}

func parsePercentToDecimal(percent string) (*big.Rat, error) {
	if !strings.HasSuffix(percent, "%") {
		return nil, ErrInvalidPercentValue
	}

	raw := strings.TrimSuffix(percent, "%")
	if strings.Contains(raw, "%") {
		return nil, ErrInvalidPercentValue
	}

	dec, ok := decimal.Parse(raw, maxQualityRatExponent)
	if !ok {
		return nil, ErrInvalidDecimalValue
	}

	return new(big.Rat).Quo(dec, oneHundredRat), nil
}

func ratToTransferRate(dec *big.Rat) (uint32, error) {
	rate := new(big.Rat).Mul(dec, oneBillionRat)
	rate.Add(rate, oneBillionRat)

	if rate.Cmp(oneBillionRat) < 0 || rate.Cmp(twoBillionRat) > 0 {
		return 0, ErrTransferRateOutOfRange
	}
	if !rate.IsInt() {
		return 0, ErrTransferRateExceedsPrecision
	}

	billionths := rate.Num().Uint64()
	if billionths == oneBillion {
		return 0, nil
	}
	//nolint:gosec // G115: billionths is bounded in (1e9, 2e9] above.
	return uint32(billionths), nil
}

func ratToQuality(dec *big.Rat) (uint32, error) {
	if dec.Sign() < 0 {
		return 0, ErrNegativeQuality
	}
	if dec.Sign() == 0 {
		return 0, ErrZeroQuality
	}

	scaled := new(big.Rat).Mul(dec, oneBillionRat)
	if scaled.Cmp(maxUint32Rat) > 0 {
		return 0, ErrQualityOutOfRange
	}
	if !scaled.IsInt() {
		return 0, ErrQualityExceedsPrecision
	}

	billionths := scaled.Num().Uint64()
	if billionths == oneBillion {
		return 0, nil
	}

	//nolint:gosec // G115: billionths is bounded in (0, math.MaxUint32] above.
	return uint32(billionths), nil
}
