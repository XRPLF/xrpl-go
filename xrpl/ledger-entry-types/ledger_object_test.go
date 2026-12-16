package ledger

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFlatLedgerObjectEntryType(t *testing.T) {
	t.Parallel()
	require.Equal(t, AccountRootEntry, FlatLedgerObject{"LedgerEntryType": "AccountRoot"}.EntryType())
	require.Equal(t, EntryType(""), FlatLedgerObject{}.EntryType())
	require.Equal(t, EntryType(""), FlatLedgerObject{"LedgerEntryType": []any{}}.EntryType())
}
