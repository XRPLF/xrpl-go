package types

import (
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/XRPLF/xrpl-go/binary-codec/types/testutil"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestCurrency_ToJSON(t *testing.T) {
	tests := []struct {
		name     string
		expected any
		err      error
		setup    func(t *testing.T) (*Currency, *testutil.MockBinaryParser)
	}{
		{
			name:     "pass - XRP currency",
			expected: "XRP",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return(XRPBytes, nil)
				return &Currency{}, mock
			},
		},
		{
			name:     "pass - 3 letter currency code",
			expected: "USD",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
					0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00,
				}, nil)
				return &Currency{}, mock
			},
		},
		{
			name:     "pass - lowercase 3 letter currency code",
			expected: "usd",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
					0x00, 0x00, 0x75, 0x73, 0x64, 0x00, 0x00, 0x00, 0x00, 0x00,
				}, nil)
				return &Currency{}, mock
			},
		},
		{
			name:     "pass - mixed-case xrP currency code",
			expected: "xrP",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
					0x00, 0x00, 0x78, 0x72, 0x50, 0x00, 0x00, 0x00, 0x00, 0x00,
				}, nil)
				return &Currency{}, mock
			},
		},
		{
			name:     "pass - hex currency code",
			expected: "0102030405060708090A0B0C0D0E0F1011121314",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a,
					0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10, 0x11, 0x12, 0x13, 0x14,
				}, nil)
				return &Currency{}, mock
			},
		},
		{
			name:     "pass - non-standard hex with USD in bytes 12..14",
			expected: "0100000000000000000000005553440000000000",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
					0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00,
				}, nil)
				return &Currency{}, mock
			},
		},
		{
			name:     "pass - standard-slot XRP stays uppercase hex",
			expected: "0000000000000000000000005852500000000000",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
					0x00, 0x00, 0x58, 0x52, 0x50, 0x00, 0x00, 0x00, 0x00, 0x00,
				}, nil)
				return &Currency{}, mock
			},
		},
		{
			name:     "pass - invalid standard-slot characters stay uppercase hex",
			expected: "00000000000000000000000041442F0000000000",
			err:      nil,
			setup: func(t *testing.T) (*Currency, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
					0x00, 0x00, 0x41, 0x44, 0x2f, 0x00, 0x00, 0x00, 0x00, 0x00,
				}, nil)
				return &Currency{}, mock
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			currency, parser := tc.setup(t)
			actual, err := currency.ToJSON(parser, DecodeContext{})

			if tc.err != nil {
				require.Error(t, err)
				require.Equal(t, tc.err, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}
		})
	}
}

func TestCurrency_ToJSON_IgnoresLength(t *testing.T) {
	payload := []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x11,
	}
	parser := serdes.NewBinaryParser(payload, definitions.Get())
	actual, err := (&Currency{}).ToJSON(parser, DecodeContext{Length: new(1)})
	require.NoError(t, err)
	require.Equal(t, "USD", actual)
	next, err := parser.ReadByte()
	require.NoError(t, err)
	require.Equal(t, byte(0x11), next)
}

func TestCurrency_FromJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected []byte
		err      error
	}{
		{
			name:  "pass - XRP currency",
			input: "XRP",
			expected: []byte{
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
			},
			err: nil,
		},
		{
			name:  "pass - 3 letter currency code",
			input: "USD",
			expected: []byte{
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x55, 0x53, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00,
			},
			err: nil,
		},
		{
			name:  "pass - hex currency code",
			input: "0102030405060708090A0B0C0D0E0F1011121314",
			expected: []byte{
				0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a,
				0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10, 0x11, 0x12, 0x13, 0x14,
			},
			err: nil,
		},
		{
			name:  "pass - raw 160-bit hex with non-ISO bytes in standard slot",
			input: "00000000000000000000000041442F0000000000",
			expected: []byte{
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x41, 0x44, 0x2f, 0x00, 0x00, 0x00, 0x00, 0x00,
			},
			err: nil,
		},
		{
			name:     "fail - invalid currency",
			input:    123,
			expected: nil,
			err:      ErrInvalidCurrency,
		},
		{
			name:     "fail - invalid 3-char currency character",
			input:    "AD/",
			expected: nil,
			err:      ErrInvalidCurrency,
		},
		{
			name:     "fail - 0x-prefixed hex currency rejected",
			input:    "0x0102030405060708090A0B0C0D0E0F1011121314",
			expected: nil,
			err:      ErrInvalidCurrency,
		},
		{
			name:     "fail - invalid hex length",
			input:    "0102",
			expected: nil,
			err:      ErrInvalidCurrency,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			currency := &Currency{}
			actual, err := currency.FromJSON(tc.input)

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}
		})
	}
}
