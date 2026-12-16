package definitions

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetTypeNameByFieldName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      string
		expectedError error
	}{
		{
			description:   "test that `TransferRate` gives `UInt32`",
			input:         "TransferRate",
			expected:      "UInt32",
			expectedError: nil,
		},
		{
			description: "test that invalid value gives an error",
			input:       "yurt",
			expected:    "",
			expectedError: &NotFoundError{
				Instance: "FieldName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetTypeNameByFieldName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetTypeCodeByTypeName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      int32
		expectedError error
	}{
		{
			description:   "test that `Done` gives correct code",
			input:         "Done",
			expected:      -1,
			expectedError: nil,
		},
		{
			description:   "test that `Hash128` gives correct code",
			input:         "Hash128",
			expected:      4,
			expectedError: nil,
		},
		{
			description: "test that incorrect value gives an error",
			input:       "yurt",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "TypeName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetTypeCodeByTypeName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Zero(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetTypeCodeByFieldName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      int32
		expectedError error
	}{
		{
			description:   "test that `TransferRate` gives 2",
			input:         "TransferRate",
			expected:      2,
			expectedError: nil,
		},
		{
			description:   "test that `OwnerNode` gives 3",
			input:         "OwnerNode",
			expected:      3,
			expectedError: nil,
		},
		{
			description: "test that non-existent value gives error",
			input:       "yurt",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "FieldName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetTypeCodeByFieldName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Zero(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetFieldCodeByFieldName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      int32
		expectedError error
	}{
		{
			description:   "correct FieldCode",
			input:         "TransferRate",
			expected:      11,
			expectedError: nil,
		},
		{
			description: "Invalid FieldName",
			input:       "yurt",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "FieldName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetFieldCodeByFieldName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Zero(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetFieldHeaderByFieldName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      *FieldHeader
		expectedError error
	}{
		{
			description: "correct FieldHeader",
			input:       "TransferRate",
			expected: &FieldHeader{
				TypeCode:  2,
				FieldCode: 11,
			},
			expectedError: nil,
		},
		{
			description: "Invalid FieldName",
			input:       "yurt",
			expected:    nil,
			expectedError: &NotFoundError{
				Instance: "FieldName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetFieldHeaderByFieldName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetFieldNameByFieldHeader(t *testing.T) {
	tt := []struct {
		description   string
		input         FieldHeader
		expected      string
		expectedError error
	}{
		{
			description: "correct fieldName",
			input: FieldHeader{
				TypeCode:  1,
				FieldCode: 1,
			},
			expected:      "LedgerEntryType",
			expectedError: nil,
		},
		{
			description: "correct fieldName 2",
			input: FieldHeader{
				TypeCode:  5,
				FieldCode: 21,
			},
			expected:      "Digest",
			expectedError: nil,
		},
		{
			description: "invalid FieldHeader",
			input: FieldHeader{
				TypeCode:  111,
				FieldCode: 111,
			},
			expected: "",
			expectedError: &NotFoundErrorFieldHeader{
				Instance: "FieldHeader",
				Input: FieldHeader{
					TypeCode:  111,
					FieldCode: 111,
				},
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetFieldNameByFieldHeader(test.input)
			if test.expectedError != nil {
				require.Error(t, err, test.expectedError.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetFieldInfoByFieldName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      *FieldInfo
		expectedError error
	}{
		{
			description: "correct FieldInfo",
			input:       "TransferRate",
			expected: &FieldInfo{
				Nth:            11,
				IsVLEncoded:    false,
				IsSerialized:   true,
				IsSigningField: true,
				Type:           "UInt32",
			},
			expectedError: nil,
		},
		{
			description: "invalid FieldInfo",
			input:       "yurt",
			expected:    nil,
			expectedError: &NotFoundError{
				Instance: "FieldName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetFieldInfoByFieldName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetFieldInstanceByFieldName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      *FieldInstance
		expectedError error
	}{
		{
			description: "correct FieldInstance",
			input:       "TransferRate",
			expected: &FieldInstance{
				FieldName: "TransferRate",
				FieldInfo: &FieldInfo{
					Nth:            11,
					IsVLEncoded:    false,
					IsSerialized:   true,
					IsSigningField: true,
					Type:           "UInt32",
				},
				FieldHeader: &FieldHeader{
					TypeCode:  2,
					FieldCode: 11,
				},
				Ordinal: 131083,
			},
		},
		{
			description: "invalid FieldName",
			input:       "yurt",
			expected:    nil,
			expectedError: &NotFoundError{
				Instance: "FieldName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetFieldInstanceByFieldName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetTransactionTypeCodeByTransactionTypeName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      int32
		expectedError error
	}{
		{
			description:   "correct TransactionTypeCode",
			input:         "EscrowCreate",
			expected:      1,
			expectedError: nil,
		},
		{
			description: "invalid TransactionTypeName",
			input:       "yurt",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "TransactionTypeName",
				Input:    "yurt",
			},
		},
		{
			description: "Invalid sentinel TransactionTypeName",
			input:       "Invalid",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "TransactionTypeName",
				Input:    "Invalid",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetTransactionTypeCodeByTransactionTypeName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Zero(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetTransactionTypeNameByTransactionTypeCode(t *testing.T) {
	tt := []struct {
		description   string
		input         int32
		expected      string
		expectedError error
	}{
		{
			description:   "correct TypeName",
			input:         1,
			expected:      "EscrowCreate",
			expectedError: nil,
		},
		{
			description: "invalid TransactionTypeCode",
			input:       999999999,
			expected:    "",
			expectedError: &NotFoundErrorInt{
				Instance: "TransactionTypeCode",
				Input:    999999999,
			},
		},
		{
			description: "negative sentinel TransactionTypeCode",
			input:       -1,
			expected:    "",
			expectedError: &NotFoundErrorInt{
				Instance: "TransactionTypeCode",
				Input:    -1,
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetTransactionTypeNameByTransactionTypeCode(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetTransactionResultNameByTransactionResultTypeCode(t *testing.T) {
	tt := []struct {
		description   string
		input         int32
		expected      string
		expectedError error
	}{
		{
			description:   "correct TransactionResultName",
			input:         100,
			expected:      "tecCLAIM",
			expectedError: nil,
		},
		{
			description: "invalid txResultTypeCode",
			input:       999999999,
			expected:    "",
			expectedError: &NotFoundErrorInt{
				Instance: "TransactionResultTypeCode",
				Input:    999999999,
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetTransactionResultNameByTransactionResultTypeCode(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetTransactionResultTypeCodeByTransactionResultName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      int32
		expectedError error
	}{
		{
			description:   "correct TransactionResultTypeCode",
			input:         "tecCLAIM",
			expected:      100,
			expectedError: nil,
		},
		{
			description: "invalid TransactionResultName",
			input:       "yurt",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "TransactionResultName",
				Input:    "yurt",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetTransactionResultTypeCodeByTransactionResultName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Zero(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetLedgerEntryTypeCodeByLedgerEntryTypeName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      int32
		expectedError error
	}{
		{
			description:   "correct LedgerEntryTypeCode",
			input:         "AccountRoot",
			expected:      97,
			expectedError: nil,
		},
		{
			description: "invalid LedgerEntryTypeName",
			input:       "yurt",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "LedgerEntryTypeName",
				Input:    "yurt",
			},
		},
		{
			description: "Invalid sentinel LedgerEntryTypeName",
			input:       "Invalid",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "LedgerEntryTypeName",
				Input:    "Invalid",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetLedgerEntryTypeCodeByLedgerEntryTypeName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Zero(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetLedgerEntryTypeNameByLedgerEntryTypeCode(t *testing.T) {
	tt := []struct {
		description   string
		input         int32
		expected      string
		expectedError error
	}{
		{
			description:   "correct LedgerEntryTypeName",
			input:         97,
			expected:      "AccountRoot",
			expectedError: nil,
		},
		{
			description: "invalid LedgerEntryTypeCode",
			input:       999999999,
			expected:    "",
			expectedError: &NotFoundErrorInt{
				Instance: "LedgerEntryTypeCode",
				Input:    999999999,
			},
		},
		{
			description: "negative sentinel LedgerEntryTypeCode",
			input:       -1,
			expected:    "",
			expectedError: &NotFoundErrorInt{
				Instance: "LedgerEntryTypeCode",
				Input:    -1,
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetLedgerEntryTypeNameByLedgerEntryTypeCode(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetDelegatablePermissionValueByName(t *testing.T) {
	tt := []struct {
		description   string
		input         string
		expected      int32
		expectedError error
	}{
		{
			description:   "pass - valid granular permission",
			input:         "TrustlineAuthorize",
			expected:      65537,
			expectedError: nil,
		},
		{
			description:   "pass - valid transaction type permission",
			input:         "Payment",
			expected:      1,
			expectedError: nil,
		},
		{
			description: "fail - invalid permission name",
			input:       "InvalidPermission",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "DelegatablePermissionName",
				Input:    "InvalidPermission",
			},
		},
		{
			description: "fail - Invalid sentinel transaction type",
			input:       "Invalid",
			expected:    0,
			expectedError: &NotFoundError{
				Instance: "DelegatablePermissionName",
				Input:    "Invalid",
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetDelegatablePermissionValueByName(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Zero(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestGetDelegatablePermissionNameByValue(t *testing.T) {
	tt := []struct {
		description   string
		input         int32
		expected      string
		expectedError error
	}{
		{
			description:   "valid granular permission value",
			input:         65537,
			expected:      "TrustlineAuthorize",
			expectedError: nil,
		},
		{
			description:   "valid transaction type permission value",
			input:         1,
			expected:      "Payment",
			expectedError: nil,
		},
		{
			description: "invalid permission value",
			input:       99999,
			expected:    "",
			expectedError: &NotFoundErrorInt{
				Instance: "DelegatablePermissionValue",
				Input:    99999,
			},
		},
		{
			description: "zero permission value is not mapped to Invalid",
			input:       0,
			expected:    "",
			expectedError: &NotFoundErrorInt{
				Instance: "DelegatablePermissionValue",
				Input:    0,
			},
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			got, err := definitions.GetDelegatablePermissionNameByValue(test.input)
			if test.expectedError != nil {
				require.EqualError(t, err, test.expectedError.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.expected, got)
			}
		})
	}
}

func TestTransactionTypeName(t *testing.T) {
	t.Parallel()
	type namedString string

	tt := []struct {
		description string
		input       any
		expected    string
		ok          bool
	}{
		{description: "plain string", input: "Payment", expected: "Payment", ok: true},
		{description: "named string", input: namedString("UNLModify"), expected: "UNLModify", ok: true},
		{description: "int zero", input: 0, expected: "Payment", ok: true},
		{description: "uint16 code", input: uint16(102), expected: "UNLModify", ok: true},
		{description: "int32 code", input: int32(102), expected: "UNLModify", ok: true},
		{description: "json.Number code", input: json.Number("102"), expected: "UNLModify", ok: true},
		{description: "Invalid sentinel name", input: "Invalid", expected: "", ok: false},
		{description: "removed XChain name", input: "XChainCommit", expected: "", ok: false},
		{description: "removed XChain code", input: 42, expected: "", ok: false},
		{description: "out-of-range numeric code", input: 65536, expected: "", ok: false},
		{description: "negative numeric code", input: -1, expected: "", ok: false},
		{description: "json.Number text", input: json.Number("Payment"), expected: "", ok: false},
		{description: "nil", input: nil, expected: "", ok: false},
		{description: "slice", input: []string{"Payment"}, expected: "", ok: false},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			got, ok := definitions.TransactionTypeName(test.input)
			require.Equal(t, test.ok, ok)
			require.Equal(t, test.expected, got)
		})
	}
}

func TestLedgerEntryTypeName(t *testing.T) {
	t.Parallel()
	type namedString string

	tt := []struct {
		description string
		input       any
		expected    string
		ok          bool
	}{
		{description: "plain string", input: "AccountRoot", expected: "AccountRoot", ok: true},
		{description: "named string", input: namedString("DepositPreauth"), expected: "DepositPreauth", ok: true},
		{description: "int code", input: 112, expected: "DepositPreauth", ok: true},
		{description: "json.Number code", input: json.Number("114"), expected: "RippleState", ok: true},
		{description: "Invalid sentinel name", input: "Invalid", expected: "", ok: false},
		{description: "transaction-only name", input: "Payment", expected: "", ok: false},
		{description: "removed XChain Bridge code", input: 105, expected: "", ok: false},
		{description: "out-of-range numeric code", input: 65536, expected: "", ok: false},
		{description: "negative numeric code", input: -1, expected: "", ok: false},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			got, ok := definitions.LedgerEntryTypeName(test.input)
			require.Equal(t, test.ok, ok)
			require.Equal(t, test.expected, got)
		})
	}
}

func TestResolveTransactionType(t *testing.T) {
	t.Parallel()

	tt := []struct {
		description   string
		input         any
		expectedName  string
		expectedCode  uint16
		expectedError error
	}{
		{description: "string name", input: "DepositPreauth", expectedName: "DepositPreauth", expectedCode: 19},
		{description: "numeric code", input: json.Number("71"), expectedName: "Batch", expectedCode: 71},
		{
			description:   "Invalid sentinel",
			input:         "Invalid",
			expectedError: &NotFoundError{Instance: "TransactionTypeName", Input: "Invalid"},
		},
		{
			description:   "unknown code",
			input:         42,
			expectedError: &NotFoundErrorInt{Instance: "TransactionTypeCode", Input: 42},
		},
		{
			description:   "out-of-range value",
			input:         -1,
			expectedError: ErrInvalidEnumValue,
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			name, code, err := definitions.ResolveTransactionType(test.input)
			if test.expectedError != nil {
				assertResolveError(t, err, test.expectedError)
				require.Empty(t, name)
				require.Zero(t, code)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.expectedName, name)
			require.Equal(t, test.expectedCode, code)
		})
	}
}

func TestResolveLedgerEntryType(t *testing.T) {
	t.Parallel()

	tt := []struct {
		description   string
		input         any
		expectedName  string
		expectedCode  uint16
		expectedError error
	}{
		{description: "string name", input: "DepositPreauth", expectedName: "DepositPreauth", expectedCode: 112},
		{description: "numeric code", input: json.Number("114"), expectedName: "RippleState", expectedCode: 114},
		{
			description:   "Invalid sentinel",
			input:         "Invalid",
			expectedError: &NotFoundError{Instance: "LedgerEntryTypeName", Input: "Invalid"},
		},
		{
			description:   "unknown code",
			input:         105,
			expectedError: &NotFoundErrorInt{Instance: "LedgerEntryTypeCode", Input: 105},
		},
		{
			description:   "out-of-range value",
			input:         65536,
			expectedError: ErrInvalidEnumValue,
		},
	}

	for _, test := range tt {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()
			name, code, err := definitions.ResolveLedgerEntryType(test.input)
			if test.expectedError != nil {
				assertResolveError(t, err, test.expectedError)
				require.Empty(t, name)
				require.Zero(t, code)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.expectedName, name)
			require.Equal(t, test.expectedCode, code)
		})
	}
}

func TestNonSingletonDefinitionsReverseLookup(t *testing.T) {
	t.Parallel()

	custom := &Definitions{
		TransactionTypes: map[string]int32{
			"Payment": 0,
			"Invalid": -1,
		},
		LedgerEntryTypes: map[string]int32{
			"AccountRoot": 97,
			"Invalid":     -1,
		},
	}

	name, code, err := custom.ResolveTransactionType("Payment")
	require.NoError(t, err)
	require.Equal(t, "Payment", name)
	require.Equal(t, uint16(0), code)

	name, code, err = custom.ResolveTransactionType(0)
	require.NoError(t, err)
	require.Equal(t, "Payment", name)
	require.Equal(t, uint16(0), code)

	gotName, err := custom.GetTransactionTypeNameByTransactionTypeCode(0)
	require.NoError(t, err)
	require.Equal(t, "Payment", gotName)

	_, err = custom.GetTransactionTypeNameByTransactionTypeCode(-1)
	var notFoundInt *NotFoundErrorInt
	require.ErrorAs(t, err, &notFoundInt)
	require.Equal(t, NotFoundErrorInt{Instance: "TransactionTypeCode", Input: -1}, *notFoundInt)

	name, code, err = custom.ResolveLedgerEntryType("AccountRoot")
	require.NoError(t, err)
	require.Equal(t, "AccountRoot", name)
	require.Equal(t, uint16(97), code)

	name, code, err = custom.ResolveLedgerEntryType(97)
	require.NoError(t, err)
	require.Equal(t, "AccountRoot", name)
	require.Equal(t, uint16(97), code)

	gotName, err = custom.GetLedgerEntryTypeNameByLedgerEntryTypeCode(97)
	require.NoError(t, err)
	require.Equal(t, "AccountRoot", gotName)

	_, err = custom.GetLedgerEntryTypeNameByLedgerEntryTypeCode(-1)
	require.ErrorAs(t, err, &notFoundInt)
	require.Equal(t, NotFoundErrorInt{Instance: "LedgerEntryTypeCode", Input: -1}, *notFoundInt)

	copied := *Get()
	copied.TransactionTypes = map[string]int32{"CustomTx": 500}
	gotName, err = copied.GetTransactionTypeNameByTransactionTypeCode(500)
	require.NoError(t, err)
	require.Equal(t, "CustomTx", gotName)
}

func assertResolveError(t *testing.T, err, expected error) {
	t.Helper()
	switch want := expected.(type) {
	case *NotFoundError:
		var got *NotFoundError
		require.ErrorAs(t, err, &got)
		require.Equal(t, *want, *got)
	case *NotFoundErrorInt:
		var got *NotFoundErrorInt
		require.ErrorAs(t, err, &got)
		require.Equal(t, *want, *got)
	default:
		require.ErrorIs(t, err, expected)
	}
}
