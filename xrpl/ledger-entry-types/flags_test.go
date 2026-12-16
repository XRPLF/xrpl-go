package ledger

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAccountRootFlags(t *testing.T) {
	allFlags := LsfPasswordSpent |
		LsfRequireDestTag |
		LsfRequireAuth |
		LsfDisallowXRP |
		LsfDisableMaster |
		LsfNoFreeze |
		LsfGlobalFreeze |
		LsfDefaultRipple |
		LsfDepositAuth |
		LsfDisallowIncomingNFTokenOffer |
		LsfDisallowIncomingCheck |
		LsfDisallowIncomingPayChan |
		LsfDisallowIncomingTrustline |
		LsfAllowTrustLineLocking |
		LsfAllowTrustLineClawback

	tests := []struct {
		name  string
		flags uint32
		want  AccountRootFlags
	}{
		{
			name:  "no flags set",
			flags: 0,
			want:  AccountRootFlags{},
		},
		{
			name:  "single flag",
			flags: LsfDefaultRipple,
			want: AccountRootFlags{
				LsfDefaultRipple: true,
			},
		},
		{
			name:  "all flags enabled",
			flags: allFlags,
			want: AccountRootFlags{
				LsfPasswordSpent:                true,
				LsfRequireDestTag:               true,
				LsfRequireAuth:                  true,
				LsfDisallowXRP:                  true,
				LsfDisableMaster:                true,
				LsfNoFreeze:                     true,
				LsfGlobalFreeze:                 true,
				LsfDefaultRipple:                true,
				LsfDepositAuth:                  true,
				LsfDisallowIncomingNFTokenOffer: true,
				LsfDisallowIncomingCheck:        true,
				LsfDisallowIncomingPayChan:      true,
				LsfDisallowIncomingTrustline:    true,
				LsfAllowTrustLineLocking:        true,
				LsfAllowTrustLineClawback:       true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, ParseAccountRootFlags(tt.flags))
		})
	}
}

func TestParseMPTokenIssuanceFlags(t *testing.T) {
	allFlags := LsfMPTLocked |
		LsfMPTCanLock |
		LsfMPTRequireAuth |
		LsfMPTCanEscrow |
		LsfMPTCanTrade |
		LsfMPTCanTransfer |
		LsfMPTCanClawback |
		LsfMPTCanHoldConfidentialBalance

	tests := []struct {
		name  string
		flags uint32
		want  MPTokenIssuanceFlags
	}{
		{
			name:  "no flags set",
			flags: 0,
			want:  MPTokenIssuanceFlags{},
		},
		{
			name:  "subset of flags",
			flags: LsfMPTCanTransfer | LsfMPTCanClawback,
			want: MPTokenIssuanceFlags{
				LsfMPTCanTransfer: true,
				LsfMPTCanClawback: true,
			},
		},
		{
			name:  "all flags enabled",
			flags: allFlags,
			want: MPTokenIssuanceFlags{
				LsfMPTLocked:                     true,
				LsfMPTCanLock:                    true,
				LsfMPTRequireAuth:                true,
				LsfMPTCanEscrow:                  true,
				LsfMPTCanTrade:                   true,
				LsfMPTCanTransfer:                true,
				LsfMPTCanClawback:                true,
				LsfMPTCanHoldConfidentialBalance: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, ParseMPTokenIssuanceFlags(tt.flags))
		})
	}
}

func TestParseMPTokenIssuanceImmutableFlags(t *testing.T) {
	allFlags := LsifMPTCanLock |
		LsifMPTRequireAuth |
		LsifMPTCanEscrow |
		LsifMPTCanTrade |
		LsifMPTCanTransfer |
		LsifMPTCanClawback |
		LsifMPTCanHoldConfidentialBalance |
		LsifMPTMetadata |
		LsifMPTTransferFee

	tests := []struct {
		name  string
		flags uint32
		want  MPTokenIssuanceImmutableFlags
	}{
		{
			name:  "no flags set",
			flags: 0,
			want:  MPTokenIssuanceImmutableFlags{},
		},
		{
			name:  "metadata and transfer fee immutable",
			flags: LsifMPTMetadata | LsifMPTTransferFee,
			want: MPTokenIssuanceImmutableFlags{
				LsifMPTMetadata:    true,
				LsifMPTTransferFee: true,
			},
		},
		{
			name:  "all immutable flags enabled",
			flags: allFlags,
			want: MPTokenIssuanceImmutableFlags{
				LsifMPTCanLock:                    true,
				LsifMPTRequireAuth:                true,
				LsifMPTCanEscrow:                  true,
				LsifMPTCanTrade:                   true,
				LsifMPTCanTransfer:                true,
				LsifMPTCanClawback:                true,
				LsifMPTCanHoldConfidentialBalance: true,
				LsifMPTMetadata:                   true,
				LsifMPTTransferFee:                true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, ParseMPTokenIssuanceImmutableFlags(tt.flags))
		})
	}
}

func TestParseLedgerEntryFlags(t *testing.T) {
	tests := []struct {
		name      string
		entryType EntryType
		flags     uint32
		want      map[string]bool
	}{
		{
			name:      "no flags set",
			entryType: AccountRootEntry,
			flags:     0,
			want:      map[string]bool{},
		},
		{
			name:      "AccountRoot flags",
			entryType: AccountRootEntry,
			flags:     LsfDefaultRipple | LsfRequireDestTag,
			want: map[string]bool{
				"lsfDefaultRipple":  true,
				"lsfRequireDestTag": true,
			},
		},
		{
			name:      "Offer flags",
			entryType: OfferEntry,
			flags:     LsfPassive | LsfSell,
			want: map[string]bool{
				"lsfPassive": true,
				"lsfSell":    true,
			},
		},
		{
			name:      "DirectoryNode maps to DirNode definitions key",
			entryType: DirectoryNodeEntry,
			flags:     0x00000001 | 0x00000002,
			want: map[string]bool{
				"lsfNFTokenBuyOffers":  true,
				"lsfNFTokenSellOffers": true,
			},
		},
		{
			name:      "entry type without flags returns empty map",
			entryType: TicketEntry,
			flags:     0x00010000,
			want:      map[string]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, ParseLedgerEntryFlags(tt.entryType, tt.flags))
		})
	}
}
