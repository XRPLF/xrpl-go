package ledger

import (
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
)

// ParseLedgerEntryFlags converts a ledger entry type and numeric Flags bitmask into a map
// of enabled flag names to true using xrpld's LEDGER_ENTRY_FLAGS definitions.
func ParseLedgerEntryFlags(entryType EntryType, flags uint32) map[string]bool {
	result := make(map[string]bool)
	if flags == 0 {
		return result
	}

	key := string(entryType)
	if entryType == DirectoryNodeEntry {
		key = "DirNode"
	}

	for name, value := range definitions.Get().LedgerEntryFlags[key] {
		if flag.Contains(flags, value) {
			result[name] = true
		}
	}

	return result
}

// AccountRootFlags represents the parsed boolean flags of an AccountRoot ledger entry.
type AccountRootFlags struct {
	LsfPasswordSpent                bool `json:"lsfPasswordSpent,omitempty"`
	LsfRequireDestTag               bool `json:"lsfRequireDestTag,omitempty"`
	LsfRequireAuth                  bool `json:"lsfRequireAuth,omitempty"`
	LsfDisallowXRP                  bool `json:"lsfDisallowXRP,omitempty"`
	LsfDisableMaster                bool `json:"lsfDisableMaster,omitempty"`
	LsfNoFreeze                     bool `json:"lsfNoFreeze,omitempty"`
	LsfGlobalFreeze                 bool `json:"lsfGlobalFreeze,omitempty"`
	LsfDefaultRipple                bool `json:"lsfDefaultRipple,omitempty"`
	LsfDepositAuth                  bool `json:"lsfDepositAuth,omitempty"`
	LsfDisallowIncomingNFTokenOffer bool `json:"lsfDisallowIncomingNFTokenOffer,omitempty"`
	LsfDisallowIncomingCheck        bool `json:"lsfDisallowIncomingCheck,omitempty"`
	LsfDisallowIncomingPayChan      bool `json:"lsfDisallowIncomingPayChan,omitempty"`
	LsfDisallowIncomingTrustline    bool `json:"lsfDisallowIncomingTrustline,omitempty"`
	LsfAllowTrustLineLocking        bool `json:"lsfAllowTrustLineLocking,omitempty"`
	LsfAllowTrustLineClawback       bool `json:"lsfAllowTrustLineClawback,omitempty"`
}

// ParseAccountRootFlags converts an AccountRoot Flags bitmask into a structured boolean view.
func ParseAccountRootFlags(flags uint32) AccountRootFlags {
	return AccountRootFlags{
		LsfPasswordSpent:                flag.Contains(flags, LsfPasswordSpent),
		LsfRequireDestTag:               flag.Contains(flags, LsfRequireDestTag),
		LsfRequireAuth:                  flag.Contains(flags, LsfRequireAuth),
		LsfDisallowXRP:                  flag.Contains(flags, LsfDisallowXRP),
		LsfDisableMaster:                flag.Contains(flags, LsfDisableMaster),
		LsfNoFreeze:                     flag.Contains(flags, LsfNoFreeze),
		LsfGlobalFreeze:                 flag.Contains(flags, LsfGlobalFreeze),
		LsfDefaultRipple:                flag.Contains(flags, LsfDefaultRipple),
		LsfDepositAuth:                  flag.Contains(flags, LsfDepositAuth),
		LsfDisallowIncomingNFTokenOffer: flag.Contains(flags, LsfDisallowIncomingNFTokenOffer),
		LsfDisallowIncomingCheck:        flag.Contains(flags, LsfDisallowIncomingCheck),
		LsfDisallowIncomingPayChan:      flag.Contains(flags, LsfDisallowIncomingPayChan),
		LsfDisallowIncomingTrustline:    flag.Contains(flags, LsfDisallowIncomingTrustline),
		LsfAllowTrustLineLocking:        flag.Contains(flags, LsfAllowTrustLineLocking),
		LsfAllowTrustLineClawback:       flag.Contains(flags, LsfAllowTrustLineClawback),
	}
}

// MPTokenIssuanceFlags represents the parsed boolean flags of an MPTokenIssuance ledger entry.
type MPTokenIssuanceFlags struct {
	LsfMPTLocked                     bool `json:"lsfMPTLocked,omitempty"`
	LsfMPTCanLock                    bool `json:"lsfMPTCanLock,omitempty"`
	LsfMPTRequireAuth                bool `json:"lsfMPTRequireAuth,omitempty"`
	LsfMPTCanEscrow                  bool `json:"lsfMPTCanEscrow,omitempty"`
	LsfMPTCanTrade                   bool `json:"lsfMPTCanTrade,omitempty"`
	LsfMPTCanTransfer                bool `json:"lsfMPTCanTransfer,omitempty"`
	LsfMPTCanClawback                bool `json:"lsfMPTCanClawback,omitempty"`
	LsfMPTCanHoldConfidentialBalance bool `json:"lsfMPTCanHoldConfidentialBalance,omitempty"`
}

// ParseMPTokenIssuanceFlags converts an MPTokenIssuance Flags bitmask into a structured boolean view.
func ParseMPTokenIssuanceFlags(flags uint32) MPTokenIssuanceFlags {
	return MPTokenIssuanceFlags{
		LsfMPTLocked:                     flag.Contains(flags, LsfMPTLocked),
		LsfMPTCanLock:                    flag.Contains(flags, LsfMPTCanLock),
		LsfMPTRequireAuth:                flag.Contains(flags, LsfMPTRequireAuth),
		LsfMPTCanEscrow:                  flag.Contains(flags, LsfMPTCanEscrow),
		LsfMPTCanTrade:                   flag.Contains(flags, LsfMPTCanTrade),
		LsfMPTCanTransfer:                flag.Contains(flags, LsfMPTCanTransfer),
		LsfMPTCanClawback:                flag.Contains(flags, LsfMPTCanClawback),
		LsfMPTCanHoldConfidentialBalance: flag.Contains(flags, LsfMPTCanHoldConfidentialBalance),
	}
}

// MPTokenIssuanceImmutableFlags represents the parsed boolean immutability flags (XLS-94)
// of an MPTokenIssuance ledger entry.
type MPTokenIssuanceImmutableFlags struct {
	LsifMPTCanLock                    bool `json:"lsifMPTCanLock,omitempty"`
	LsifMPTRequireAuth                bool `json:"lsifMPTRequireAuth,omitempty"`
	LsifMPTCanEscrow                  bool `json:"lsifMPTCanEscrow,omitempty"`
	LsifMPTCanTrade                   bool `json:"lsifMPTCanTrade,omitempty"`
	LsifMPTCanTransfer                bool `json:"lsifMPTCanTransfer,omitempty"`
	LsifMPTCanClawback                bool `json:"lsifMPTCanClawback,omitempty"`
	LsifMPTCanHoldConfidentialBalance bool `json:"lsifMPTCanHoldConfidentialBalance,omitempty"`
	LsifMPTMetadata                   bool `json:"lsifMPTMetadata,omitempty"`
	LsifMPTTransferFee                bool `json:"lsifMPTTransferFee,omitempty"`
}

// ParseMPTokenIssuanceImmutableFlags converts an MPTokenIssuance ImmutableFlags bitmask into
// a structured boolean view of the lsifMPT* flags.
func ParseMPTokenIssuanceImmutableFlags(flags uint32) MPTokenIssuanceImmutableFlags {
	return MPTokenIssuanceImmutableFlags{
		LsifMPTCanLock:                    flag.Contains(flags, LsifMPTCanLock),
		LsifMPTRequireAuth:                flag.Contains(flags, LsifMPTRequireAuth),
		LsifMPTCanEscrow:                  flag.Contains(flags, LsifMPTCanEscrow),
		LsifMPTCanTrade:                   flag.Contains(flags, LsifMPTCanTrade),
		LsifMPTCanTransfer:                flag.Contains(flags, LsifMPTCanTransfer),
		LsifMPTCanClawback:                flag.Contains(flags, LsifMPTCanClawback),
		LsifMPTCanHoldConfidentialBalance: flag.Contains(flags, LsifMPTCanHoldConfidentialBalance),
		LsifMPTMetadata:                   flag.Contains(flags, LsifMPTMetadata),
		LsifMPTTransferFee:                flag.Contains(flags, LsifMPTTransferFee),
	}
}
