package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnmarshalLedgerSpecifier(t *testing.T) {
	t.Parallel()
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
		{name: "decimal string", input: `"29"`, want: LedgerIndex(29)},
		{name: "zero-padded decimal string", input: `"029"`, want: LedgerIndex(29)},
		{name: "decimal string overflow", input: `"4294967296"`, wantErr: ErrInvalidLedgerSpecifier},
		{name: "signed decimal string", input: `"-1"`, wantErr: ErrInvalidLedgerSpecifier},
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

func TestValidateLedgerHelpers(t *testing.T) {
	t.Parallel()
	t.Run("ValidateClioLedgerSpecifier", func(t *testing.T) {
		idx := LedgerIndex(29)
		title := LedgerTitle("29")
		var nilIdx *LedgerIndex
		var nilTitle *LedgerTitle

		require.NoError(t, ValidateClioLedgerSpecifier(nil))
		require.NoError(t, ValidateClioLedgerSpecifier(Validated))
		require.NoError(t, ValidateClioLedgerSpecifier(idx))
		require.NoError(t, ValidateClioLedgerSpecifier(&idx))
		require.NoError(t, ValidateClioLedgerSpecifier(title))
		require.NoError(t, ValidateClioLedgerSpecifier(&title))
		require.ErrorIs(t, ValidateClioLedgerSpecifier(nilIdx), ErrUnsupportedClioLedgerSpecifier)
		require.ErrorIs(t, ValidateClioLedgerSpecifier(nilTitle), ErrUnsupportedClioLedgerSpecifier)
		require.ErrorIs(t, ValidateClioLedgerSpecifier(Current), ErrUnsupportedClioLedgerSpecifier)
		require.ErrorIs(t, ValidateClioLedgerSpecifier(Closed), ErrUnsupportedClioLedgerSpecifier)
	})

	t.Run("ValidateLedgerRange", func(t *testing.T) {
		require.NoError(t, ValidateLedgerRange("", nil, 10, 20, false))
		require.NoError(t, ValidateLedgerRange("", Validated, -1, -1, false))
		require.NoError(t, ValidateLedgerRange("", Validated, 10, 20, true))
		require.ErrorIs(t, ValidateLedgerRange("", nil, 20, 10, false), ErrInvalidLedgerRange)
		require.ErrorIs(t, ValidateLedgerRange("", nil, 20, 10, true), ErrInvalidLedgerRange)
		require.ErrorIs(t, ValidateLedgerRange("", Validated, 11, 20, false), ErrLedgerSelectorAndRange)
		require.ErrorIs(t, ValidateLedgerRange("AABB", nil, 11, 0, false), ErrLedgerSelectorAndRange)
		require.ErrorIs(t, ValidateLedgerRange("", LedgerIndex(5), 0, 20, false), ErrLedgerSelectorAndRange)
	})
}

func TestUnmarshalLedgerSpecifier_InvalidTitle(t *testing.T) {
	t.Parallel()
	got, err := UnmarshalLedgerSpecifier([]byte(`"foo"`))
	require.ErrorIs(t, err, ErrInvalidLedgerSpecifier)
	require.EqualError(t, err, `invalid ledger specifier: "foo"`)
	require.Nil(t, got)
}
