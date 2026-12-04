package ledger

import (
	"encoding/json"
	"testing"

	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestOffer(t *testing.T) {
	var s Object = &Offer{
		Index:             "96F76F27D8A327FC48753167EC04A46AA0E382E6F57F32FD12274144D00F1797",
		Account:           "rBqb89MRQJnMPq8wTwEbtz4kvxrEDfcYvt",
		BookDirectory:     "ACC27DE91DBA86FC509069EAF4BC511D73128B780F2E54BF5E07A369E2446000",
		BookNode:          "0000000000000000",
		Flags:             131072,
		LedgerEntryType:   OfferEntry,
		OwnerNode:         "0000000000000000",
		PreviousTxnID:     "F0AB71E777B2DA54B86231E19B82554EF1F8211F92ECA473121C655BFC5329BF",
		PreviousTxnLgrSeq: 14524914,
		Sequence:          866,
		TakerGets: types.IssuedCurrencyAmount{
			Issuer:   "r9Dr5xwkeLegBeXq6ujinjSBLQzQ1zQGjH",
			Currency: "XAG",
			Value:    "37",
		},
		TakerPays: types.XRPCurrencyAmount(79550000000),
	}

	j := `{
	"index": "96F76F27D8A327FC48753167EC04A46AA0E382E6F57F32FD12274144D00F1797",
	"Flags": 131072,
	"LedgerEntryType": "Offer",
	"Account": "rBqb89MRQJnMPq8wTwEbtz4kvxrEDfcYvt",
	"BookDirectory": "ACC27DE91DBA86FC509069EAF4BC511D73128B780F2E54BF5E07A369E2446000",
	"BookNode": "0000000000000000",
	"OwnerNode": "0000000000000000",
	"PreviousTxnID": "F0AB71E777B2DA54B86231E19B82554EF1F8211F92ECA473121C655BFC5329BF",
	"PreviousTxnLgrSeq": 14524914,
	"Sequence": 866,
	"TakerPays": "79550000000",
	"TakerGets": {
		"issuer": "r9Dr5xwkeLegBeXq6ujinjSBLQzQ1zQGjH",
		"currency": "XAG",
		"value": "37"
	}
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestOfferUnmarshalErrors(t *testing.T) {
	tests := []struct {
		name, fixture string
	}{
		{"invalid TakerPays", `{"Sequence":99,"TakerPays":"bad","TakerGets":"20"}`},
		{"invalid TakerGets after valid TakerPays", `{"Sequence":99,"TakerPays":"20","TakerGets":"bad"}`},
		{"ordinary field error after valid Account", `{"Account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","Sequence":"bad","TakerPays":"20","TakerGets":"30"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			domainID := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
			offer := Offer{
				Account:   "rBqb89MRQJnMPq8wTwEbtz4kvxrEDfcYvt",
				Sequence:  2,
				TakerPays: types.XRPCurrencyAmount(10),
				TakerGets: types.XRPCurrencyAmount(15),
				DomainID:  &domainID,
			}
			before, err := json.Marshal(offer)
			require.NoError(t, err)
			require.Error(t, json.Unmarshal([]byte(tt.fixture), &offer))
			after, err := json.Marshal(offer)
			require.NoError(t, err)
			require.Equal(t, string(before), string(after))
		})
	}
}

func TestOffer_SetLsfPassive(t *testing.T) {
	o := &Offer{}
	o.SetLsfPassive()
	require.Equal(t, uint32(0x00010000), o.Flags)
}

func TestOffer_SetLsfSell(t *testing.T) {
	o := &Offer{}
	o.SetLsfSell()
	require.Equal(t, uint32(0x00020000), o.Flags)
}

func TestOffer_SetLsfHybrid(t *testing.T) {
	o := &Offer{}
	o.SetLsfHybrid()
	require.Equal(t, uint32(0x00040000), o.Flags)
}

func TestOffer_EntryType(t *testing.T) {
	o := &Offer{}
	require.Equal(t, OfferEntry, o.EntryType())
}

func TestOffer_WithDomainIDAndAdditionalBooks(t *testing.T) {
	domainID := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	var s Object = &Offer{
		Account:           "rBqb89MRQJnMPq8wTwEbtz4kvxrEDfcYvt",
		BookDirectory:     "ACC27DE91DBA86FC509069EAF4BC511D73128B780F2E54BF5E07A369E2446000",
		BookNode:          "0000000000000000",
		Flags:             131072,
		LedgerEntryType:   OfferEntry,
		OwnerNode:         "0000000000000000",
		PreviousTxnID:     "F0AB71E777B2DA54B86231E19B82554EF1F8211F92ECA473121C655BFC5329BF",
		PreviousTxnLgrSeq: 14524914,
		Sequence:          866,
		TakerGets: types.IssuedCurrencyAmount{
			Issuer:   "r9Dr5xwkeLegBeXq6ujinjSBLQzQ1zQGjH",
			Currency: "XAG",
			Value:    "37",
		},
		TakerPays: types.XRPCurrencyAmount(79550000000),
		DomainID:  &domainID,
		AdditionalBooks: []Book{
			{
				Book: struct {
					BookDirectory string
					BookNode      string
				}{
					BookDirectory: "DIR27DE91DBA86FC509069EAF4BC511D73128B780F2E54BF5E07A369E2446000",
					BookNode:      "0000000000000001",
				},
			},
		},
	}

	j := `{
	"Flags": 131072,
	"LedgerEntryType": "Offer",
	"Account": "rBqb89MRQJnMPq8wTwEbtz4kvxrEDfcYvt",
	"BookDirectory": "ACC27DE91DBA86FC509069EAF4BC511D73128B780F2E54BF5E07A369E2446000",
	"BookNode": "0000000000000000",
	"OwnerNode": "0000000000000000",
	"PreviousTxnID": "F0AB71E777B2DA54B86231E19B82554EF1F8211F92ECA473121C655BFC5329BF",
	"PreviousTxnLgrSeq": 14524914,
	"Sequence": 866,
	"TakerPays": "79550000000",
	"TakerGets": {
		"issuer": "r9Dr5xwkeLegBeXq6ujinjSBLQzQ1zQGjH",
		"currency": "XAG",
		"value": "37"
	},
	"DomainID": "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
	"AdditionalBooks": [
		{
			"Book": {
				"BookDirectory": "DIR27DE91DBA86FC509069EAF4BC511D73128B780F2E54BF5E07A369E2446000",
				"BookNode": "0000000000000001"
			}
		}
	]
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}
