package types

import (
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/binary-codec/types/testutil"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestPathSet_FromJson(t *testing.T) {
	testcases := []struct {
		name       string
		input      any
		output     []byte
		err        error
		innerCheck func(t *testing.T, err error)
	}{
		{
			name:  "fail - input is not []any",
			input: "not a path set",
			err:   ErrInvalidPathSet,
		},
		{
			name:  "fail - empty paths",
			input: []any{},
			err:   ErrInvalidPathSet,
		},
		{
			name: "fail - path is not []any",
			input: []any{
				map[string]any{},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - empty path",
			input: []any{
				[]any{},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - step is not a map",
			input: []any{
				[]any{"not a map"},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - step has no account/currency/issuer keys",
			input: []any{
				[]any{
					map[string]any{},
				},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - account is not a string",
			input: []any{
				[]any{
					map[string]any{"account": 123},
				},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - currency is not a string",
			input: []any{
				[]any{
					map[string]any{"currency": 123},
				},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - issuer is not a string",
			input: []any{
				[]any{
					map[string]any{"issuer": 123},
				},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - invalid account decode",
			input: []any{
				[]any{
					map[string]any{"account": "not-a-valid-address"},
				},
			},
			err: ErrInvalidPathSet,
			innerCheck: func(t *testing.T, err error) {
				require.ErrorIs(t, err, addresscodec.ErrInvalidClassicAddress)
			},
		},
		{
			name: "fail - invalid currency decode",
			input: []any{
				[]any{
					map[string]any{"currency": "ZZ"},
				},
			},
			err: ErrInvalidPathSet,
			innerCheck: func(t *testing.T, err error) {
				var codeErr *InvalidCodeError
				require.ErrorAs(t, err, &codeErr)
			},
		},
		{
			name: "fail - invalid issuer decode",
			input: []any{
				[]any{
					map[string]any{"issuer": "not-a-valid-issuer"},
				},
			},
			err: ErrInvalidPathSet,
			innerCheck: func(t *testing.T, err error) {
				require.ErrorIs(t, err, addresscodec.ErrInvalidClassicAddress)
			},
		},
		{
			name: "fail - mpt_issuance_id is not a string",
			input: []any{
				[]any{
					map[string]any{"mpt_issuance_id": 123},
				},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - invalid mpt_issuance_id length",
			input: []any{
				[]any{
					map[string]any{"mpt_issuance_id": "00000001"},
				},
			},
			err: ErrInvalidPathSet,
			innerCheck: func(t *testing.T, err error) {
				var lenErr *ErrInvalidHashLength
				require.ErrorAs(t, err, &lenErr)
				require.Equal(t, MPTIssuanceIDByteLength, lenErr.Expected)
			},
		},
		{
			name: "fail - invalid mpt_issuance_id hex",
			input: []any{
				[]any{
					map[string]any{"mpt_issuance_id": "ZZZZ0001B5F762798A53D543A014CAF8B297CFF8F2F937E8"},
				},
			},
			err: ErrInvalidPathSet,
			innerCheck: func(t *testing.T, err error) {
				var hexErr *ErrInvalidHexString
				require.ErrorAs(t, err, &hexErr)
			},
		},
		{
			name: "fail - currency and mpt_issuance_id are mutually exclusive",
			input: []any{
				[]any{
					map[string]any{
						"currency":        "USD",
						"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					},
				},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - MPT path hop issuer mismatch",
			input: []any{
				[]any{
					map[string]any{
						"mpt_issuance_id": "00000001" + strings.Repeat("AA", 20),
						"issuer":          "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
					},
				},
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "pass - valid MPT path hop only",
			input: []any{
				[]any{
					map[string]any{
						"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					},
				},
			},
			output: []byte{
				0x40,
				0x00, 0x00, 0x00, 0x01, 0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8,
				0x00,
			},
		},
		{
			name: "pass - valid MPT path hop with matching issuer",
			input: []any{
				[]any{
					map[string]any{
						"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
						"issuer":          "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
					},
				},
			},
			output: []byte{
				0x60,
				0x00, 0x00, 0x00, 0x01, 0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8,
				0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8,
				0x00,
			},
		},
		{
			name: "pass - valid account + MPT + matching issuer wire byte order",
			input: []any{
				[]any{
					map[string]any{
						"account":         "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
						"issuer":          "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
					},
				},
			},
			output: []byte{
				0x61,
				0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82,
				0x00, 0x00, 0x00, 0x01, 0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8,
				0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8,
				0x00,
			},
		},
		{
			name: "pass - valid path set",
			input: []any{
				[]any{
					map[string]any{
						"account":  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
						"currency": "USD",
						"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
					},
				},
			},
			output: []byte{0x31, 0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8, 0x0},
			err:    nil,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			pathset := PathSet{}
			act, err := pathset.FromJSON(tc.input)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				if tc.innerCheck != nil {
					tc.innerCheck(t, err)
				}
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.output, act)
		})
	}
}

func TestPathSet_ToJson(t *testing.T) {
	testcases := []struct {
		name     string
		malleate func(t *testing.T) interfaces.BinaryParser
		output   any
		err      error
	}{
		{
			name: "fail - binary parser peek",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				parser := testutil.NewMockBinaryParser(gomock.NewController(t))
				parser.EXPECT().HasMore().Return(true)
				parser.EXPECT().Peek().Return(uint8(0), errors.New("peek error"))
				return parser
			},
			err: errors.New("peek error"),
		},
		{
			name: "fail - binary parser read byte",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				parser := testutil.NewMockBinaryParser(gomock.NewController(t))
				parser.EXPECT().HasMore().Return(true)
				parser.EXPECT().Peek().Return(uint8(typeAccount), nil)
				parser.EXPECT().ReadByte().Return(uint8(0), errors.New("read byte error"))
				return parser
			},
			err: errors.New("read byte error"),
		},
		{
			name: "fail - empty input",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{}, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "pass - valid MPT path hop",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				raw, err := hex.DecodeString("4000000001B5F762798A53D543A014CAF8B297CFF8F2F937E800")
				require.NoError(t, err)
				return serdes.NewBinaryParser(raw, definitions.Get())
			},
			output: []any{
				[]any{
					map[string]any{
						"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
						"type":            64,
						"type_hex":        "0000000000000040",
					},
				},
			},
		},
		{
			name: "pass - valid MPT path hop with issuer",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				raw, err := hex.DecodeString("6000000001B5F762798A53D543A014CAF8B297CFF8F2F937E8B5F762798A53D543A014CAF8B297CFF8F2F937E800")
				require.NoError(t, err)
				return serdes.NewBinaryParser(raw, definitions.Get())
			},
			output: []any{
				[]any{
					map[string]any{
						"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
						"issuer":          "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
						"type":            96,
						"type_hex":        "0000000000000060",
					},
				},
			},
		},
		{
			name: "fail - unknown path hop type bit 0x80",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x80, 0x00}, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - unknown path hop type bit 0x02",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x02, 0x00}, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - both currency and MPT bits (0x50)",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				raw := append([]byte{0x50}, make([]byte, 44)...)
				return serdes.NewBinaryParser(raw, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - empty hop type byte after path separator",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				hop := "01B5F762798A53D543A014CAF8B297CFF8F2F937E8"
				raw, err := hex.DecodeString(hop + "FF00" + hop + "00")
				require.NoError(t, err)
				return serdes.NewBinaryParser(raw, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - leading pathset end byte 0x00",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x00}, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - trailing path separator with no following path",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				raw, err := hex.DecodeString("01B5F762798A53D543A014CAF8B297CFF8F2F937E8FF")
				require.NoError(t, err)
				return serdes.NewBinaryParser(raw, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - missing 0x00 terminator after MPT hop",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				raw, err := hex.DecodeString("4000000001B5F762798A53D543A014CAF8B297CFF8F2F937E8")
				require.NoError(t, err)
				return serdes.NewBinaryParser(raw, definitions.Get())
			},
			err: ErrInvalidPathSet,
		},
		{
			name: "fail - truncated MPT issuance ID",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				raw, err := hex.DecodeString("4000000001B5F762798A53D543A014CAF8B297CFF8")
				require.NoError(t, err)
				return serdes.NewBinaryParser(raw, definitions.Get())
			},
			err: serdes.ErrParserOutOfBound,
		},
		{
			name: "pass - valid path set",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x31, 0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0xb5, 0xf7, 0x62, 0x79, 0x8a, 0x53, 0xd5, 0x43, 0xa0, 0x14, 0xca, 0xf8, 0xb2, 0x97, 0xcf, 0xf8, 0xf2, 0xf9, 0x37, 0xe8, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0}, definitions.Get())
			},
			output: []any{
				[]any{
					map[string]any{
						"account":  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
						"currency": "USD",
						"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
						"type":     49, // 0x31 = TYPE_ACCOUNT (0x01) | TYPE_CURRENCY (0x10) | TYPE_ISSUER (0x20)
						"type_hex": "0000000000000031",
					},
				},
			},
			err: nil,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			pathset := PathSet{}
			act, err := pathset.ToJSON(tc.malleate(t), DecodeContext{})
			if tc.err != nil {
				require.Error(t, err)
				if !errors.Is(err, tc.err) {
					require.Equal(t, tc.err, err)
				}
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.output, act)
		})
	}
}

func TestPathSet_FromJsonToJsonRoundTrip(t *testing.T) {
	pathset := PathSet{}
	input := []any{
		[]any{
			map[string]any{
				"account":  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"currency": "USD",
				"issuer":   "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
			},
			map[string]any{
				"currency": "EUR",
				"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
			},
		},
		[]any{
			map[string]any{
				"account": "r3e7qTG44Mg8pHXgxPtyRx286Re5Urtx2p",
			},
		},
	}

	encoded, err := pathset.FromJSON(input)
	require.NoError(t, err)

	decoded, err := pathset.ToJSON(serdes.NewBinaryParser(encoded, definitions.Get()), DecodeContext{})
	require.NoError(t, err)

	expected := []any{
		[]any{
			map[string]any{
				"account":  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"currency": "USD",
				"issuer":   "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
				"type":     49, // typeAccount | typeCurrency | typeIssuer
				"type_hex": "0000000000000031",
			},
			map[string]any{
				"currency": "EUR",
				"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
				"type":     48, // typeCurrency | typeIssuer
				"type_hex": "0000000000000030",
			},
		},
		[]any{
			map[string]any{
				"account":  "r3e7qTG44Mg8pHXgxPtyRx286Re5Urtx2p",
				"type":     1, // typeAccount
				"type_hex": "0000000000000001",
			},
		},
	}
	require.Equal(t, expected, decoded)
}

func TestIsPathStep(t *testing.T) {
	tt := []struct {
		description string
		input       map[string]any
		expected    bool
	}{
		{
			description: "represents valid path step",
			input: map[string]any{
				"account":  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"currency": "USD",
				"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			},
			expected: true,
		},
		{
			description: "represents valid path step",
			input: map[string]any{
				"account":  "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"currency": "USD",
			},
			expected: true,
		},
		{
			description: "represents valid MPT path step",
			input: map[string]any{
				"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
			},
			expected: true,
		},
		{
			description: "represents invalid path step",
			input:       map[string]any{},
			expected:    false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			require.Equal(t, tc.expected, isPathStep(tc.input))
		})
	}
}

func TestNewPathStep(t *testing.T) {
	tt := []struct {
		description string
		input       map[string]any
		expected    []byte
	}{
		{
			description: "created valid path step",
			input: map[string]any{
				"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
				"currency": "USD",
				"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
			},
			expected: []byte{0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d},
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			actual, err := newPathStep(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.expected, actual)
		})
	}

	t.Run("fail - empty path step", func(t *testing.T) {
		_, err := newPathStep(map[string]any{})
		require.ErrorIs(t, err, ErrInvalidPathSet)
	})
}

func TestNewPath(t *testing.T) {
	tt := []struct {
		description string
		input       []map[string]any
		expected    []byte
	}{
		{
			description: "created valid path",
			input: []map[string]any{
				{
					"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
					"currency": "USD",
					"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
				},
				{
					"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
					"currency": "USD",
					"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
				},
			},
			expected: []byte{0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d, 0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d},
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			actual, err := newPath(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestNewPathSet(t *testing.T) {
	tt := []struct {
		description string
		input       [][]map[string]any
		expected    []byte
	}{
		{
			description: "created valid path set with multiple paths",
			input: [][]map[string]any{
				{
					{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
					{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
				},
				{
					{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
					{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
				},
				{
					{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
					{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
				},
			},
			expected: []byte{0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d, 0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d, 0xff, 0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d, 0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d, 0xff, 0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d, 0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d, 0x0},
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			actual, err := newPathSet(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestParsePathStep(t *testing.T) {
	tt := []struct {
		name        string
		malleate    func(t *testing.T) interfaces.BinaryParser
		expected    map[string]any
		expectedErr error
	}{
		{
			name: "fail - invalid path step",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				parser := testutil.NewMockBinaryParser(gomock.NewController(t))
				parser.EXPECT().ReadByte().Return(uint8(0), errors.New("read byte error"))
				return parser
			},
			expected:    nil,
			expectedErr: errors.New("read byte error"),
		},
		{
			name: "pass - successfully parse path step",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d}, definitions.Get())
			},
			expected: map[string]any{
				"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
				"currency": "USD",
				"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
				"type":     49,
				"type_hex": "0000000000000031",
			},
			expectedErr: nil,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.malleate(t)
			got, err := parsePathStep(p)
			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, got)
			}
		})
	}
}

func TestParsePath(t *testing.T) {
	tt := []struct {
		name        string
		malleate    func(t *testing.T) interfaces.BinaryParser
		expected    []any
		expectedErr error
	}{
		{
			name: "fail - binary parser peek error",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				parser := testutil.NewMockBinaryParser(gomock.NewController(t))
				parser.EXPECT().HasMore().Return(true)
				parser.EXPECT().Peek().Return(uint8(0), errors.New("peek error"))
				return parser
			},
			expected:    nil,
			expectedErr: errors.New("peek error"),
		},
		{
			name: "fail - binary parser read byte error",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				parser := testutil.NewMockBinaryParser(gomock.NewController(t))
				parser.EXPECT().HasMore().Return(true)
				parser.EXPECT().Peek().Return(uint8(typeAccount), nil)
				parser.EXPECT().ReadByte().Return(uint8(0), errors.New("read byte error"))
				return parser
			},
			expected:    nil,
			expectedErr: errors.New("read byte error"),
		},
		{
			name: "fail - empty path before separator",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{pathSeparatorByte}, definitions.Get())
			},
			expected:    nil,
			expectedErr: ErrInvalidPathSet,
		},
		{
			name: "pass - successfully parse path",
			malleate: func(t *testing.T) interfaces.BinaryParser {
				return serdes.NewBinaryParser([]byte{0x31, 0x88, 0xa5, 0xa5, 0x7c, 0x82, 0x9f, 0x40, 0xf2, 0x5e, 0xa8, 0x33, 0x85, 0xbb, 0xde, 0x6c, 0x3d, 0x8b, 0x4c, 0xa0, 0x82, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x55, 0x53, 0x44, 0x0, 0x0, 0x0, 0x0, 0x0, 0x52, 0xc7, 0xf0, 0x1a, 0xd1, 0x3b, 0x3c, 0xa9, 0xc1, 0xd1, 0x33, 0xfa, 0x8f, 0x34, 0x82, 0xd2, 0xef, 0x8, 0xfa, 0x7d}, definitions.Get())
			},
			expected: []any{
				map[string]any{
					"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
					"currency": "USD",
					"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					"type":     49,
					"type_hex": "0000000000000031",
				},
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.malleate(t)
			got, err := parsePath(p)
			if tc.expectedErr != nil {
				require.Error(t, err)
				if !errors.Is(err, tc.expectedErr) {
					require.Equal(t, tc.expectedErr, err)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, got)
			}
		})
	}
}
