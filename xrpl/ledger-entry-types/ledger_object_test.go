package ledger

import (
	"encoding/json"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestFlatLedgerObjectEntryType(t *testing.T) {
	t.Parallel()
	require.Equal(t, AccountRootEntry, FlatLedgerObject{"LedgerEntryType": "AccountRoot"}.EntryType())
	require.Equal(t, AccountRootEntry, FlatLedgerObject{"LedgerEntryType": AccountRootEntry}.EntryType())
	require.Equal(t, EntryType(""), FlatLedgerObject{}.EntryType())
	require.Equal(t, EntryType(""), FlatLedgerObject{"LedgerEntryType": []any{}}.EntryType())
}

func TestFlatLedgerObjectDecode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		object FlatLedgerObject
		want   Object
	}{
		{
			name:   "account root",
			object: FlatLedgerObject{"LedgerEntryType": "AccountRoot", "Balance": "424021949"},
			want:   &AccountRoot{LedgerEntryType: AccountRootEntry, Balance: types.XRPCurrencyAmount(424021949)},
		},
		{
			name:   "ticket",
			object: FlatLedgerObject{"LedgerEntryType": "Ticket", "TicketSequence": float64(7)},
			want:   &Ticket{LedgerEntryType: TicketEntry, TicketSequence: 7},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			entry, err := tt.object.Decode()
			require.NoError(t, err)
			require.Equal(t, tt.want, entry)
		})
	}
}

func TestFlatLedgerObjectDecodeRejectsEntryType(t *testing.T) {
	t.Parallel()
	const missingType = "unrecognized Ledger Object type: the LedgerEntryType string is missing or empty"
	tests := []struct {
		name    string
		object  FlatLedgerObject
		wantErr string
	}{
		{"nil object", nil, missingType},
		{"missing type", FlatLedgerObject{"Balance": "42"}, missingType},
		{"type without a model", FlatLedgerObject{"LedgerEntryType": "TransactionProposal"}, "unrecognized Ledger Object type: TransactionProposal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			entry, err := tt.object.Decode()
			var unrecognized ErrUnrecognizedLedgerObjectType
			require.ErrorAs(t, err, &unrecognized)
			require.EqualError(t, err, tt.wantErr)
			require.Nil(t, entry)
		})
	}
}

func TestFlatLedgerObjectDecodeInto(t *testing.T) {
	t.Parallel()
	var account AccountRoot
	require.NoError(t, FlatLedgerObject{
		"LedgerEntryType": "AccountRoot",
		"Account":         "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
		"Balance":         "424021949",
		"RegularKey":      "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
		"Sequence":        float64(4294967295),
	}.DecodeInto(&account))
	require.Equal(t, AccountRoot{
		LedgerEntryType: AccountRootEntry,
		Account:         "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
		Balance:         types.XRPCurrencyAmount(424021949),
		RegularKey:      "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
		Sequence:        4294967295,
	}, account)

	// A reused destination keeps no fields of the earlier entry.
	require.NoError(t, FlatLedgerObject{
		"LedgerEntryType": "AccountRoot",
		"Account":         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
	}.DecodeInto(&account))
	want := AccountRoot{LedgerEntryType: AccountRootEntry, Account: "rrrrrrrrrrrrrrrrrrrrrhoLvTp"}
	require.Equal(t, want, account)

	// A malformed field leaves the destination unchanged.
	err := FlatLedgerObject{
		"LedgerEntryType": "AccountRoot",
		"Account":         "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
		"Sequence":        "5",
	}.DecodeInto(&account)
	var typeErr *json.UnmarshalTypeError
	require.ErrorAs(t, err, &typeErr)
	require.ErrorContains(t, err, "decode AccountRoot")
	require.Equal(t, want, account)

	err = FlatLedgerObject{"LedgerEntryType": "AccountRoot", "Sequence": make(chan int)}.DecodeInto(&account)
	var unsupported *json.UnsupportedTypeError
	require.ErrorAs(t, err, &unsupported)
	require.ErrorContains(t, err, "decode AccountRoot")
	require.Equal(t, want, account)
}

func TestFlatLedgerObjectDecodeIntoRejectsEntryType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		object FlatLedgerObject
	}{
		{"nil object", nil},
		{"missing type", FlatLedgerObject{"Balance": "42"}},
		{"type is not a string", FlatLedgerObject{"LedgerEntryType": 97}},
		{"another type", FlatLedgerObject{"LedgerEntryType": "Offer"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			account := AccountRoot{Sequence: 1}
			require.ErrorIs(t, tt.object.DecodeInto(&account), ErrEntryTypeMismatch)
			require.Equal(t, AccountRoot{Sequence: 1}, account)
		})
	}
}

func TestFlatLedgerObjectDecodeIntoRejectsDestination(t *testing.T) {
	t.Parallel()
	object := FlatLedgerObject{"LedgerEntryType": "AccountRoot"}
	tests := []struct {
		name string
		dst  Object
	}{
		{"nil", nil},
		{"nil pointer", (*AccountRoot)(nil)},
		{"not a pointer", object},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, object.DecodeInto(tt.dst), ErrInvalidDecodeDestination)
		})
	}
}
