package ledger

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestSignerList(t *testing.T) {
	tests := []struct {
		name     string
		entry    *SignerList
		expected string
	}{
		{
			name: "pass - without optional Owner",
			entry: &SignerList{
				LedgerEntryType:   SignerListEntry,
				OwnerNode:         "0000000000000000",
				PreviousTxnID:     "5904C0DC72C58A83AEFED2FFC5386356AA83FCA6A88C89D00646E51E687CDBE4",
				PreviousTxnLgrSeq: 16061435,
				SignerEntries: []SignerEntryWrapper{
					{
						SignerEntry: SignerEntry{
							Account:      "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
							SignerWeight: 2,
						},
					},
					{
						SignerEntry: SignerEntry{
							Account:      "raKEEVSGnKSD9Zyvxu4z6Pqpm4ABH8FS6n",
							SignerWeight: 1,
						},
					},
					{
						SignerEntry: SignerEntry{
							Account:      "rUpy3eEg8rqjqfUoLeBnZkscbKbFsKXC3v",
							SignerWeight: 1,
						},
					},
				},
				SignerListID: 0,
				SignerQuorum: 3,
			},
			expected: `{
	"LedgerEntryType": "SignerList",
	"PreviousTxnID": "5904C0DC72C58A83AEFED2FFC5386356AA83FCA6A88C89D00646E51E687CDBE4",
	"PreviousTxnLgrSeq": 16061435,
	"OwnerNode": "0000000000000000",
	"SignerEntries": [
		{
			"SignerEntry": {
				"Account": "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
				"SignerWeight": 2
			}
		},
		{
			"SignerEntry": {
				"Account": "raKEEVSGnKSD9Zyvxu4z6Pqpm4ABH8FS6n",
				"SignerWeight": 1
			}
		},
		{
			"SignerEntry": {
				"Account": "rUpy3eEg8rqjqfUoLeBnZkscbKbFsKXC3v",
				"SignerWeight": 1
			}
		}
	],
	"SignerListID": 0,
	"SignerQuorum": 3,
	"Flags": 0
}`,
		},
		{
			name: "pass - with Owner",
			entry: &SignerList{
				LedgerEntryType:   SignerListEntry,
				Owner:             "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				OwnerNode:         "0000000000000000",
				PreviousTxnID:     "5904C0DC72C58A83AEFED2FFC5386356AA83FCA6A88C89D00646E51E687CDBE4",
				PreviousTxnLgrSeq: 16061435,
				SignerEntries: []SignerEntryWrapper{
					{
						SignerEntry: SignerEntry{
							Account:      "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
							SignerWeight: 2,
						},
					},
				},
				SignerListID: 0,
				SignerQuorum: 2,
			},
			expected: `{
	"LedgerEntryType": "SignerList",
	"PreviousTxnID": "5904C0DC72C58A83AEFED2FFC5386356AA83FCA6A88C89D00646E51E687CDBE4",
	"PreviousTxnLgrSeq": 16061435,
	"Owner": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"OwnerNode": "0000000000000000",
	"SignerEntries": [
		{
			"SignerEntry": {
				"Account": "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
				"SignerWeight": 2
			}
		}
	],
	"SignerListID": 0,
	"SignerQuorum": 2,
	"Flags": 0
}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := testutil.SerializeAndDeserialize(t, test.entry, test.expected); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSignerList_SetLsfOneOwnerCount(t *testing.T) {
	s := &SignerList{}
	s.SetLsfOneOwnerCount()
	require.Equal(t, LsfOneOwnerCount, s.Flags&LsfOneOwnerCount)
}

func TestSignerList_EntryType(t *testing.T) {
	s := &SignerList{}
	require.Equal(t, SignerListEntry, s.EntryType())
}

func TestSignerEntryWrapper_Flatten(t *testing.T) {
	s := &SignerEntryWrapper{
		SignerEntry: SignerEntry{
			Account:      "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
			SignerWeight: 2,
		},
	}

	flattened := s.Flatten()
	require.Equal(t, flattened["SignerEntry"], s.SignerEntry.Flatten())
}

func TestSignerEntry_Flatten(t *testing.T) {
	s := &SignerEntry{
		Account:       "rsA2LpzuawewSBQXkiju3YQTMzW13pAAdW",
		SignerWeight:  2,
		WalletLocator: "0000000000000000000000000000000000000000000000000000000000000000",
	}

	flattened := s.Flatten()
	require.Equal(t, flattened["Account"], s.Account.String())
	require.Equal(t, flattened["SignerWeight"], int(s.SignerWeight))
	require.Equal(t, flattened["WalletLocator"], s.WalletLocator.String())
}
