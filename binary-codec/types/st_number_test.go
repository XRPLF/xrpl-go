package types

import (
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/stretchr/testify/require"
)

func TestNumber_FromJSON_ToJSON_Roundtrip(t *testing.T) {
	tt := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Positive normal value",
			input:    "99",
			expected: "99",
		},
		{
			name:     "Positive very large value",
			input:    "100000000000",
			expected: "1e11",
		},
		{
			name:     "Positive large value",
			input:    "10000000000",
			expected: "10000000000",
		},
		{
			name:     "Negative normal value",
			input:    "-123",
			expected: "-123",
		},
		{
			name:     "Negative very large value",
			input:    "-100000000000",
			expected: "-1e11",
		},
		{
			name:     "Negative large value",
			input:    "-10000000000",
			expected: "-10000000000",
		},
		{
			name:     "Positive very small value",
			input:    "0.00000000001",
			expected: "1e-11",
		},
		{
			name:     "Positive small value",
			input:    "0.0001",
			expected: "0.0001",
		},
		{
			name:     "Zero roundtrip",
			input:    "0",
			expected: "0",
		},
		{
			name:     "Roundtrip scientific positive",
			input:    "1.23e5",
			expected: "123000",
		},
		{
			name:     "Roundtrip scientific negative",
			input:    "-4.56e-7",
			expected: "-0.000000456",
		},
		{
			name:     "Negative medium value",
			input:    "-987654321",
			expected: "-987654321",
		},
		{
			name:     "Positive medium value",
			input:    "987654321",
			expected: "987654321",
		},
		{
			name:     "Decimal without exponent",
			input:    "0.5",
			expected: "0.5",
		},
		{
			name:     "Max int64 mantissa exact",
			input:    "9223372036854775807",
			expected: "9223372036854775807",
		},
		{
			name:     "Negative max int64 mantissa exact",
			input:    "-9223372036854775807",
			expected: "-9223372036854775807",
		},
		{
			name:     "Shrunk 18-digit mantissa above max int64 exact",
			input:    "9223372036854775810",
			expected: "9223372036854775810",
		},
		{
			name:     "Small value with trailing zeros",
			input:    "0.002500",
			expected: "0.0025",
		},
		{
			name:     "Large value with trailing zeros",
			input:    "9900000000000000000000",
			expected: "99e20",
		},
		{
			name:     "Small value with leading zeros",
			input:    "0.0000000000000000000099",
			expected: "99e-22",
		},
	}

	defs := definitions.Get()

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			n := &Number{}

			// FromJSON
			encoded, err := n.FromJSON(tc.input)
			require.NoError(t, err)
			require.Len(t, encoded, 12, "encoded bytes should be 12 bytes")

			// ToJSON
			parser := serdes.NewBinaryParser(encoded, defs)
			result, err := n.ToJSON(parser, DecodeContext{})
			require.NoError(t, err)
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestNumber_FromJSON_Errors(t *testing.T) {
	tt := []struct {
		name        string
		input       any
		expectedErr error
	}{
		{
			name:        "Exponent overflow",
			input:       "1e40000",
			expectedErr: ErrInvalidExponent,
		},
		{
			name:        "Mantissa and exponent overflow",
			input:       "99999999999999999999e32768",
			expectedErr: ErrNumberOverflow,
		},
		{
			name:        "Underflow - value too small",
			input:       "1e-40000",
			expectedErr: ErrNumberUnderflow,
		},
		{
			name:        "Underflow - int32 wraparound negative exponent",
			input:       "1e-4294967295",
			expectedErr: ErrNumberUnderflow,
		},
		{
			name:        "Overflow - int32 wraparound positive exponent",
			input:       "1e4294967295",
			expectedErr: ErrInvalidExponent,
		},
		{
			name:        "Zero with out-of-range exponent",
			input:       "0e99999999999999999999",
			expectedErr: ErrInvalidExponent,
		},
		{
			name:        "Lossy rounding above max int64 (last digit >= 5)",
			input:       "9223372036854775895",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Lossy rounding above max int64 (last digit < 5)",
			input:       "9323372036854775804",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Lossy rounding max int64 plus one",
			input:       "9223372036854775808",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Lossy rounding negative min int64",
			input:       "-9223372036854775808",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Lossy rounding mantissa > 19 significant digits",
			input:       "9999999999999999999999",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Lossy rounding 20 significant digits",
			input:       "92233720368547758079",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Invalid grammar - leading zero",
			input:       "01",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Invalid grammar - surrounding whitespace",
			input:       " 2 ",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Invalid grammar - missing integer part",
			input:       ".5",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Invalid grammar - trailing decimal point",
			input:       "1.",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Invalid input - letters",
			input:       "abc123",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Invalid input - empty string",
			input:       "",
			expectedErr: ErrInvalidNumber,
		},
		{
			name:        "Invalid type - not a string",
			input:       12345,
			expectedErr: ErrInvalidNumber,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			n := &Number{}
			result, err := n.FromJSON(tc.input)
			require.ErrorIs(t, err, tc.expectedErr)
			require.Nil(t, result)
		})
	}
}

func TestNumber_HexRoundtrip(t *testing.T) {
	defs := definitions.Get()
	n := &Number{}

	encoded, err := n.FromJSON("42.7")
	require.NoError(t, err)

	// Convert to hex and back
	hexStr := hex.EncodeToString(encoded)
	decoded, err := hex.DecodeString(hexStr)
	require.NoError(t, err)

	// Parse the decoded bytes
	parser := serdes.NewBinaryParser(decoded, defs)
	result, err := n.ToJSON(parser, DecodeContext{})
	require.NoError(t, err)
	require.Equal(t, "42.7", result)
}

func TestNumber_ToJSON_Zero(t *testing.T) {
	defs := definitions.Get()
	n := &Number{}

	// Construct zero bytes manually: mantissa=0 (8 bytes), exponent=0x80000000 (4 bytes)
	buf := make([]byte, 12)
	writeInt64BE(buf, 0, 0)
	writeInt32BE(buf, defaultZeroExp, 8)

	parser := serdes.NewBinaryParser(buf, defs)
	result, err := n.ToJSON(parser, DecodeContext{})
	require.NoError(t, err)
	require.Equal(t, "0", result)
}

func TestNumber_ToJSON_ParserError(t *testing.T) {
	defs := definitions.Get()
	n := &Number{}

	// Parser with insufficient data (only 4 bytes, needs 12)
	parser := serdes.NewBinaryParser([]byte{0, 0, 0, 0}, defs)
	_, err := n.ToJSON(parser, DecodeContext{})
	require.Error(t, err)
}

func TestNumber_RoundTrip_Values(t *testing.T) {
	// Test a variety of values for encode -> decode consistency
	values := []string{
		"1",
		"-1",
		"0",
		"100",
		"-100",
		"0.001",
		"-0.001",
		"1000000000000000000",
		"-1000000000000000000",
		"1.5",
		"-1.5",
		"999999999999999999",
		"1e10",
		"1e-10",
	}

	defs := definitions.Get()

	for _, v := range values {
		t.Run(fmt.Sprintf("RoundTrip_%s", v), func(t *testing.T) {
			n := &Number{}

			encoded, err := n.FromJSON(v)
			require.NoError(t, err)
			require.Len(t, encoded, 12)

			parser := serdes.NewBinaryParser(encoded, defs)
			result, err := n.ToJSON(parser, DecodeContext{})
			require.NoError(t, err)
			require.NotEmpty(t, result)
		})
	}
}

func TestParseNumber_Cmp(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{name: "zero equals negative zero", a: "0", b: "-0", want: 0},
		{name: "negative less than zero", a: "-0.001", b: "0", want: -1},
		{name: "positive greater than zero", a: "0.001", b: "0", want: 1},
		{name: "scientific equals decimal", a: "1.5e2", b: "150", want: 0},
		{name: "shrunk mantissa vs unshrunk smaller", a: "9500000000000000000", b: "2000000000000000000", want: 1},
		{name: "shrunk mantissa vs unshrunk larger", a: "9500000000000000000", b: "10000000000000000000", want: -1},
		{name: "max int64 less than smallest shrunk above it", a: "9223372036854775807", b: "9223372036854775810", want: -1},
		{name: "negative comparison reverses magnitude", a: "-99", b: "-20", want: -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pa, err := ParseNumber(tc.a)
			require.NoError(t, err)
			pb, err := ParseNumber(tc.b)
			require.NoError(t, err)
			require.Equal(t, tc.want, pa.Cmp(pb))
			require.Equal(t, -tc.want, pb.Cmp(pa))
		})
	}
}
