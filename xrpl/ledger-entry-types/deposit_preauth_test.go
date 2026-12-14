package ledger

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestDepositPreauth(t *testing.T) {
	tests := []struct {
		name     string
		entry    *DepositPreauthObj
		expected string
	}{
		{
			name: "pass - authorize account",
			entry: &DepositPreauthObj{
				LedgerEntryType:   DepositPreauthObjEntry,
				Account:           "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				Authorize:         "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
				Flags:             0,
				OwnerNode:         "0000000000000000",
				PreviousTxnID:     "3E8964D5A86B3CD6B9ECB33310D4E073D64C865A5B866200AD2B7E29F8326702",
				PreviousTxnLgrSeq: 7,
			},
			expected: `{
	"Flags": 0,
	"LedgerEntryType": "DepositPreauth",
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"Authorize": "rEhxGqkqPPSxQ3P25J66ft5TwpzV14k2de",
	"OwnerNode": "0000000000000000",
	"PreviousTxnID": "3E8964D5A86B3CD6B9ECB33310D4E073D64C865A5B866200AD2B7E29F8326702",
	"PreviousTxnLgrSeq": 7
}`,
		},
		{
			name: "pass - authorize credentials",
			entry: &DepositPreauthObj{
				LedgerEntryType: DepositPreauthObjEntry,
				Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				AuthorizeCredentials: types.AuthorizeCredentialList{
					{
						Credential: types.Credential{
							Issuer:         "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
							CredentialType: "6D795F63726564656E7469616C",
						},
					},
				},
				Flags:             0,
				OwnerNode:         "0000000000000000",
				PreviousTxnID:     "3E8964D5A86B3CD6B9ECB33310D4E073D64C865A5B866200AD2B7E29F8326702",
				PreviousTxnLgrSeq: 7,
			},
			expected: `{
	"Flags": 0,
	"LedgerEntryType": "DepositPreauth",
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"AuthorizeCredentials": [
		{
			"Credential": {
				"Issuer": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
				"CredentialType": "6D795F63726564656E7469616C"
			}
		}
	],
	"OwnerNode": "0000000000000000",
	"PreviousTxnID": "3E8964D5A86B3CD6B9ECB33310D4E073D64C865A5B866200AD2B7E29F8326702",
	"PreviousTxnLgrSeq": 7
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

func TestDepositPreauth_EntryType(t *testing.T) {
	dp := &DepositPreauthObj{}
	require.Equal(t, DepositPreauthObjEntry, dp.EntryType())
}
