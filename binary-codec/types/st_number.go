//revive:disable:var-naming
package types

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
)

// Number represents the XRPL Number type (also known as STNumber in JS).
// It is encoded as 12 bytes: 8-byte signed mantissa + 4-byte signed exponent, both big-endian.
type Number struct{}

// ParsedNumber holds a validated, wire-normalized XRPL STNumber value.
// mantissa and exponent are the exact 12-byte wire values serialized by Number.FromJSON.
type ParsedNumber struct {
	mantissa int64
	exponent int32
}

// Sign returns -1 if p < 0, 0 if p == 0, and +1 if p > 0.
func (p ParsedNumber) Sign() int {
	switch {
	case p.mantissa < 0:
		return -1
	case p.mantissa > 0:
		return 1
	default:
		return 0
	}
}

// Cmp compares p and other using their exact wire-normalized values.
// It returns -1 if p < other, 0 if p == other, and +1 if p > other.
func (p ParsedNumber) Cmp(other ParsedNumber) int {
	ps, os := p.Sign(), other.Sign()
	if ps != os {
		return cmp.Compare(ps, os)
	}
	if ps == 0 {
		return 0
	}
	pm, pe := p.canonicalMag()
	om, oe := other.canonicalMag()
	mag := cmp.Compare(pe, oe)
	if mag == 0 {
		mag = cmp.Compare(pm, om)
	}
	if ps < 0 {
		return -mag
	}
	return mag
}

func (p ParsedNumber) canonicalMag() (uint64, int64) {
	var m uint64
	if p.mantissa < 0 {
		// ParsedNumber guarantees |mantissa| <= math.MaxInt64, so -p.mantissa cannot overflow.
		m = uint64(-p.mantissa)
	} else {
		m = uint64(p.mantissa)
	}
	exp := int64(p.exponent)
	if m < minMantissaUint64 {
		m *= 10
		exp--
	}
	return m, exp
}

// ParseNumber parses and normalizes an XRPL STNumber string using STNumber
// grammar, exponent bounds, and lossless wire representation rules.
// Unlike xrpld's partsFromString JSON parser, trailing zeros are trimmed before
// range checks so lossless literals with extra zeros still normalize cleanly.
func ParseNumber(s string) (ParsedNumber, error) {
	mantissa, exponent, err := parseAndNormalize(s)
	if err != nil {
		return ParsedNumber{}, err
	}
	return ParsedNumber{mantissa: mantissa, exponent: exponent}, nil
}

const (
	minMantissaUint64 uint64 = 1_000_000_000_000_000_000 // 10^18
	maxDigits                = 19
	minExponent       int32  = -32768
	maxExponent       int32  = 32768
	defaultZeroExp    int32  = -2147483648 // 0x80000000
	rangeLog                 = 18
)

// Constants for mantissa and exponent normalization per XRPL Number spec.
var (
	minMantissa    = new(big.Int).SetUint64(minMantissaUint64)
	minExponentBig = big.NewInt(int64(minExponent))
	maxExponentBig = big.NewInt(int64(maxExponent))
	minInt32Big    = big.NewInt(math.MinInt32)
	maxInt32Big    = big.NewInt(math.MaxInt32)

	ErrInvalidNumber   = errors.New("invalid Number string")
	ErrNumberOverflow  = errors.New("mantissa and exponent are too large")
	ErrNumberUnderflow = errors.New("underflow: value too small to represent")
	ErrInvalidExponent = errors.New("exponent out of range")
)

// numberRegex matches xrpld STNumber.cpp partsFromString grammar:
// optional sign, integer without leading zeros (unless 0), optional fraction, optional exponent.
var numberRegex = regexp.MustCompile(`^([-+]?)(0|[1-9][0-9]*)(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$`)

// FromJSON converts a JSON value (string) into a serialized 12-byte slice.
func (n *Number) FromJSON(value any) ([]byte, error) {
	s, ok := value.(string)
	if !ok {
		return nil, ErrInvalidNumber
	}

	parsed, err := ParseNumber(s)
	if err != nil {
		return nil, err
	}

	buf := make([]byte, 12)
	writeInt64BE(buf, parsed.mantissa, 0)
	writeInt32BE(buf, parsed.exponent, 8)

	return buf, nil
}

// ToJSON takes a BinaryParser and converts the serialized byte data back to a JSON string.
func (n *Number) ToJSON(p interfaces.BinaryParser, _ DecodeContext) (any, error) {
	b, err := p.ReadBytes(12)
	if err != nil {
		return nil, err
	}

	mantissaRaw := readInt64BE(b, 0)
	exponent := readInt32BE(b, 8)

	mantissa := big.NewInt(mantissaRaw)

	// Special zero case
	if mantissa.Sign() == 0 && exponent == defaultZeroExp {
		return "0", nil
	}

	isNegative := mantissa.Sign() < 0
	mantissaAbs := new(big.Int).Abs(mantissa)
	ten := big.NewInt(10)

	// If mantissa < MIN_MANTISSA, it was shrunk for int64 serialization (mantissa > 2^63-1).
	// Restore it for proper string rendering to match rippled's internal representation.
	if mantissaAbs.Sign() != 0 && mantissaAbs.Cmp(minMantissa) < 0 {
		mantissaAbs.Mul(mantissaAbs, ten)
		exponent--
	}

	// Use scientific notation for exponents that are too small or too large

	//nolint:gosec // G115: integer overflow conversion int -> uint32 (gosec)
	if exponent != 0 && (exponent < -int32(rangeLog+10) || exponent > -int32(rangeLog-10)) {
		return formatScientificBig(mantissaAbs, exponent, isNegative), nil
	}

	// Decimal rendering
	return formatDecimalBig(mantissaAbs, exponent, isNegative), nil
}

// parseAndNormalize extracts mantissa and exponent from a string and normalizes
// them without precision loss or integer-narrowing overflow.
func parseAndNormalize(s string) (int64, int32, error) {
	match := numberRegex.FindStringSubmatch(s)
	if match == nil {
		return 0, 0, ErrInvalidNumber
	}

	sign := match[1]
	intPart := match[2]
	fracPart := match[3]
	expPart := match[4]

	expPartBig := new(big.Int)
	if expPart != "" {
		if _, ok := expPartBig.SetString(expPart, 10); !ok {
			return 0, 0, ErrInvalidNumber
		}
	}

	rawDigits := intPart + fracPart
	sigDigits := strings.TrimLeft(rawDigits, "0")
	if sigDigits == "" {
		// Reject exponents outside int32 range even for zero, matching STNumber.cpp lexical_cast<int>.
		if expPartBig.Cmp(minInt32Big) < 0 || expPartBig.Cmp(maxInt32Big) > 0 {
			return 0, 0, ErrInvalidExponent
		}
		return 0, defaultZeroExp, nil
	}

	// Reject raw exponents outside int32 range before narrowing.
	if expPartBig.Cmp(minInt32Big) < 0 {
		return 0, 0, ErrNumberUnderflow
	}
	if expPartBig.Cmp(maxInt32Big) > 0 {
		return 0, 0, ErrInvalidExponent
	}

	trimmed := strings.TrimRight(sigDigits, "0")
	trailingZeros := len(sigDigits) - len(trimmed)
	sigDigits = trimmed
	sigLen := len(sigDigits)

	// Exact canonical exponent for a 19-digit mantissa in [10^18, 10^19-1]:
	// value = sigDigits * 10^(expPart - len(fracPart) + trailingZeros)
	//       = (sigDigits * 10^(19 - sigLen)) * 10^(expPart - len(fracPart) + trailingZeros + sigLen - 19)
	canonExp := new(big.Int).Set(expPartBig)
	canonExp.Sub(canonExp, big.NewInt(int64(len(fracPart))))
	canonExp.Add(canonExp, big.NewInt(int64(trailingZeros+sigLen-maxDigits)))

	if sigLen > maxDigits {
		if canonExp.Cmp(maxExponentBig) > 0 {
			return 0, 0, ErrNumberOverflow
		}
		if canonExp.Cmp(minExponentBig) < 0 {
			return 0, 0, ErrNumberUnderflow
		}
		return 0, 0, fmt.Errorf("%w: value cannot be represented without rounding", ErrInvalidNumber)
	}

	if canonExp.Cmp(minExponentBig) < 0 {
		return 0, 0, ErrNumberUnderflow
	}
	if canonExp.Cmp(maxExponentBig) > 0 {
		return 0, 0, ErrInvalidExponent
	}

	m, err := strconv.ParseUint(sigDigits, 10, 64)
	if err != nil {
		return 0, 0, ErrInvalidNumber
	}
	for i := sigLen; i < maxDigits; i++ {
		m *= 10
	}

	if m > math.MaxInt64 {
		// Storing mantissa in signed int64 requires dividing by 10.
		// Without trailing zeros, sigLen == 19 means m % 10 != 0 and would lose precision.
		if sigLen == maxDigits {
			return 0, 0, fmt.Errorf("%w: value cannot be represented without rounding", ErrInvalidNumber)
		}
		m /= 10
		canonExp.Add(canonExp, big.NewInt(1))
		if canonExp.Cmp(maxExponentBig) > 0 {
			return 0, 0, ErrInvalidExponent
		}
	}

	// m is guaranteed <= math.MaxInt64, and canonExp is guaranteed in [minExponent, maxExponent].
	//nolint:gosec // G115: m is bounds-checked to <= math.MaxInt64 above
	signedMantissa := int64(m)
	if sign == "-" {
		signedMantissa = -signedMantissa
	}
	//nolint:gosec // G115: canonExp is bounds-checked to [minExponent, maxExponent] above
	return signedMantissa, int32(canonExp.Int64()), nil
}

// formatScientificBig formats mantissa and exponent as scientific notation string.
// Strips trailing zeros from mantissa to match rippled behavior.
func formatScientificBig(mantissaAbs *big.Int, exponent int32, isNegative bool) string {
	m := new(big.Int).Set(mantissaAbs)
	ten := big.NewInt(10)
	zero := big.NewInt(0)
	exp := exponent

	// Strip trailing zeros from mantissa
	for m.Cmp(zero) != 0 && new(big.Int).Mod(m, ten).Sign() == 0 && exp < maxExponent {
		m.Div(m, ten)
		exp++
	}

	sign := ""
	if isNegative {
		sign = "-"
	}
	return sign + m.String() + "e" + itoa(int(exp))
}

// formatDecimalBig formats mantissa and exponent as a decimal string.
func formatDecimalBig(mantissaAbs *big.Int, exponent int32, isNegative bool) string {
	mantissaStr := mantissaAbs.String()

	padPrefix := rangeLog + 12 // 30
	padSuffix := rangeLog + 8  // 26
	rawValue := strings.Repeat("0", padPrefix) + mantissaStr + strings.Repeat("0", padSuffix)

	offset := int(exponent) + padPrefix + rangeLog + 1 // exponent + 49
	offset = max(offset, 0)
	offset = min(offset, len(rawValue))

	integerPart := strings.TrimLeft(rawValue[:offset], "0")
	if integerPart == "" {
		integerPart = "0"
	}

	fractionPart := strings.TrimRight(rawValue[offset:], "0")

	result := integerPart
	if fractionPart != "" {
		result += "." + fractionPart
	}

	if isNegative {
		result = "-" + result
	}

	return result
}

// Helper functions for big-endian signed integer I/O

func writeInt64BE(buf []byte, v int64, offset int) {
	//nolint:gosec // G115: integer overflow conversion int64 -> uint64 (gosec)
	binary.BigEndian.PutUint64(buf[offset:], uint64(v))
}

func writeInt32BE(buf []byte, v int32, offset int) {
	//nolint:gosec // G115: integer overflow conversion int32 -> uint32 (gosec)
	binary.BigEndian.PutUint32(buf[offset:], uint32(v))
}

func readInt64BE(buf []byte, offset int) int64 {
	//nolint:gosec // G115: integer overflow conversion uint64 -> int64 (gosec)
	return int64(binary.BigEndian.Uint64(buf[offset:]))
}

func readInt32BE(buf []byte, offset int) int32 {
	//nolint:gosec // G115: integer overflow conversion uint32 -> int32 (gosec)
	return int32(binary.BigEndian.Uint32(buf[offset:]))
}

func itoa(n int) string {
	if n < 0 {
		return "-" + uitoa(uint(-n))
	}
	return uitoa(uint(n))
}

func uitoa(n uint) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
