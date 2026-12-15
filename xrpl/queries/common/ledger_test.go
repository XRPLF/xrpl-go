package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnmarshalLedgerSpecifier(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    LedgerSpecifier
		wantErr error
	}{
		{name: "empty", input: "", want: nil},
		{name: "whitespace", input: "   ", want: nil},
		{name: "null", input: "null", want: nil},
		{name: "padded null", input: "  null  ", want: nil},
		{name: "numeric", input: "12345", want: LedgerIndex(12345)},
		{name: "padded numeric", input: "  42 ", want: LedgerIndex(42)},
		{name: "current", input: `"current"`, want: Current},
		{name: "validated", input: ` "validated" `, want: Validated},
		{name: "closed", input: `"closed"`, want: Closed},
		{name: "invalid title", input: `"foo"`, wantErr: ErrInvalidLedgerSpecifier},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := UnmarshalLedgerSpecifier([]byte(tc.input))
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestUnmarshalLedgerSpecifier_InvalidTitle(t *testing.T) {
	got, err := UnmarshalLedgerSpecifier([]byte(`"foo"`))
	require.ErrorIs(t, err, ErrInvalidLedgerSpecifier)
	require.EqualError(t, err, `invalid ledger specifier: "foo"`)
	require.Nil(t, got)
}
