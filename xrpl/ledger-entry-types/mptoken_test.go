package ledger

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestMPToken_EntryType(t *testing.T) {
	mpToken := &MPToken{}
	require.Equal(t, MPTokenEntry, mpToken.EntryType())
}

func TestMPToken_SetLsfFlags(t *testing.T) {
	tests := []struct {
		name     string
		setFlag  func(*MPToken)
		expected uint32
	}{
		{name: "locked", setFlag: (*MPToken).SetLsfMPTLocked, expected: LsfMPTLocked},
		{name: "authorized", setFlag: (*MPToken).SetLsfMPTAuthorized, expected: LsfMPTAuthorized},
		{name: "AMM", setFlag: (*MPToken).SetLsfMPTAMM, expected: LsfMPTAMM},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mpToken := &MPToken{}
			test.setFlag(mpToken)
			require.Equal(t, test.expected, mpToken.Flags)
		})
	}
}

func TestMPTokenSerialization(t *testing.T) {
	tests := []struct {
		name     string
		mpToken  *MPToken
		expected string
	}{
		{
			name: "pass - valid MPToken with LsfMPTLocked",
			mpToken: &MPToken{
				Index:             types.Hash256("A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"),
				LedgerEntryType:   MPTokenEntry,
				Flags:             LsfMPTLocked,
				Account:           types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"),
				MPTokenIssuanceID: types.Hash192("rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1"),
				MPTAmount:         "1000000",
				LockedAmount:      "1",
				PreviousTxnID:     types.Hash256("8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB"),
				PreviousTxnLgrSeq: 234644,
				OwnerNode:         "1f",
			},
			expected: `{
	"index": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
	"LedgerEntryType": "MPToken",
	"Flags": 1,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"MPTokenIssuanceID": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"MPTAmount": "1000000",
	"LockedAmount": "1",
	"PreviousTxnID": "8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB",
	"PreviousTxnLgrSeq": 234644,
	"OwnerNode": "1f"
}`,
		},
		{
			name: "pass - valid MPToken with LsfMPTAuthorized",
			mpToken: &MPToken{
				Index:             types.Hash256("A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"),
				LedgerEntryType:   MPTokenEntry,
				Flags:             LsfMPTAuthorized,
				Account:           types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"),
				MPTokenIssuanceID: types.Hash192("rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1"),
				MPTAmount:         "1000000",
				LockedAmount:      "1",
				PreviousTxnID:     types.Hash256("8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB"),
				PreviousTxnLgrSeq: 234644,
				OwnerNode:         "000000000000001F",
			},
			expected: `{
	"index": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
	"LedgerEntryType": "MPToken",
	"Flags": 2,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"MPTokenIssuanceID": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"MPTAmount": "1000000",
	"LockedAmount": "1",
	"PreviousTxnID": "8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB",
	"PreviousTxnLgrSeq": 234644,
	"OwnerNode": "000000000000001F"
}`,
		},
		{
			name: "pass - valid MPToken with LsfMPTLocked and LsfMPTAuthorized",
			mpToken: &MPToken{
				Index:             types.Hash256("A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"),
				LedgerEntryType:   MPTokenEntry,
				Flags:             LsfMPTLocked | LsfMPTAuthorized,
				Account:           types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"),
				MPTokenIssuanceID: types.Hash192("rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1"),
				MPTAmount:         "1000000",
				LockedAmount:      "1",
				PreviousTxnID:     types.Hash256("8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB"),
				PreviousTxnLgrSeq: 234644,
				OwnerNode:         "1",
			},
			expected: `{
	"index": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
	"LedgerEntryType": "MPToken",
	"Flags": 3,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"MPTokenIssuanceID": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"MPTAmount": "1000000",
	"LockedAmount": "1",
	"PreviousTxnID": "8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB",
	"PreviousTxnLgrSeq": 234644,
	"OwnerNode": "1"
}`,
		},
		{
			name: "pass - valid MPToken with LsfMPTAMM",
			mpToken: &MPToken{
				Index:             types.Hash256("A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"),
				LedgerEntryType:   MPTokenEntry,
				Flags:             LsfMPTAMM,
				Account:           types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"),
				MPTokenIssuanceID: types.Hash192("00000002430427B80BD2D09D36B70B969E12801065F22308"),
				MPTAmount:         "1000000",
				PreviousTxnID:     types.Hash256("8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB"),
				PreviousTxnLgrSeq: 234644,
				OwnerNode:         "1",
			},
			expected: `{
	"index": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
	"LedgerEntryType": "MPToken",
	"Flags": 4,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"MPTokenIssuanceID": "00000002430427B80BD2D09D36B70B969E12801065F22308",
	"MPTAmount": "1000000",
	"PreviousTxnID": "8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB",
	"PreviousTxnLgrSeq": 234644,
	"OwnerNode": "1"
}`,
		},
		{
			name: "pass - valid MPToken with omitted zero MPTAmount",
			mpToken: &MPToken{
				Index:             types.Hash256("A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"),
				LedgerEntryType:   MPTokenEntry,
				Flags:             LsfMPTAuthorized,
				Account:           types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"),
				MPTokenIssuanceID: types.Hash192("0000012FFD9EE5DA93AC614B4DB94D7E0FCE415CA51BED47"),
				PreviousTxnID:     types.Hash256("8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB"),
				PreviousTxnLgrSeq: 234644,
				OwnerNode:         "0",
			},
			expected: `{
	"index": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
	"LedgerEntryType": "MPToken",
	"Flags": 2,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"MPTokenIssuanceID": "0000012FFD9EE5DA93AC614B4DB94D7E0FCE415CA51BED47",
	"PreviousTxnID": "8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB",
	"PreviousTxnLgrSeq": 234644,
	"OwnerNode": "0"
}`,
		},
		{
			name: "pass - valid MPToken LockedAmount at 0",
			mpToken: &MPToken{
				Index:             types.Hash256("A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"),
				LedgerEntryType:   MPTokenEntry,
				Flags:             LsfMPTLocked,
				Account:           types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"),
				MPTokenIssuanceID: types.Hash192("rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1"),
				MPTAmount:         "1000000",
				LockedAmount:      "",
				PreviousTxnID:     types.Hash256("8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB"),
				PreviousTxnLgrSeq: 234644,
				OwnerNode:         "1",
			},
			expected: `{
	"index": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
	"LedgerEntryType": "MPToken",
	"Flags": 1,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"MPTokenIssuanceID": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"MPTAmount": "1000000",
	"PreviousTxnID": "8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB",
	"PreviousTxnLgrSeq": 234644,
	"OwnerNode": "1"
}`,
		},
		{
			name: "pass - valid MPToken with confidential transfer fields",
			mpToken: &MPToken{
				Index:                       types.Hash256("A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"),
				LedgerEntryType:             MPTokenEntry,
				Flags:                       LsfMPTAuthorized,
				Account:                     types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD"),
				MPTokenIssuanceID:           types.Hash192("rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1"),
				MPTAmount:                   "1000000",
				PreviousTxnID:               types.Hash256("8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB"),
				PreviousTxnLgrSeq:           234644,
				OwnerNode:                   "1",
				HolderEncryptionKey:         "AABBCCDD",
				RecoveryKey:                 "DDEEFF00",
				IssuerMirrorEncryptionKey:   "00112233",
				IssuerKeyMirrorEpoch:        300,
				AuditorKeyMirrorEpoch:       1,
				IssuerEncryptedBalance:      "1122334455",
				AuditorEncryptedBalance:     "6677889900",
				ConfidentialBalanceInbox:    "AABB",
				ConfidentialBalanceSpending: "CCDD",
				ConfidentialBalanceVersion:  3,
			},
			expected: `{
	"index": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
	"LedgerEntryType": "MPToken",
	"Flags": 2,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"MPTokenIssuanceID": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"MPTAmount": "1000000",
	"PreviousTxnID": "8089451B193AAD110ACED3D62BE79BB523658545E6EE8B7BB0BE573FED9BCBFB",
	"PreviousTxnLgrSeq": 234644,
	"OwnerNode": "1",
	"HolderEncryptionKey": "AABBCCDD",
	"RecoveryKey": "DDEEFF00",
	"IssuerMirrorEncryptionKey": "00112233",
	"IssuerKeyMirrorEpoch": 300,
	"AuditorKeyMirrorEpoch": 1,
	"IssuerEncryptedBalance": "1122334455",
	"AuditorEncryptedBalance": "6677889900",
	"ConfidentialBalanceInbox": "AABB",
	"ConfidentialBalanceSpending": "CCDD",
	"ConfidentialBalanceVersion": 3
}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := testutil.SerializeAndDeserialize(t, test.mpToken, test.expected); err != nil {
				t.Error(err)
			}
		})
	}
}
