package types

import (
	"errors"
	"testing"

	addresscodec "github.com/Peersyst/xrpl-go/address-codec"
	"github.com/Peersyst/xrpl-go/binary-codec/types/testutil"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestAccountID_FromJson(t *testing.T) {
	tt := []struct {
		name        string
		input       any
		expected    []byte
		expectedErr error
	}{
		{
			name:  "Valid AccountID",
			input: "r3e7qTG44Mg8pHXgxPtyRx286Re5Urtx2p",
			expected: []byte{
				83, 223, 129, 195, 127, 70,
				21, 146, 66, 247, 202, 145,
				99, 224, 159, 4, 64, 41,
				204, 18,
			},
			expectedErr: nil,
		},
		{
			name:        "Invalid AccountID",
			input:       "r3e7qTG44Mg8pHXgxPtyRx286Re5Urtx2p2",
			expected:    nil,
			expectedErr: addresscodec.ErrInvalidClassicAddress,
		},
		{
			name:  "Valid AccountID with XAddress",
			input: "XVYRdEocC28DRx94ZFGP3qNJ1D5Ln7ecXFMd3vREB5Pesju", // rLJ9FwQ3opJZBMsTjhqhHrbhRNALqAQJ5U
			expected: []byte{
				211, 168, 209, 109, 176,
				55, 12, 60, 93, 57, 103,
				89, 62, 51, 191, 128,
				222, 149, 106, 66,
			},
			expectedErr: nil,
		},
		{
			name:        "AccountID with tagged XAddress is rejected",
			input:       "XVYRdEocC28DRx94ZFGP3qNJ1D5Ln7kXKTG5X57UCKzEwYx", // rLJ9FwQ3opJZBMsTjhqhHrbhRNALqAQJ5U:12345
			expected:    nil,
			expectedErr: ErrAccountIDTagNotAllowed,
		},
		{
			name:        "Invalid AccountID with invalid XAddress",
			input:       "XVYRdEocC28DRx94ZFGP3qNJ1D5Ln7ecXFMd3vREB5PesjuA",
			expected:    nil,
			expectedErr: addresscodec.ErrChecksum,
		},
		{
			name:        "Invalid XRPL address",
			input:       "abcde",
			expected:    nil,
			expectedErr: addresscodec.ErrInvalidAddressFormat,
		},
		{
			name:        "Invalid input type",
			input:       1, // should be a string
			expected:    nil,
			expectedErr: ErrAccountIDNotString,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			accountID := &AccountID{}
			actual, err := accountID.FromJSON(tc.input, EncodeContext{})
			require.Equal(t, tc.expected, actual)
			require.ErrorIs(t, err, tc.expectedErr)
		})
	}
}

func TestAccountID_ToJson(t *testing.T) {
	tt := []struct {
		name     string
		input    []byte
		expected string
		ctx      DecodeContext
		err      error
		setup    func(t *testing.T) (*AccountID, *testutil.MockBinaryParser)
	}{
		{
			name: "Valid AccountID",
			input: []byte{
				83, 223, 129, 195, 127, 70,
				21, 146, 66, 247, 202, 145,
				99, 224, 159, 4, 64, 41,
				204, 18,
			},
			expected: "r3e7qTG44Mg8pHXgxPtyRx286Re5Urtx2p",
			ctx:      DecodeContext{Length: new(20)},
			err:      nil,
			setup: func(t *testing.T) (*AccountID, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{
					83, 223, 129, 195, 127, 70,
					21, 146, 66, 247, 202, 145,
					99, 224, 159, 4, 64, 41,
					204, 18,
				}, nil)
				return &AccountID{}, mock
			},
		},
		{
			name:     "Empty AccountID",
			ctx:      DecodeContext{Length: new(0)},
			expected: "",
			setup: func(t *testing.T) (*AccountID, *testutil.MockBinaryParser) {
				return &AccountID{}, testutil.NewMockBinaryParser(gomock.NewController(t))
			},
		},
		{
			name:     "No length prefix",
			input:    []byte{},
			expected: "",
			err:      ErrNoLengthPrefix,
			setup: func(t *testing.T) (*AccountID, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				return &AccountID{}, mock
			},
		},
		{
			name: "ReadBytes error",
			input: []byte{
				83, 223, 129, 195, 127, 70,
				21, 146, 66, 247, 202, 145,
				99, 224, 159, 4, 64, 41,
				204, 18,
			},
			expected: "",
			ctx:      DecodeContext{Length: new(20)},
			err:      errors.New("errReadBytes"),
			setup: func(t *testing.T) (*AccountID, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mock := testutil.NewMockBinaryParser(ctrl)
				mock.EXPECT().ReadBytes(20).Return([]byte{}, errors.New("errReadBytes"))
				return &AccountID{}, mock
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			accountID, parser := tc.setup(t)
			actual, err := accountID.ToJSON(parser, tc.ctx)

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
