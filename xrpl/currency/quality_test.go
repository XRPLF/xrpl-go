package currency

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecimalToTransferRate(t *testing.T) {
	tt := []struct {
		name        string
		decimal     string
		expected    uint32
		expectedErr error
	}{
		{
			name:     "pass - 0 returns 0",
			decimal:  "0",
			expected: 0,
		},
		{
			name:     "pass - 0.00 returns 0",
			decimal:  "0.00",
			expected: 0,
		},
		{
			name:     "pass - .01 converts to 1010000000",
			decimal:  ".01",
			expected: 1010000000,
		},
		{
			name:     "pass - 0.005 converts to 1005000000",
			decimal:  "0.005",
			expected: 1005000000,
		},
		{
			name:     "pass - 1.00 converts to 2000000000",
			decimal:  "1.00",
			expected: 2000000000,
		},
		{
			name:     "pass - smallest non-zero step 0.000000001",
			decimal:  "0.000000001",
			expected: 1000000001,
		},
		{
			name:        "fail - negative decimal",
			decimal:     "-.01",
			expectedErr: ErrTransferRateOutOfRange,
		},
		{
			name:        "fail - greater than 1.00",
			decimal:     "1.01",
			expectedErr: ErrTransferRateOutOfRange,
		},
		{
			name:        "fail - exceeds maximum precision",
			decimal:     ".000000000000000011221",
			expectedErr: ErrTransferRateExceedsPrecision,
		},
		{
			name:        "fail - gibberish",
			decimal:     "3dsadflk%",
			expectedErr: ErrInvalidDecimalValue,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecimalToTransferRate(tc.decimal)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Zero(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, got)
		})
	}
}

func TestPercentToTransferRate(t *testing.T) {
	tt := []struct {
		name        string
		percent     string
		expected    uint32
		expectedErr error
	}{
		{
			name:     "pass - 0% returns 0",
			percent:  "0%",
			expected: 0,
		},
		{
			name:     "pass - 1% converts to 1010000000",
			percent:  "1%",
			expected: 1010000000,
		},
		{
			name:     "pass - 100% converts to 2000000000",
			percent:  "100%",
			expected: 2000000000,
		},
		{
			name:        "fail - negative percent",
			percent:     "-1%",
			expectedErr: ErrTransferRateOutOfRange,
		},
		{
			name:        "fail - greater than 100%",
			percent:     "101%",
			expectedErr: ErrTransferRateOutOfRange,
		},
		{
			name:        "fail - exceeds maximum precision",
			percent:     ".0000000000000011221%",
			expectedErr: ErrTransferRateExceedsPrecision,
		},
		{
			name:        "fail - missing % suffix",
			percent:     "1",
			expectedErr: ErrInvalidPercentValue,
		},
		{
			name:        "fail - multiple % signs",
			percent:     "1%%",
			expectedErr: ErrInvalidPercentValue,
		},
		{
			name:        "fail - gibberish",
			percent:     "3dsadflk%",
			expectedErr: ErrInvalidDecimalValue,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PercentToTransferRate(tc.percent)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Zero(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, got)
		})
	}
}

func TestTransferRateToDecimal(t *testing.T) {
	tt := []struct {
		name        string
		rate        uint32
		expected    string
		expectedErr error
	}{
		{
			name:     "pass - 0 returns 0",
			rate:     0,
			expected: "0",
		},
		{
			name:     "pass - 1000000000 returns 0",
			rate:     1000000000,
			expected: "0",
		},
		{
			name:     "pass - 1010000000 returns 0.01",
			rate:     1010000000,
			expected: "0.01",
		},
		{
			name:     "pass - 1000000001 returns 0.000000001",
			rate:     1000000001,
			expected: "0.000000001",
		},
		{
			name:     "pass - 2000000000 returns 1",
			rate:     2000000000,
			expected: "1",
		},
		{
			name:        "fail - below one billion",
			rate:        999999999,
			expectedErr: ErrNegativeTransferRate,
		},
		{
			name:     "pass - historical rate above two billion",
			rate:     2000000001,
			expected: "1.000000001",
		},
		{
			name:     "pass - max uint32",
			rate:     math.MaxUint32,
			expected: "3.294967295",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TransferRateToDecimal(tc.rate)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, got)
		})
	}
}

func TestDecimalToQuality(t *testing.T) {
	tt := []struct {
		name        string
		decimal     string
		expected    uint32
		expectedErr error
	}{
		{
			name:     "pass - 1.01 converts to 1010000000",
			decimal:  "1.01",
			expected: 1010000000,
		},
		{
			name:     "pass - .99 converts to 990000000",
			decimal:  ".99",
			expected: 990000000,
		},
		{
			name:     "pass - 1.00 converts to 0",
			decimal:  "1.00",
			expected: 0,
		},
		{
			name:        "fail - zero quality cannot be represented",
			decimal:     "0",
			expectedErr: ErrZeroQuality,
		},
		{
			name:        "fail - negative quality",
			decimal:     "-0.5",
			expectedErr: ErrNegativeQuality,
		},
		{
			name:        "fail - exceeds maximum precision",
			decimal:     ".000000000000000011221",
			expectedErr: ErrQualityExceedsPrecision,
		},
		{
			name:        "fail - exceeds uint32 billionths",
			decimal:     "5",
			expectedErr: ErrQualityOutOfRange,
		},
		{
			name:        "fail - out of range checked before precision",
			decimal:     "5.0000000001",
			expectedErr: ErrQualityOutOfRange,
		},
		{
			name:        "fail - gibberish",
			decimal:     "3dsadflk%",
			expectedErr: ErrInvalidDecimalValue,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecimalToQuality(tc.decimal)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Zero(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, got)
		})
	}
}

func TestPercentToQuality(t *testing.T) {
	tt := []struct {
		name        string
		percent     string
		expected    uint32
		expectedErr error
	}{
		{
			name:     "pass - 101% converts to 1010000000",
			percent:  "101%",
			expected: 1010000000,
		},
		{
			name:     "pass - 99% converts to 990000000",
			percent:  "99%",
			expected: 990000000,
		},
		{
			name:     "pass - 100% converts to 0",
			percent:  "100%",
			expected: 0,
		},
		{
			name:        "fail - exceeds maximum precision",
			percent:     ".0000000000000011221%",
			expectedErr: ErrQualityExceedsPrecision,
		},
		{
			name:        "fail - gibberish",
			percent:     "3dsadflk%",
			expectedErr: ErrInvalidDecimalValue,
		},
		{
			name:        "fail - missing percent sign",
			percent:     "99",
			expectedErr: ErrInvalidPercentValue,
		},
		{
			name:        "fail - zero percent cannot be represented",
			percent:     "0%",
			expectedErr: ErrZeroQuality,
		},
		{
			name:        "fail - negative percent",
			percent:     "-5%",
			expectedErr: ErrNegativeQuality,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PercentToQuality(tc.percent)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Zero(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, got)
		})
	}
}

func TestQualityToDecimal(t *testing.T) {
	tt := []struct {
		name     string
		quality  uint32
		expected string
	}{
		{
			name:     "pass - 0 returns 1",
			quality:  0,
			expected: "1",
		},
		{
			name:     "pass - 1010000000 returns 1.01",
			quality:  1010000000,
			expected: "1.01",
		},
		{
			name:     "pass - 990000000 returns 0.99",
			quality:  990000000,
			expected: "0.99",
		},
		{
			name:     "pass - 1 returns 0.000000001",
			quality:  1,
			expected: "0.000000001",
		},
		{
			name:     "pass - max uint32 returns 4.294967295",
			quality:  math.MaxUint32,
			expected: "4.294967295",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, QualityToDecimal(tc.quality))
		})
	}
}
