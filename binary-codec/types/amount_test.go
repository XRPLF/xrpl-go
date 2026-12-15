package types

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/binary-codec/types/testutil"
	bigdecimal "github.com/XRPLF/xrpl-go/pkg/big-decimal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestParseXRPValue(t *testing.T) {
	tests := []struct {
		name, input, expected string
		allowNegative         bool
		expErr                error
	}{
		{name: "decimal", input: "1.0", expErr: errInvalidXRPValue},
		{name: "fractional drops", input: "0.000000007", expErr: errInvalidXRPValue},
		{name: "positive", input: "125000708", expected: "125000708"},
		{name: "zero", input: "0", expected: "0"},
		{name: "leading zeros", input: "00010", expected: "10"},
		{name: "maximum", input: "100000000000000000", expected: "100000000000000000"},
		{name: "ordinary negative", input: "-125000708", expErr: &InvalidAmountError{Amount: "-125000708"}},
		{name: "above maximum", input: "100000000000000001", expErr: &InvalidAmountError{Amount: "100000000000000001"}},
		{
			name: "ordinary negative zero", input: "-0",
			expErr: &strconv.NumError{Func: "ParseUint", Num: "-0", Err: strconv.ErrSyntax},
		},
		{
			name: "ordinary leading plus", input: "+10",
			expErr: &strconv.NumError{Func: "ParseUint", Num: "+10", Err: strconv.ErrSyntax},
		},
		{
			name: "signed leading plus", input: "+10", allowNegative: true,
			expErr: &strconv.NumError{Func: "ParseUint", Num: "+10", Err: strconv.ErrSyntax},
		},
		{name: "signed negative", input: "-125000708", expected: "-125000708", allowNegative: true},
		{name: "signed negative zero", input: "-0", expected: "0", allowNegative: true},
		{name: "signed negative leading zeros", input: "-00010", expected: "-10", allowNegative: true},
		{name: "signed negative all zeros", input: "-000", expected: "0", allowNegative: true},
		{name: "signed minimum", input: "-100000000000000000", expected: "-100000000000000000", allowNegative: true},
		{
			name: "below minimum", input: "-100000000000000001", allowNegative: true,
			expErr: &InvalidAmountError{Amount: "-100000000000000001"},
		},
		{name: "double minus", input: "--10", allowNegative: true, expErr: errInvalidXRPValue},
		{name: "double minus zero", input: "--0", allowNegative: true, expErr: errInvalidXRPValue},
		{name: "mixed signs", input: "-+10", allowNegative: true, expErr: errInvalidXRPValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := parseXRPValue(tt.input, tt.allowNegative)
			if tt.expErr != nil {
				require.Equal(t, tt.expErr, err)
				require.Nil(t, parsed)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expected, parsed.String())
		})
	}
}

func TestVerifyIOUValue(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expIsZero bool
		expErr    error
	}{
		{
			name:  "pass - valid iou value with decimal",
			input: "3.6",
		},
		{
			name:  "pass - valid iou value - leading zero after decimal",
			input: "345.023857",
		},
		{
			name:  "pass - valid iou value - negative value",
			input: "-0.2345",
		},
		{
			name:      "pass - canonical zero",
			input:     "0",
			expIsZero: true,
		},
		{
			name:      "pass - zero in decimal form",
			input:     "0.0",
			expIsZero: true,
		},
		{
			name:      "pass - signed zero",
			input:     "-0",
			expIsZero: true,
		},
		{
			name:      "pass - signed zero in decimal form",
			input:     "-0.0",
			expIsZero: true,
		},
		{
			name:      "pass - zero with exponent",
			input:     "0e5",
			expIsZero: true,
		},
		{
			name:      "pass - signed zero with exponent",
			input:     "-0e5",
			expIsZero: true,
		},
		{
			name:      "pass - signed zero with fractional zeros",
			input:     "-0.00",
			expIsZero: true,
		},
		{
			name:      "pass - zero with many fractional zeros",
			input:     "0.00000000000000000000000",
			expIsZero: true,
		},
		{
			name:   "fail - invalid iou value - leading zeros before decimal",
			input:  "-000.2345",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - invalid iou value - leading space",
			input:  " 1",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - invalid iou value - trailing characters",
			input:  "1abc",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - invalid iou value - prefixed characters",
			input:  "abc1",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - invalid iou value - comma",
			input:  "1,2",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - NaN literal",
			input:  "NaN",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - Inf literal",
			input:  "Inf",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - +Inf literal",
			input:  "+Inf",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - -Inf literal",
			input:  "-Inf",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - hex float",
			input:  "0x1p10",
			expErr: bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:   "fail - empty value",
			input:  "",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - bare minus sign",
			input:  "-",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - leading plus sign",
			input:  "+1",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - trailing decimal point",
			input:  "1.",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - leading decimal point",
			input:  ".5",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - missing exponent digits",
			input:  "1e",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - missing exponent digits with plus sign",
			input:  "1e+",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - missing exponent digits with minus sign",
			input:  "1e-",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - missing mantissa with exponent",
			input:  "-e5",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - bare signed decimal point",
			input:  "-.",
			expErr: ErrInvalidStringNumber,
		},
		{
			name:   "fail - invalid iou value - out of range precision",
			input:  "0.000000000000000000007265675687436598345739475",
			expErr: &OutOfRangeError{Type: "Precision"},
		},
		{
			name: "fail - invalid iou value - out of range exponent too large",
			// Needs adjustedExp = Scale + Precision - 16 > 80
			// 1e97: Scale=97, Precision=1, adjustedExp = 97+1-16 = 82 > 80
			input:  "1e97",
			expErr: &OutOfRangeError{Type: "Exponent"},
		},
		{
			name: "fail - invalid iou value - out of range exponent too small",
			// Needs adjustedExp = Scale + Precision - 16 < -96
			// 1e-113: Scale=-113, Precision=1, adjustedExp = -113+1-16 = -128 < -96
			input:  "1e-113",
			expErr: &OutOfRangeError{Type: "Exponent"},
		},
		{
			name:   "fail - exponent far out of range",
			input:  "1e1000",
			expErr: &OutOfRangeError{Type: "Exponent"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isZero, err := VerifyIOUValue(tt.input)
			if tt.expErr != nil {
				require.Error(t, err)
				require.EqualError(t, tt.expErr, err.Error())
				require.False(t, isZero)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expIsZero, isZero)
			}
		})
	}
}

func TestVerifyMPTValue(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		expErr error
	}{
		{
			name:   "pass - valid mpt value - integer",
			input:  "1000000",
			expErr: nil,
		},
		{
			name:   "pass - valid mpt value - zero",
			input:  "0",
			expErr: nil,
		},
		{
			name:   "pass - valid mpt value - max int64 (2^63 - 1)",
			input:  "9223372036854775807",
			expErr: nil,
		},
		{
			name:   "fail - invalid mpt value - decimal point",
			input:  "100.50",
			expErr: &InvalidAmountError{Amount: "100.50"},
		},
		{
			name:   "fail - invalid mpt value - negative number",
			input:  "-500",
			expErr: &InvalidAmountError{Amount: "-500"},
		},
		{
			name:   "fail - invalid mpt value - negative one",
			input:  "-1",
			expErr: &InvalidAmountError{Amount: "-1"},
		},
		{
			name:   "fail - invalid mpt value - negative 2^63",
			input:  "-9223372036854775808",
			expErr: &InvalidAmountError{Amount: "-9223372036854775808"},
		},
		{
			name:   "fail - invalid mpt value - non-numeric characters",
			input:  "100abc",
			expErr: &InvalidAmountError{Amount: "100abc"},
		},
		{
			name:   "fail - invalid mpt value - hex string",
			input:  "0x10000000000000005",
			expErr: &InvalidAmountError{Amount: "0x10000000000000005"},
		},
		{
			name:   "fail - invalid mpt value - high bit set (2^63)",
			input:  "9223372036854775808", // 2^63 (high bit set)
			expErr: &InvalidAmountError{Amount: "9223372036854775808"},
		},
		{
			name:   "fail - invalid mpt value - max uint64 (2^64 - 1)",
			input:  "18446744073709551615",
			expErr: &InvalidAmountError{Amount: "18446744073709551615"},
		},
		{
			name:   "fail - invalid mpt value - 2^64",
			input:  "18446744073709551616",
			expErr: &InvalidAmountError{Amount: "18446744073709551616"},
		},
		{
			name:   "fail - invalid mpt value - 2^64 + 5",
			input:  "18446744073709551621",
			expErr: &InvalidAmountError{Amount: "18446744073709551621"},
		},
		{
			name:   "fail - invalid mpt value - 2^128",
			input:  "340282366920938463463374607431768211456",
			expErr: &InvalidAmountError{Amount: "340282366920938463463374607431768211456"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verifyMPTValue(tt.input)
			if tt.expErr != nil {
				require.EqualError(t, tt.expErr, err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSerializeXRPAmount(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		allowNegative  bool
		expectedOutput []byte
		expErr         error
	}{
		{
			name:           "pass - valid xrp value - 1",
			input:          "524801",
			expectedOutput: []byte{0x40, 0x00, 0x00, 0x00, 0x00, 0x8, 0x2, 0x01},
			expErr:         nil,
		},
		{
			name:           "pass - valid xrp value - 2",
			input:          "7696581656832",
			expectedOutput: []byte{0x40, 0x00, 0x7, 0x00, 0x00, 0x4, 0x1, 0x00},
			expErr:         nil,
		},
		{
			name:           "pass - valid xrp value - 3",
			input:          "10000000",
			expectedOutput: []byte{0x40, 0x00, 0x00, 0x00, 0x00, 0x98, 0x96, 0x80},
			expErr:         nil,
		},
		{
			name:           "zero",
			input:          "0",
			expectedOutput: []byte{0x40, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name:           "leading zeros",
			input:          "00010",
			expectedOutput: []byte{0x40, 0, 0, 0, 0, 0, 0, 0x0a},
		},
		{
			name:           "fail - invalid xrp value - negative",
			input:          "-125000708",
			expectedOutput: nil,
			expErr:         &InvalidAmountError{Amount: "-125000708"},
		},
		{
			name:           "fail - invalid xrp value - decimal",
			input:          "125000708.0",
			expectedOutput: nil,
			expErr:         errInvalidXRPValue,
		},
		{
			name:           "boundary test - 1 less than max xrp value",
			input:          "99999999999999999",
			expectedOutput: []byte{0x41, 0x63, 0x45, 0x78, 0x5d, 0x89, 0xff, 0xff},
			expErr:         nil,
		},
		{
			name:           "boundary test - max drops",
			input:          "100000000000000000",
			expectedOutput: []byte{0x41, 0x63, 0x45, 0x78, 0x5d, 0x8a, 0x00, 0x00},
			expErr:         nil,
		},
		{
			name:           "boundary test - 10 billion XRP in drops",
			input:          "10000000000000000",
			expectedOutput: []byte{0x40, 0x23, 0x86, 0xf2, 0x6f, 0xc1, 0x00, 0x00},
			expErr:         nil,
		},
		{
			name:           "fail - uint64 overflow",
			input:          "1000000000000000000000000000000000000000",
			expectedOutput: nil,
			expErr:         fmt.Errorf("value '%s' is an invalid amount", "1000000000000000000000000000000000000000"),
		},
		{
			name:           "boundary test - 1 greater than max xrp value",
			input:          "100000000000000001",
			expectedOutput: nil,
			expErr:         &InvalidAmountError{Amount: "100000000000000001"},
		},
		{
			name: "signed positive", input: "10", allowNegative: true,
			expectedOutput: []byte{0x40, 0, 0, 0, 0, 0, 0, 0x0a},
		},
		{
			name: "signed negative", input: "-10", allowNegative: true,
			expectedOutput: []byte{0, 0, 0, 0, 0, 0, 0, 0x0a},
		},
		{
			name: "signed zero", input: "0", allowNegative: true,
			expectedOutput: []byte{0x40, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name: "signed negative zero", input: "-0", allowNegative: true,
			expectedOutput: []byte{0x40, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name: "signed leading zeros", input: "00010", allowNegative: true,
			expectedOutput: []byte{0x40, 0, 0, 0, 0, 0, 0, 0x0a},
		},
		{
			name: "signed negative leading zeros", input: "-00010", allowNegative: true,
			expectedOutput: []byte{0, 0, 0, 0, 0, 0, 0, 0x0a},
		},
		{
			name: "signed negative all zeros", input: "-000", allowNegative: true,
			expectedOutput: []byte{0x40, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name: "signed maximum", input: "100000000000000000", allowNegative: true,
			expectedOutput: []byte{0x41, 0x63, 0x45, 0x78, 0x5d, 0x8a, 0, 0},
		},
		{
			name: "signed minimum", input: "-100000000000000000", allowNegative: true,
			expectedOutput: []byte{0x01, 0x63, 0x45, 0x78, 0x5d, 0x8a, 0, 0},
		},
		{
			name: "signed below maximum", input: "99999999999999999", allowNegative: true,
			expectedOutput: []byte{0x41, 0x63, 0x45, 0x78, 0x5d, 0x89, 0xff, 0xff},
		},
		{
			name: "signed above minimum", input: "-99999999999999999", allowNegative: true,
			expectedOutput: []byte{0x01, 0x63, 0x45, 0x78, 0x5d, 0x89, 0xff, 0xff},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serializeXRPAmount(tt.input, tt.allowNegative)
			if tt.expErr != nil {
				require.EqualError(t, err, tt.expErr.Error())
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expectedOutput, got)
		})
	}
}

func TestSerializeIssuedCurrencyValue(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    []byte
		expectedErr error
	}{
		{
			name:        "pass - canonical zero value",
			input:       "0",
			expected:    []byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - canonical zero value - decimal form",
			input:       "0.0",
			expected:    []byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - canonical zero value - signed",
			input:       "-0",
			expected:    []byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - canonical zero value - exponent form",
			input:       "0e5",
			expected:    []byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid value - 2",
			input:       "1",
			expected:    []byte{0xD4, 0x83, 0x8D, 0x7E, 0xA4, 0xC6, 0x80, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid value - 3",
			input:       "2.1",
			expected:    []byte{0xD4, 0x87, 0x75, 0xF0, 0x5A, 0x07, 0x40, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid value - from Transaction 1 in main_test.go",
			input:       "7072.8",
			expected:    []byte{0xD5, 0x59, 0x20, 0xAC, 0x93, 0x91, 0x40, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid value - from Transaction 3 in main_test.go",
			input:       "0.6275558355",
			expected:    []byte{0xd4, 0x56, 0x4b, 0x96, 0x4a, 0x84, 0x5a, 0xc0},
			expectedErr: nil,
		},
		{
			name:        "pass - valid value - negative",
			input:       "-2",
			expected:    []byte{0x94, 0x87, 0x1A, 0xFD, 0x49, 0x8D, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid value - negative - 2",
			input:       "-7072.8",
			expected:    []byte{0x95, 0x59, 0x20, 0xAC, 0x93, 0x91, 0x40, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid value - large currency amount",
			input:       "1111111111111111.0",
			expected:    []byte{0xD8, 0x43, 0xF2, 0x8C, 0xB7, 0x15, 0x71, 0xC7},
			expectedErr: nil,
		},
		{
			name:        "pass -boundary test - max precision - max exponent",
			input:       "9999999999999999e80",
			expected:    []byte{0xec, 0x63, 0x86, 0xf2, 0x6f, 0xc0, 0xff, 0xff},
			expectedErr: nil,
		},
		{
			name:        "fail - non-canonical leading-zero mantissa",
			input:       "00.5",
			expected:    nil,
			expectedErr: ErrInvalidStringNumber,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SerializeIssuedCurrencyValue(tt.input)

			if tt.expectedErr != nil {
				require.EqualError(t, tt.expectedErr, err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expected, got)
			}
		})
	}
}

func TestSerializeIssuedCurrencyCode(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    []byte
		expectedErr error
	}{
		{
			name:        "pass - valid standard currency - ISO4217 - USD",
			input:       "USD",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid standard currency - ISO4217 - USD - hex",
			input:       "0000000000000000000000005553440000000000",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid standard currency - non ISO4217 - BTC",
			input:       "BTC",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x42, 0x54, 0x43, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - valid standard currency - non ISO4217 - BTC - hex",
			input:       "0000000000000000000000004254430000000000",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x42, 0x54, 0x43, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "fail - disallowed standard currency - XRP",
			input:       "XRP",
			expected:    nil,
			expectedErr: &InvalidCodeError{Disallowed: "XRP uppercase"},
		},
		{
			name:        "fail - disallowed standard currency - XRP - hex",
			input:       "0000000000000000000000005852500000000000",
			expected:    nil,
			expectedErr: &InvalidCodeError{Disallowed: "XRP uppercase"},
		},
		{
			name:        "fail - invalid standard currency - 4 characters",
			input:       "ABCD",
			expected:    nil,
			expectedErr: &InvalidCodeError{Disallowed: "ABCD"},
		},
		{
			name:        "fail - 0x-prefixed 42-char hex currency disallowed",
			input:       "0x0000000000000000000000005553440000000000",
			expected:    nil,
			expectedErr: &InvalidCodeError{Disallowed: "0x0000000000000000000000005553440000000000"},
		},
		{
			name:        "pass - valid non-standard currency - 4 characters - hex",
			input:       "4142434400000000000000000000000000000000",
			expected:    []byte{0x41, 0x42, 0x43, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - special case - XRP - hex",
			input:       "0000000000000000000000000000000000000000",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - standard currency - valid symbols in currency code - 3 characters",
			input:       "A*B",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x41, 0x2a, 0x42, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - standard currency - valid symbols in currency code - 3 characters - hex",
			input:       "000000000000000000000000412a420000000000",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x41, 0x2a, 0x42, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - standard currency - 3 characters starting with 0x",
			input:       "0xA",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x30, 0x78, 0x41, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - non-standard currency starting with 0x00 and zero bytes 12..14",
			input:       "0001000000000000000000000000000000000000",
			expected:    []byte{0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "pass - raw 160-bit hex with non-ISO bytes in standard slot",
			input:       "00000000000000000000000041442F0000000000",
			expected:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x41, 0x44, 0x2f, 0x00, 0x00, 0x00, 0x00, 0x00},
			expectedErr: nil,
		},
		{
			name:        "fail - standard currency - invalid characters in currency code",
			input:       "AD/",
			expected:    nil,
			expectedErr: &InvalidCodeError{Disallowed: "AD/"},
		},
		{
			name:        "fail - standard currency - space in currency code",
			input:       "A A",
			expected:    nil,
			expectedErr: &InvalidCodeError{Disallowed: "A A"},
		},
		{
			name:        "fail - 40-char non-hex currency code",
			input:       "ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ",
			expected:    nil,
			expectedErr: &InvalidCodeError{Disallowed: "ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EncodeIssuedCurrencyCode(tt.input)

			if tt.expectedErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, ErrInvalidCurrency)
				var codeErr *InvalidCodeError
				require.ErrorAs(t, err, &codeErr)
				if wantCodeErr, ok := errors.AsType[*InvalidCodeError](tt.expectedErr); ok {
					require.Equal(t, wantCodeErr.Disallowed, codeErr.Disallowed)
				}
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expected, got)
			}
		})
	}
}

func TestSerializeIssuedCurrencyAmount(t *testing.T) {
	tests := []struct {
		name          string
		inputValue    string
		inputCurrency string
		inputIssuer   string
		expected      []byte
		expectedErr   error
	}{
		{
			name:          "fail - invalid value",
			inputValue:    "fail - invalid value",
			inputCurrency: "USD",
			inputIssuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			expected:      nil,
			expectedErr:   bigdecimal.ErrInvalidCharacter{Allowed: bigdecimal.AllowedCharacters},
		},
		{
			name:          "fail - invalid currency code",
			inputValue:    "7072.8",
			inputCurrency: "USDD",
			inputIssuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			expected:      nil,
			expectedErr:   &InvalidCodeError{"USDD"},
		},
		{
			name:          "fail - invalid issuer",
			inputValue:    "7072.8",
			inputCurrency: "USD",
			inputIssuer:   "fail - invalid issuer",
			expected:      nil,
			expectedErr:   addresscodec.ErrInvalidClassicAddress,
		},
		{
			name:          "pass - valid serialized issued currency amount",
			inputValue:    "7072.8",
			inputCurrency: "USD",
			inputIssuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			expected:      []byte{0xD5, 0x59, 0x20, 0xAC, 0x93, 0x91, 0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0A, 0x20, 0xB3, 0xC8, 0x5F, 0x48, 0x25, 0x32, 0xA9, 0x57, 0x8D, 0xBB, 0x39, 0x50, 0xB8, 0x5C, 0xA0, 0x65, 0x94, 0xD1},
			expectedErr:   nil,
		},
		{
			name:          "pass - valid serialized issued currency amount - 2",
			inputValue:    "0.6275558355",
			inputCurrency: "USD",
			inputIssuer:   "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
			expected:      []byte{0xd4, 0x56, 0x4b, 0x96, 0x4a, 0x84, 0x5a, 0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00, 0x69, 0xd3, 0x3b, 0x18, 0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16, 0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6},
			expectedErr:   nil,
		},
		{
			name:          "pass - valid serialized issued currency amount - zero value",
			inputValue:    "0",
			inputCurrency: "USD",
			inputIssuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			expected:      []byte{0x80, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0xa, 0x20, 0xb3, 0xc8, 0x5f, 0x48, 0x25, 0x32, 0xa9, 0x57, 0x8d, 0xbb, 0x39, 0x50, 0xb8, 0x5c, 0xa0, 0x65, 0x94, 0xd1},
			expectedErr:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serializeIssuedCurrencyAmount(tt.inputValue, tt.inputCurrency, tt.inputIssuer)

			if tt.expectedErr != nil {
				require.EqualError(t, tt.expectedErr, err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expected, got)
			}
		})
	}
}

func TestSerializeMPTCurrencyValue(t *testing.T) {
	tests := []struct {
		name           string
		value          string
		expectedOutput []byte
		expErr         error
	}{
		{
			name:           "pass - valid value - 1000000",
			value:          "1000000",
			expectedOutput: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x0F, 0x42, 0x40},
			expErr:         nil,
		},
		{
			name:           "pass - valid value - zero",
			value:          "0",
			expectedOutput: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expErr:         nil,
		},
		{
			name:           "pass - valid value - large integer",
			value:          "9223372036854775807", // 2^63-1
			expectedOutput: []byte{0x7F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
			expErr:         nil,
		},
		{
			name:           "fail - invalid mpt value - decimal point",
			value:          "100.50",
			expectedOutput: nil,
			expErr:         &InvalidAmountError{Amount: "100.50"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serializeMPTCurrencyValue(tt.value)

			if tt.expErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.expErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedOutput, got)
			}
		})
	}
}

func TestSerializeMPTCurrencyIssuanceID(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedOutput []byte
		expErr         error
	}{
		{
			name:  "pass - valid issuance ID",
			input: "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			expectedOutput: []byte{
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			expErr: nil,
		},
		{
			name:           "fail - too short issuance ID",
			input:          "1234567890",
			expectedOutput: nil,
			expErr:         errors.New("mpt_issuance_id must be exactly 24 bytes"),
		},
		{
			name:           "fail - too long issuance ID",
			input:          "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF00",
			expectedOutput: nil,
			expErr:         errors.New("mpt_issuance_id must be exactly 24 bytes"),
		},
		{
			name:           "fail - non-hex characters",
			input:          "1234567890ABCDEFGHIJKLMN1234567890ABCDEF1234",
			expectedOutput: nil,
			expErr:         errors.New("encoding/hex: invalid byte: U+0047 'G'"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serializeMPTCurrencyIssuanceID(tt.input)

			if tt.expErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.expErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedOutput, got)
			}
		})
	}
}

func TestSerializeMPTCurrencyAmount(t *testing.T) {
	validIssuanceID := "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF"

	tests := []struct {
		name           string
		value          string
		issuanceID     string
		expectedOutput []byte
		expErr         error
	}{
		{
			name:       "pass - valid amount - 1000000",
			value:      "1000000",
			issuanceID: validIssuanceID,
			expectedOutput: []byte{
				0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0F, 0x42, 0x40,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			expErr: nil,
		},
		{
			name:       "pass - valid amount - zero",
			value:      "0",
			issuanceID: validIssuanceID,
			expectedOutput: []byte{
				0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			expErr: nil,
		},
		{
			name:           "fail - invalid mpt value - decimal point",
			value:          "100.50",
			issuanceID:     validIssuanceID,
			expectedOutput: nil,
			expErr:         &InvalidAmountError{Amount: "100.50"},
		},
		{
			name:           "fail - invalid issuance ID - wrong length",
			value:          "1000000",
			issuanceID:     "1234567890",
			expectedOutput: nil,
			expErr:         errors.New("mpt_issuance_id must be exactly 24 bytes"),
		},
		{
			name:           "fail - invalid issuance ID - not hex",
			value:          "1000000",
			issuanceID:     "1234567890ABCDEFGHIJKLMNOPQRSTUVWXYZ1234",
			expectedOutput: nil,
			expErr:         errors.New("encoding/hex: invalid byte: U+0047 'G'"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serializeMPTCurrencyAmount(tt.value, tt.issuanceID)

			if tt.expErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.expErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedOutput, got)
			}
		})
	}
}

func TestDeserializeMPTValue(t *testing.T) {
	tests := []struct {
		name           string
		input          []byte
		expectedOutput string
		expErr         error
	}{
		{
			name:           "pass - valid positive value",
			input:          []byte{0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0F, 0x42, 0x40},
			expectedOutput: "1000000",
			expErr:         nil,
		},
		{
			name:           "fail - negative value",
			input:          []byte{0x20, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0F, 0x42, 0x40},
			expectedOutput: "-1000000",
			expErr:         nil,
		},
		{
			name:           "fail - too short input",
			input:          []byte{0x60, 0x00},
			expectedOutput: "",
			expErr:         errInvalidMPTLength,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := deserializeMPTValue(tt.input)

			if tt.expErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.expErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedOutput, got)
			}
		})
	}
}

func TestDeserializeMPTIssuanceID(t *testing.T) {
	tests := []struct {
		name           string
		input          []byte
		expectedOutput string
		expErr         error
	}{
		{
			name: "pass - valid issuance ID",
			input: []byte{
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			expectedOutput: "1234567890abcdef1234567890abcdef1234567890abcdef",
			expErr:         nil,
		},
		{
			name:           "fail - too short input",
			input:          []byte{0x12, 0x34, 0x56},
			expectedOutput: "",
			expErr:         errors.New("not enough bytes for MPT issuance ID, need 24 bytes"),
		},
		{
			name: "pass - all zeros",
			input: []byte{
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
			},
			expectedOutput: "000000000000000000000000000000000000000000000000",
			expErr:         nil,
		},
		{
			name: "pass - special characters in hex",
			input: []byte{
				0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF, 0xAA, 0xBB,
				0xCC, 0xDD, 0xEE, 0xFF, 0xAA, 0xBB, 0xCC, 0xDD,
				0xEE, 0xFF, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF,
			},
			expectedOutput: "aabbccddeeffaabbccddeeffaabbccddeeffaabbccddeeff",
			expErr:         nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := deserializeMPTIssuanceID(tt.input)

			if tt.expErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.expErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedOutput, got)
			}
		})
	}
}

func TestDeserializeMPTAmount(t *testing.T) {
	tests := []struct {
		name           string
		input          []byte
		expectedOutput map[string]any
		expErr         error
	}{
		{
			name: "pass - valid complete MPT amount",
			input: []byte{
				0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0F, 0x42, 0x40,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			expectedOutput: map[string]any{
				"value":           "1000000",
				"mpt_issuance_id": "1234567890abcdef1234567890abcdef1234567890abcdef",
			},
			expErr: nil,
		},
		{
			name:           "fail - invalid length",
			input:          []byte{0x60, 0x00, 0x00},
			expectedOutput: nil,
			expErr:         errInvalidMPTLength,
		},
		{
			name: "pass - negative value",
			input: []byte{
				0x20, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0F, 0x42, 0x40,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			expectedOutput: map[string]any{
				"value":           "-1000000",
				"mpt_issuance_id": "1234567890abcdef1234567890abcdef1234567890abcdef",
			},
			expErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := deserializeMPTAmount(tt.input)

			if tt.expErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.expErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedOutput, got)
			}
		})
	}
}

func TestIsNative(t *testing.T) {
	tests := []struct {
		name     string
		input    byte
		expected bool
	}{
		{
			name:     "native XRP",
			input:    64, // 64 in binary is 01000000. If the first bit of the first byte is 0, it is deemed to be native XRP
			expected: true,
		},
		{
			name:     "not native XRP",
			input:    128, // 128 in binary is 10000000. If the first bit of the first byte is not 0, it is deemed to be not native XRP
			expected: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, isNative(tt.input))
		})
	}
}

func TestIsPositive(t *testing.T) {
	tests := []struct {
		name     string
		input    byte
		expected bool
	}{
		{
			name:     "positive",
			input:    64, // 64 in binary is 01000000. If the second bit of the first byte is 1, it is deemed positive
			expected: true,
		},
		{
			name:     "negative",
			input:    128, // 128 in binary is 10000000. If the second bit of the first byte is 0, it is deemed negative
			expected: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, isPositive(tt.input))
		})
	}
}

func TestAmount_FromJson(t *testing.T) {
	testcases := []struct {
		name     string
		input    any
		expected []byte
		err      error
		expPass  bool
	}{
		{
			name:     "pass - positive native xrp",
			input:    "10000000000000000",
			expected: []byte{0x40, 0x23, 0x86, 0xf2, 0x6f, 0xc1, 0x00, 0x00},
			err:      nil,
			expPass:  true,
		},
		{
			name: "pass - positive issued currency",
			input: map[string]any{
				"value":    "10000000000000000",
				"currency": "USD",
				"issuer":   "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
			},
			expected: []byte{0xd8, 0x83, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x69, 0xd3, 0x3b, 0x18, 0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16, 0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6},
			err:      nil,
			expPass:  true,
		},
		{
			name: "pass - positive mpt currency",
			input: map[string]any{
				"value":           "1000000",
				"mpt_issuance_id": "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			},
			expected: []byte{
				0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0f, 0x42, 0x40,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			err:     nil,
			expPass: true,
		},
		{
			name: "fail - invalid mpt value",
			input: map[string]any{
				"value":           "100.50",
				"mpt_issuance_id": "1234567890ABCDEF1234567890ABCDEF", // 24 chars hex
			},
			expected: nil,
			err:      &InvalidAmountError{Amount: "100.50"},
			expPass:  false,
		},
		{
			name: "fail - invalid mpt issuance id length",
			input: map[string]any{
				"value":           "1000000",
				"mpt_issuance_id": "1234", // too short
			},
			expected: nil,
			err:      errors.New("mpt_issuance_id must be exactly 24 bytes"),
			expPass:  false,
		},
		{
			name:     "fail - invalid amount type",
			input:    10000000000000000,
			expected: nil,
			err:      errors.New("invalid amount type"),
			expPass:  false,
		},
		{
			name: "fail - issued currency value as float64",
			input: map[string]any{
				"value":    float64(10000000000000000),
				"currency": "USD",
				"issuer":   "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
			},
			expected: nil,
			err:      errFloat64AmountValue,
			expPass:  false,
		},
		{
			name: "pass - issued currency value as json.Number",
			input: map[string]any{
				"value":    json.Number("10000000000000000"),
				"currency": "USD",
				"issuer":   "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
			},
			expected: []byte{
				0xd8, 0x83, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x00,
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00, 0x55, 0x53, 0x44, 0x00,
				0x00, 0x00, 0x00, 0x00, 0x69, 0xd3, 0x3b, 0x18,
				0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16,
				0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6,
			},
			err:     nil,
			expPass: true,
		},
		{
			name: "fail - mpt currency value as float64",
			input: map[string]any{
				"value":           float64(1000000),
				"mpt_issuance_id": "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			},
			expected: nil,
			err:      errFloat64AmountValue,
			expPass:  false,
		},
		{
			name: "pass - mpt currency value as json.Number",
			input: map[string]any{
				"value":           json.Number("1000000"),
				"mpt_issuance_id": "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			},
			expected: []byte{
				0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0f, 0x42, 0x40,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
			},
			err:     nil,
			expPass: true,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			amount := &Amount{}
			actual, err := amount.FromJSON(tc.input)
			require.Equal(t, tc.expected, actual)
			if tc.expPass {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestAmount_FromJson_JSONNumberValuePrecision(t *testing.T) {
	testcases := []struct {
		name  string
		value string
	}{
		{
			name:  "safe value matches exact string",
			value: "1000",
		},
		{
			name:  "unsafe value matches exact string",
			value: "9007199254740993",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			expected, err := (&Amount{}).FromJSON(map[string]any{
				"value":    tc.value,
				"currency": "USD",
				"issuer":   "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
			})
			require.NoError(t, err)

			actual, err := (&Amount{}).FromJSON(map[string]any{
				"value":    json.Number(tc.value),
				"currency": "USD",
				"issuer":   "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
			})
			require.NoError(t, err)
			require.Equal(t, expected, actual)
		})
	}
}

func TestAmount_FromJson_RejectsFloat64Value(t *testing.T) {
	testcases := []struct {
		name  string
		value string
	}{
		{
			name:  "safe value is rejected",
			value: "1000",
		},
		{
			name:  "unsafe value is rejected",
			value: "9007199254740993",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var input map[string]any
			err := json.Unmarshal(fmt.Appendf(nil, `{
				"value": %s,
				"currency": "USD",
				"issuer": "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp"
			}`, tc.value), &input)
			require.NoError(t, err)
			require.IsType(t, float64(0), input["value"])

			_, err = (&Amount{}).FromJSON(input)
			require.ErrorIs(t, err, errFloat64AmountValue)
		})
	}
}

func TestAmount_ToJson(t *testing.T) {
	defs := definitions.Get()

	testcases := []struct {
		name     string
		malleate func(t *testing.T) interfaces.BinaryParser
		expected any
		err      error
		expPass  bool
	}{
		{
			name: "fail - peek error",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				mock := testutil.NewMockBinaryParser(gomock.NewController(t))
				mock.EXPECT().Peek().Return(byte(0), errors.New("peek error"))
				return mock
			},
			expected: nil,
			err:      errors.New("peek error"),
			expPass:  false,
		},
		{
			name: "fail - read bytes error",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				mock := testutil.NewMockBinaryParser(gomock.NewController(t))
				mock.EXPECT().Peek().AnyTimes().Return(byte(0), nil)
				mock.EXPECT().ReadBytes(gomock.Any()).AnyTimes().Return([]byte{}, errors.New("read bytes error"))
				return mock
			},
			err:     errors.New("read bytes error"),
			expPass: false,
		},
		{
			name: "fail - deserialize token error",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x40}, defs)
			},
			expected: nil,
			err:      &InvalidAmountError{"1"},
			expPass:  false,
		},
		{
			name: "pass - positive native xrp",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x40, 0x23, 0x86, 0xf2, 0x6f, 0xc1, 0x00, 0x00}, defs)
			},
			expected: "10000000000000000",
			expPass:  true,
			err:      nil,
		},
		{
			name: "pass - positive issued currency",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0xd8, 0x83, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x69, 0xd3, 0x3b, 0x18, 0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16, 0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6}, defs)
			},
			expected: map[string]any{"value": "10000000000000000", "currency": "USD", "issuer": "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp"},
			expPass:  true,
			err:      nil,
		},
		{
			name: "pass - lowercase issued currency",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0xd8, 0x83, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x75, 0x73, 0x64, 0x0, 0x0, 0x0, 0x0, 0x0, 0x69, 0xd3, 0x3b, 0x18, 0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16, 0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6}, defs)
			},
			expected: map[string]any{"value": "10000000000000000", "currency": "usd", "issuer": "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp"},
			expPass:  true,
			err:      nil,
		},
		{
			name: "pass - mixed-case xrP issued currency",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0xd8, 0x83, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x78, 0x72, 0x50, 0x0, 0x0, 0x0, 0x0, 0x0, 0x69, 0xd3, 0x3b, 0x18, 0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16, 0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6}, defs)
			},
			expected: map[string]any{"value": "10000000000000000", "currency": "xrP", "issuer": "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp"},
			expPass:  true,
			err:      nil,
		},
		{
			name: "pass - non-standard hex currency with USD in bytes 12..14",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0xd8, 0x83, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x0, 0x01, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x69, 0xd3, 0x3b, 0x18, 0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16, 0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6}, defs)
			},
			expected: map[string]any{"value": "10000000000000000", "currency": "0100000000000000000000005553440000000000", "issuer": "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp"},
			expPass:  true,
			err:      nil,
		},
		{
			name: "pass - standard-slot XRP bytes stay uppercase hex",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0xd8, 0x83, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x58, 0x52, 0x50, 0x0, 0x0, 0x0, 0x0, 0x0, 0x69, 0xd3, 0x3b, 0x18, 0xd5, 0x33, 0x85, 0xf8, 0xa3, 0x18, 0x55, 0x16, 0xc2, 0xed, 0xa5, 0xde, 0xdb, 0x8a, 0xc5, 0xc6}, defs)
			},
			expected: map[string]any{"value": "10000000000000000", "currency": "0000000000000000000000005852500000000000", "issuer": "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp"},
			expPass:  true,
			err:      nil,
		},
		{
			name: "pass - positive mpt currency",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{
					0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0f, 0x42, 0x40,
					0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
					0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
					0x12, 0x34, 0x56, 0x78, 0x90, 0xAB, 0xCD, 0xEF,
				}, defs)
			},
			expected: map[string]any{
				"value":           "1000000",
				"mpt_issuance_id": "1234567890abcdef1234567890abcdef1234567890abcdef",
			},
			expPass: true,
			err:     nil,
		},
		// {
		// 	name: "pass - issued currency",
		// },
		// {
		// 	name: "pass - native xrp",
		// },
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			amount := &Amount{}
			mock := tc.malleate(t)
			actual, err := amount.ToJSON(mock, DecodeContext{})
			require.Equal(t, tc.expected, actual)
			if tc.expPass {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestAmount_ToJSONEnforcesCanonicalIOUValue(t *testing.T) {
	defs := definitions.Get()
	tests := []struct {
		name        string
		exponent    int
		mantissa    uint64
		expectedErr error
	}{
		{
			name:        "fail - zero mantissa outside zero sentinel",
			exponent:    0,
			mantissa:    0,
			expectedErr: errInvalidAmountValue,
		},
		{
			name:        "fail - mantissa below canonical range",
			exponent:    MaxIOUExponent,
			mantissa:    MinIOUMantissa - 1,
			expectedErr: errInvalidAmountValue,
		},
		{
			name:        "fail - mantissa above canonical range",
			exponent:    0,
			mantissa:    MaxIOUMantissa + 1,
			expectedErr: errInvalidAmountValue,
		},
		{
			name:        "fail - exponent below canonical range",
			exponent:    MinIOUExponent - 1,
			mantissa:    MinIOUMantissa,
			expectedErr: &OutOfRangeError{Type: "Exponent"},
		},
		{
			name:        "fail - exponent above canonical range",
			exponent:    MaxIOUExponent + 1,
			mantissa:    MinIOUMantissa,
			expectedErr: &OutOfRangeError{Type: "Exponent"},
		},
		{
			name:        "pass - min exponent and min mantissa",
			exponent:    MinIOUExponent,
			mantissa:    MinIOUMantissa,
			expectedErr: nil,
		},
		{
			name:        "pass - max exponent and max mantissa",
			exponent:    MaxIOUExponent,
			mantissa:    MaxIOUMantissa,
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := serdes.NewBinaryParser(issuedCurrencyAmountBytes(tt.exponent, tt.mantissa), defs)

			actual, err := (&Amount{}).ToJSON(parser, DecodeContext{})

			if tt.expectedErr != nil {
				require.Nil(t, actual)
				require.Equal(t, tt.expectedErr, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, actual)
		})
	}
}

func issuedCurrencyAmountBytes(exponent int, mantissa uint64) []byte {
	serial := uint64(ZeroCurrencyAmountHex) // Set the not-XRP bit and start from the issued-currency zero pattern.
	serial |= PosSignBitMask                // Set the positive sign bit so these fixtures only vary exponent and mantissa.
	serial |= uint64(exponent+97) << 54     // Store the XRPL biased exponent in bits 54 through 61.
	serial |= mantissa                      // Store the mantissa in the low 54 bits.

	valueBytes := make([]byte, NativeAmountByteLength) // Allocate the 8-byte issued-currency value prefix.
	binary.BigEndian.PutUint64(valueBytes, serial)     // Encode the 64-bit value in XRPL wire byte order.

	currencyBytes := []byte{ // Build the 20-byte standard currency slot for USD.
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		'U', 'S', 'D', // Bytes 12 through 14 contain the standard currency code.
		0x00, 0x00, 0x00, 0x00, 0x00,
	}
	issuerBytes := []byte{ // AccountID bytes for rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp.
		0x69, 0xd3, 0x3b, 0x18,
		0xd5, 0x33, 0x85, 0xf8,
		0xa3, 0x18, 0x55, 0x16,
		0xc2, 0xed, 0xa5, 0xde,
		0xdb, 0x8a, 0xc5, 0xc6,
	}

	data := make([]byte, 0, CurrencyAmountByteLength)
	data = append(data, valueBytes...)
	data = append(data, currencyBytes...)
	data = append(data, issuerBytes...)

	return data // Return value + currency + issuer in the binary amount layout.
}

// TestValueToString covers all branches of valueToString
func TestValueToString(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		exp    string
		expErr bool
	}{
		{"pass - string", "foo", "foo", false},
		{"pass - json.Number", json.Number("123.45"), "123.45", false},
		{"fail - float64 integer", float64(42), "", true},
		{"fail - float64 decimal", float64(3.14), "", true},
		{"fail - float64 negative", float64(-2.5), "", true},
		{"fail - float64 zero", float64(0), "", true},
		{"fail - float64 large integer", float64(1000000), "", true},
		{"fail - unsupported int", int(7), "", true},
		{"fail - unsupported int64", int64(8), "", true},
		{"fail - unsupported uint64", uint64(9), "", true},
		{"fail - unsupported slice", []int{1, 2, 3}, "", true},
		{"fail - unsupported map", map[string]string{"key": "value"}, "", true},
		{"fail - unsupported nil", nil, "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := valueToString(tc.input)
			if tc.expErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.exp, got)
			}
		})
	}
}

// Extend TestAmount_FromJson with missing‐field and unsupported‐type cases
func TestAmount_FromJson_Errors(t *testing.T) {
	issuer := "rEXAMPLEissuer123456789012345678"
	currency := "USD"

	cases := []struct {
		name   string
		input  any
		expErr string
	}{
		{
			name:   "fail - missing value",
			input:  map[string]any{"currency": currency, "issuer": issuer},
			expErr: "amount missing value field",
		},
		{
			name:   "fail - unsupported value type",
			input:  map[string]any{"value": []int{1}, "currency": currency, "issuer": issuer},
			expErr: "invalid amount value: unsupported amount value type: \\[\\]int",
		},
		{
			name:   "fail - missing currency",
			input:  map[string]any{"value": "1", "issuer": issuer},
			expErr: "issued currency missing currency field",
		},
		{
			name:   "fail - missing issuer (IOU)",
			input:  map[string]any{"value": "1", "currency": currency},
			expErr: "issued currency missing issuer field",
		},
		{
			name:   "fail - unsupported mpt_issuance_id type",
			input:  map[string]any{"value": "1", "mpt_issuance_id": []int{1}},
			expErr: "invalid mpt_issuance_id: unsupported amount value type: \\[\\]int",
		},
		{
			name:   "fail - invalid mpt_issuance_id hex",
			input:  map[string]any{"value": "1", "mpt_issuance_id": "zzzz"},
			expErr: "encoding/hex: invalid byte",
		},
		{
			name:   "fail - invalid amount type",
			input:  123,
			expErr: "invalid amount type",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := (&Amount{}).FromJSON(tc.input)
			require.Error(t, err)
			require.Regexp(t, tc.expErr, err.Error())
		})
	}
}

func TestSerializeXRPAmountInvalidSyntax(t *testing.T) {
	for _, allowNegative := range []bool{false, true} {
		for _, input := range []string{"", "-", "+", "--10", "--0", "-+10", "+-10", "+10", "+0", "+000", "1.5", "1e2", "0x10", "1_000", " 10", "10 ", "NaN", "Inf"} {
			t.Run(fmt.Sprintf("allowNegative=%t/%q", allowNegative, input), func(t *testing.T) {
				encoded, err := serializeXRPAmount(input, allowNegative)
				require.Error(t, err)
				require.Nil(t, encoded)
			})
		}
	}
}

func TestSerializeXRPAmountOutOfRange(t *testing.T) {
	inputs := []string{
		"100000000000000001", "-100000000000000001",
		"9223372036854775807", "-9223372036854775808",
		"18446744073709551616", "-18446744073709551616",
		"999999999999999999999999999999", "-999999999999999999999999999999",
	}
	for _, allowNegative := range []bool{false, true} {
		for _, input := range inputs {
			t.Run(fmt.Sprintf("allowNegative=%t/%s", allowNegative, input), func(t *testing.T) {
				encoded, err := serializeXRPAmount(input, allowNegative)
				var invalidAmount *InvalidAmountError
				require.ErrorAs(t, err, &invalidAmount)
				require.Equal(t, input, invalidAmount.Amount)
				require.Nil(t, encoded)
			})
		}
	}
}
