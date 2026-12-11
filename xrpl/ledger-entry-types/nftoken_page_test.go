package ledger

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/stretchr/testify/require"
)

func TestNFTokenPage(t *testing.T) {
	tests := []struct {
		name     string
		page     Object
		expected string
	}{
		{
			name: "pass - populated NFTokens",
			page: &NFTokenPage{
				LedgerEntryType:   NFTokenPageEntry,
				PreviousTxnID:     "95C8761B22894E328646F7A70035E9DFBECC90EDD83E43B7B973F626D21A0822",
				PreviousTxnLgrSeq: 42891441,
				NFTokens: []NFTokenWrapper{
					{
						NFToken: NFToken{
							NFTokenID:  "000B013A95F14B0044F78A264E41713C64B5F89242540EE208C3098E00000D65",
							NFTokenURI: "697066733A2F2F62616679626569676479727A74357366703775646D37687537367568377932366E6634646675796C71616266336F636C67747179353566627A6469",
						},
					},
					{
						NFToken: NFToken{
							NFTokenID: "000800006203F49C21D5D6E022CB16DE3538F248662FC73C00000099B7E7E2F4",
						},
					},
				},
			},
			expected: `{
	"LedgerEntryType": "NFTokenPage",
	"Flags": 0,
	"PreviousTxnID": "95C8761B22894E328646F7A70035E9DFBECC90EDD83E43B7B973F626D21A0822",
	"PreviousTxnLgrSeq": 42891441,
	"NFTokens": [
		{
			"NFToken": {
				"NFTokenID": "000B013A95F14B0044F78A264E41713C64B5F89242540EE208C3098E00000D65",
				"URI": "697066733A2F2F62616679626569676479727A74357366703775646D37687537367568377932366E6634646675796C71616266336F636C67747179353566627A6469"
			}
		},
		{
			"NFToken": {
				"NFTokenID": "000800006203F49C21D5D6E022CB16DE3538F248662FC73C00000099B7E7E2F4"
			}
		}
	]
}`,
		},
		{
			name: "pass - required PreviousTxn fields preserved when zero",
			page: &NFTokenPage{
				LedgerEntryType: NFTokenPageEntry,
				NFTokens:        []NFTokenWrapper{},
			},
			expected: `{
	"LedgerEntryType": "NFTokenPage",
	"Flags": 0,
	"PreviousTxnID": "",
	"PreviousTxnLgrSeq": 0,
	"NFTokens": []
}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := testutil.SerializeAndDeserialize(t, test.page, test.expected); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestNFTokenPage_EntryType(t *testing.T) {
	s := &NFTokenPage{}
	require.Equal(t, NFTokenPageEntry, s.EntryType())
}
