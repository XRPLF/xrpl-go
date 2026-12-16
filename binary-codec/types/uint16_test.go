package types

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/types/testutil"
	"github.com/golang/mock/gomock"
)

func TestUint16_FromJson(t *testing.T) {
	t.Parallel()
	type namedString string

	tt := []struct {
		name        string
		input       any
		expected    []byte
		expectedErr error
	}{
		{
			name:        "fail - plain string rejected without field context",
			input:       "Payment",
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
		{
			name:        "fail - named string rejected without field context",
			input:       namedString("Payment"),
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
		{
			name:        "fail - arbitrary string rejected",
			input:       "invalid",
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
		{
			name:        "fail - negative integer",
			input:       -1,
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
		{
			name:        "fail - overflow uint16",
			input:       65536,
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
		{
			name:        "pass - valid uint16 from int",
			input:       1,
			expected:    []byte{0, 1},
			expectedErr: nil,
		},
		{
			name:        "pass - valid uint16 from int (2)",
			input:       100,
			expected:    []byte{0, 100},
			expectedErr: nil,
		},
		{
			name:        "pass - valid uint16 from int (3)",
			input:       255,
			expected:    []byte{0, 255},
			expectedErr: nil,
		},
		{
			name:        "pass - valid uint16 max from json.Number",
			input:       json.Number("65535"),
			expected:    []byte{0xff, 0xff},
			expectedErr: nil,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			class := &UInt16{}
			actual, err := class.FromJSON(tc.input)
			if !errors.Is(err, tc.expectedErr) {
				t.Errorf("Expected error %v, got %v", tc.expectedErr, err)
			}
			if !bytes.Equal(actual, tc.expected) {
				t.Errorf("Expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestUint16_FromJSONForField(t *testing.T) {
	t.Parallel()
	type namedString string

	tt := []struct {
		name        string
		fieldName   string
		input       any
		expected    []byte
		expectedErr error
	}{
		{
			name:        "pass - TransactionType named string",
			fieldName:   "TransactionType",
			input:       namedString("Payment"),
			expected:    []byte{0, 0},
			expectedErr: nil,
		},
		{
			name:        "pass - TransactionType int32 code",
			fieldName:   "TransactionType",
			input:       int32(0),
			expected:    []byte{0, 0},
			expectedErr: nil,
		},
		{
			name:        "pass - TransactionType float64 code",
			fieldName:   "TransactionType",
			input:       float64(19),
			expected:    []byte{0, 19},
			expectedErr: nil,
		},
		{
			name:        "pass - TransactionType json.Number code",
			fieldName:   "TransactionType",
			input:       json.Number("0"),
			expected:    []byte{0, 0},
			expectedErr: nil,
		},
		{
			name:        "pass - TransactionType shared name DepositPreauth",
			fieldName:   "TransactionType",
			input:       "DepositPreauth",
			expected:    []byte{0, 19},
			expectedErr: nil,
		},
		{
			name:      "fail - TransactionType rejects ledger entry name",
			fieldName: "TransactionType",
			input:     "AccountRoot",
			expected:  nil,
			expectedErr: &definitions.NotFoundError{
				Instance: "TransactionTypeName",
				Input:    "AccountRoot",
			},
		},
		{
			name:      "fail - TransactionType Invalid sentinel name",
			fieldName: "TransactionType",
			input:     "Invalid",
			expected:  nil,
			expectedErr: &definitions.NotFoundError{
				Instance: "TransactionTypeName",
				Input:    "Invalid",
			},
		},
		{
			name:      "fail - TransactionType unknown numeric code",
			fieldName: "TransactionType",
			input:     42,
			expected:  nil,
			expectedErr: &definitions.NotFoundErrorInt{
				Instance: "TransactionTypeCode",
				Input:    42,
			},
		},
		{
			name:        "fail - TransactionType negative numeric code",
			fieldName:   "TransactionType",
			input:       -1,
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
		{
			name:        "fail - TransactionType out-of-range numeric code",
			fieldName:   "TransactionType",
			input:       65536,
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
		{
			name:        "pass - LedgerEntryType shared name DepositPreauth",
			fieldName:   "LedgerEntryType",
			input:       "DepositPreauth",
			expected:    []byte{0, 112},
			expectedErr: nil,
		},
		{
			name:        "pass - LedgerEntryType json.Number code",
			fieldName:   "LedgerEntryType",
			input:       json.Number("114"),
			expected:    []byte{0, 114},
			expectedErr: nil,
		},
		{
			name:      "fail - LedgerEntryType rejects transaction type name",
			fieldName: "LedgerEntryType",
			input:     "Payment",
			expected:  nil,
			expectedErr: &definitions.NotFoundError{
				Instance: "LedgerEntryTypeName",
				Input:    "Payment",
			},
		},
		{
			name:      "fail - LedgerEntryType Invalid sentinel name",
			fieldName: "LedgerEntryType",
			input:     "Invalid",
			expected:  nil,
			expectedErr: &definitions.NotFoundError{
				Instance: "LedgerEntryTypeName",
				Input:    "Invalid",
			},
		},
		{
			name:      "fail - LedgerEntryType unknown numeric code",
			fieldName: "LedgerEntryType",
			input:     105,
			expected:  nil,
			expectedErr: &definitions.NotFoundErrorInt{
				Instance: "LedgerEntryTypeCode",
				Input:    105,
			},
		},
		{
			name:        "pass - TransferFee accepts int32",
			fieldName:   "TransferFee",
			input:       int32(42),
			expected:    []byte{0, 42},
			expectedErr: nil,
		},
		{
			name:        "pass - TransferFee accepts json.Number",
			fieldName:   "TransferFee",
			input:       json.Number("42"),
			expected:    []byte{0, 42},
			expectedErr: nil,
		},
		{
			name:        "fail - TransferFee rejects string enum name",
			fieldName:   "TransferFee",
			input:       "Payment",
			expected:    nil,
			expectedErr: ErrUInt16OutOfRange,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			class := &UInt16{}
			actual, err := class.fromJSONForField(tc.input, tc.fieldName)
			switch wantErr := tc.expectedErr.(type) {
			case nil:
				if err != nil {
					t.Errorf("Expected nil error, got %v", err)
				}
			case *definitions.NotFoundError:
				var gotErr *definitions.NotFoundError
				if !errors.As(err, &gotErr) || *gotErr != *wantErr {
					t.Errorf("Expected error %v, got %v", wantErr, err)
				}
			case *definitions.NotFoundErrorInt:
				var gotErr *definitions.NotFoundErrorInt
				if !errors.As(err, &gotErr) || *gotErr != *wantErr {
					t.Errorf("Expected error %v, got %v", wantErr, err)
				}
			default:
				if !errors.Is(err, wantErr) {
					t.Errorf("Expected error %v, got %v", wantErr, err)
				}
			}
			if !bytes.Equal(actual, tc.expected) {
				t.Errorf("Expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestUint16_ToJson(t *testing.T) {
	tt := []struct {
		name        string
		input       []byte
		expected    any
		expectedErr error
		setup       func(t *testing.T) (*UInt16, *testutil.MockBinaryParser)
	}{
		{
			name:        "Valid uint16",
			input:       []byte{0, 1},
			expected:    1,
			expectedErr: nil,
			setup: func(t *testing.T) (*UInt16, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mockParser := testutil.NewMockBinaryParser(ctrl)
				mockParser.EXPECT().ReadBytes(2).Return([]byte{0, 1}, nil)
				return &UInt16{}, mockParser
			},
		},
		{
			name:        "Valid uint16 (2)",
			input:       []byte{0, 100},
			expected:    100,
			expectedErr: nil,
			setup: func(t *testing.T) (*UInt16, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mockParser := testutil.NewMockBinaryParser(ctrl)
				mockParser.EXPECT().ReadBytes(2).Return([]byte{0, 100}, nil)
				return &UInt16{}, mockParser
			},
		},
		{
			name:        "Valid uint16 (3)",
			input:       []byte{0, 255},
			expected:    255,
			expectedErr: nil,
			setup: func(t *testing.T) (*UInt16, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mockParser := testutil.NewMockBinaryParser(ctrl)
				mockParser.EXPECT().ReadBytes(2).Return([]byte{0, 255}, nil)
				return &UInt16{}, mockParser
			},
		},
		{
			name:        "Invalid ReadBytes",
			input:       []byte{0, 1},
			expected:    nil,
			expectedErr: errors.New("readBytes: error"),
			setup: func(t *testing.T) (*UInt16, *testutil.MockBinaryParser) {
				ctrl := gomock.NewController(t)
				mockParser := testutil.NewMockBinaryParser(ctrl)
				mockParser.EXPECT().ReadBytes(2).Return([]byte{}, errors.New("readBytes: error"))
				return &UInt16{}, mockParser
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			class, mockParser := tc.setup(t)
			actual, err := class.ToJSON(mockParser, DecodeContext{})
			if !reflect.DeepEqual(err, tc.expectedErr) {
				t.Errorf("Expected error %v, got %v", tc.expectedErr, err)
			}
			if actual != tc.expected {
				t.Errorf("Expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestUint16_NilReceiverFromJSON(t *testing.T) {
	var u *UInt16
	actual, err := u.fromJSONForField("Payment", "TransactionType")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(actual, []byte{0x00, 0x00}) {
		t.Fatalf("expected [0x00 0x00], got %x", actual)
	}
}
