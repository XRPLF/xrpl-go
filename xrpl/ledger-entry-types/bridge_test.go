package ledger

import (
	"encoding/json"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBridge_EntryType(t *testing.T) {
	entry := &Bridge{}
	assert.Equal(t, BridgeEntry, entry.EntryType())
}

func TestXChainRequiredMetadataRoundTrip(t *testing.T) {
	// Verify independent decode and re-encode of the top-level metadata fields
	// added for xrpld schema parity, omitting pre-existing XChainBridge and
	// CurrencyAmount fields whose wire decoding is tracked separately.
	const (
		ownerNode = "0"
		prevTxnID = "67A8A1B36C1B97BE3AAB6B19CB3A3069034877DE917FD1A71919EAE7548E5636"
		prevSeq   = uint32(102)
	)

	tests := []struct {
		name      string
		entryType EntryType
		fixture   string
		want      Object
	}{
		{
			name:      "Bridge",
			entryType: BridgeEntry,
			fixture: `{
				"LedgerEntryType": "Bridge",
				"Flags": 0,
				"OwnerNode": "0",
				"PreviousTxnID": "67A8A1B36C1B97BE3AAB6B19CB3A3069034877DE917FD1A71919EAE7548E5636",
				"PreviousTxnLgrSeq": 102
			}`,
			want: &Bridge{
				LedgerEntryType:   BridgeEntry,
				Flags:             0,
				OwnerNode:         ownerNode,
				PreviousTxnID:     types.Hash256(prevTxnID),
				PreviousTxnLgrSeq: prevSeq,
			},
		},
		{
			name:      "XChainOwnedClaimID",
			entryType: XChainOwnedClaimIDEntry,
			fixture: `{
				"LedgerEntryType": "XChainOwnedClaimID",
				"Flags": 0,
				"OwnerNode": "0",
				"PreviousTxnID": "67A8A1B36C1B97BE3AAB6B19CB3A3069034877DE917FD1A71919EAE7548E5636",
				"PreviousTxnLgrSeq": 102
			}`,
			want: &XChainOwnedClaimID{
				LedgerEntryType:   XChainOwnedClaimIDEntry,
				Flags:             0,
				OwnerNode:         ownerNode,
				PreviousTxnID:     types.Hash256(prevTxnID),
				PreviousTxnLgrSeq: prevSeq,
			},
		},
		{
			name:      "XChainOwnedCreateAccountClaimID",
			entryType: XChainOwnedCreateAccountClaimIDEntry,
			fixture: `{
				"LedgerEntryType": "XChainOwnedCreateAccountClaimID",
				"Flags": 0,
				"OwnerNode": "0",
				"PreviousTxnID": "67A8A1B36C1B97BE3AAB6B19CB3A3069034877DE917FD1A71919EAE7548E5636",
				"PreviousTxnLgrSeq": 102
			}`,
			want: &XChainOwnedCreateAccountClaimID{
				LedgerEntryType:   XChainOwnedCreateAccountClaimIDEntry,
				Flags:             0,
				OwnerNode:         ownerNode,
				PreviousTxnID:     types.Hash256(prevTxnID),
				PreviousTxnLgrSeq: prevSeq,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj, err := EmptyLedgerObject(string(tt.entryType))
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal([]byte(tt.fixture), obj))
			require.Equal(t, tt.want, obj)

			encoded, err := json.Marshal(obj)
			require.NoError(t, err)
			var fields map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(encoded, &fields))
			require.Equal(t, `"`+string(tt.entryType)+`"`, string(fields["LedgerEntryType"]))
			require.Equal(t, "0", string(fields["Flags"]))
			require.Equal(t, `"`+ownerNode+`"`, string(fields["OwnerNode"]))
			require.Equal(t, `"`+prevTxnID+`"`, string(fields["PreviousTxnID"]))
			require.Equal(t, "102", string(fields["PreviousTxnLgrSeq"]))
		})
	}
}
