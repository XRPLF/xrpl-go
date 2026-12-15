package types

import (
	"errors"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/types/testutil"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

var (
	_ SerializedType = Hash128{}
	_ SerializedType = (*Hash128)(nil)
)

func TestNewHash128(t *testing.T) {
	hash := NewHash128()
	require.Equal(t, 16, hash.getLength())
}

func TestHash128_FromJSON(t *testing.T) {
	tt := []struct {
		name        string
		json        any
		expected    []byte
		expectedErr error
	}{
		{
			name:     "Valid 128-bit hash",
			json:     "73734B611DDA23D3F5F62E20A173B78A",
			expected: []byte{0x73, 0x73, 0x4b, 0x61, 0x1d, 0xda, 0x23, 0xd3, 0xf5, 0xf6, 0x2e, 0x20, 0xa1, 0x73, 0xb7, 0x8a},
		},
		{
			name:     "Empty string encodes as 16 zero bytes",
			json:     "",
			expected: make([]byte, 16),
		},
		{
			name:     "All-zero 32-char hex encodes as 16 zero bytes",
			json:     "00000000000000000000000000000000",
			expected: make([]byte, 16),
		},
		{
			name:        "Invalid hash length",
			json:        "73734B611DDA23D3F5F62E20A173",
			expectedErr: &ErrInvalidHashLength{Expected: 16},
		},
		{
			name:        "Invalid hash type",
			json:        123,
			expectedErr: &ErrInvalidHashType{},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := NewHash128().FromJSON(tc.json)
			require.Equal(t, tc.expected, actual)
			if tc.expectedErr != nil {
				require.EqualError(t, err, tc.expectedErr.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestHash128_ToJSON(t *testing.T) {
	errReadBytes := errors.New("errReadBytes")

	tt := []struct {
		name        string
		bytes       []byte
		readErr     error
		expected    any
		expectedErr error
	}{
		{
			name:     "Non-zero 128-bit hash decodes to uppercase hex",
			bytes:    []byte{0x73, 0x73, 0x4b, 0x61, 0x1d, 0xda, 0x23, 0xd3, 0xf5, 0xf6, 0x2e, 0x20, 0xa1, 0x73, 0xb7, 0x8a},
			expected: "73734B611DDA23D3F5F62E20A173B78A",
		},
		{
			name:     "All-zero 128-bit hash decodes to empty string",
			bytes:    make([]byte, 16),
			expected: "",
		},
		{
			name:        "ReadBytes error propagates",
			readErr:     errReadBytes,
			expectedErr: errReadBytes,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mock := testutil.NewMockBinaryParser(ctrl)
			mock.EXPECT().ReadBytes(16).Return(tc.bytes, tc.readErr)

			actual, err := NewHash128().ToJSON(mock, DecodeContext{})
			require.Equal(t, tc.expected, actual)
			require.ErrorIs(t, err, tc.expectedErr)
		})
	}
}
