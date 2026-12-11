package ledger

import "github.com/XRPLF/xrpl-go/xrpl/transaction/types"

const (
	// LsfMPTLocked if enabled, indicates that the MPT owned by this account is currently locked and cannot be used in any XRP transactions other than sending value back to the issuer.
	LsfMPTLocked uint32 = 0x00000001

	// LsfMPTAuthorized if set, indicates that the issuer has authorized the holder for the MPT. (Only applicable for allow-listing).
	// This flag can be set using a MPTokenAuthorize transaction; it can also be "un-set" using a MPTokenAuthorize transaction specifying the TfMPTUnauthorize flag.
	LsfMPTAuthorized uint32 = 0x00000002

	// LsfMPTAMM indicates that the MPToken belongs to an AMM pseudo-account.
	LsfMPTAMM uint32 = 0x00000004
)

// An MPToken entry tracks MPTs held by an account that is not the token issuer. You can create or delete an empty MPToken entry by sending an MPTokenAuthorize transaction.
// You can send and receive MPTs using several other transaction types including Payment and OfferCreate transactions.
type MPToken struct {
	// The unique ID for this ledger entry. In JSON, this field is represented with different names depending on the
	// context and API method. (Note, even though this is specified as "optional" in the code, every ledger entry
	// should have one unless it's legacy data from very early in the XRP Ledger's history.)
	Index types.Hash256 `json:"index,omitempty"`
	// The type of ledger entry.
	LedgerEntryType EntryType
	// Set of bit-flags for this ledger entry.
	Flags uint32
	// The owner (holder) of these MPTs.
	Account types.Address
	// 	The MPTokenIssuance identifier.
	MPTokenIssuanceID types.Hash192
	// The amount of tokens currently held by the owner, represented as an unsigned integer string. The minimum is 0 and the maximum is 2^63-1.
	MPTAmount string `json:",omitempty"`
	// The amount of tokens currently locked up (for example, in escrow or payment channels), represented as an unsigned integer string. (Requires the TokenEscrow amendment.)
	LockedAmount string `json:",omitempty"`
	// The identifying hash of the transaction that most recently modified this entry.
	PreviousTxnID types.Hash256
	// The sequence of the ledger that contains the transaction that most recently modified this object.
	PreviousTxnLgrSeq uint32
	// A hexadecimal hint indicating which page of the owner directory links to this entry, in case the directory consists of multiple pages.
	OwnerNode string
	// HolderEncryptionKey is the holder's compressed ElGamal public key.
	HolderEncryptionKey string `json:",omitempty"`
	// RecoveryKey is a compressed ElGamal public key authorized by the holder for key loss recovery.
	RecoveryKey string `json:",omitempty"`
	// IssuerMirrorEncryptionKey is the issuer ElGamal public key this holder's issuer mirror is encrypted under.
	IssuerMirrorEncryptionKey string `json:",omitempty"`
	// IssuerKeyMirrorEpoch is the issuer key epoch under which this holder's issuer mirror is encrypted.
	// Omitted on the ledger when 0 (unrotated); present values are >= 1.
	IssuerKeyMirrorEpoch uint32 `json:",omitempty"`
	// AuditorKeyMirrorEpoch is the auditor key epoch under which this holder's auditor mirror is encrypted.
	// Omitted on the ledger when 0 (unrotated); present values are >= 1.
	AuditorKeyMirrorEpoch uint32 `json:",omitempty"`
	// IssuerEncryptedBalance is the confidential balance encrypted for the issuer.
	IssuerEncryptedBalance string `json:",omitempty"`
	// AuditorEncryptedBalance is the confidential balance encrypted for an optional auditor.
	AuditorEncryptedBalance string `json:",omitempty"`
	// ConfidentialBalanceInbox contains pending incoming confidential amounts.
	ConfidentialBalanceInbox string `json:",omitempty"`
	// ConfidentialBalanceSpending contains the confidential amount available to spend.
	ConfidentialBalanceSpending string `json:",omitempty"`
	// ConfidentialBalanceVersion changes when the confidential spending balance changes.
	ConfidentialBalanceVersion uint32 `json:",omitempty"`
	// The account paying this object's owner reserve. Requires the Sponsor amendment.
	Sponsor types.Address `json:",omitempty"`
}

// EntryType returns the type of the ledger entry.
func (*MPToken) EntryType() EntryType {
	return MPTokenEntry
}

// SetLsfMPTLocked sets the LsfMPTLocked flag.
func (c *MPToken) SetLsfMPTLocked() {
	c.Flags |= LsfMPTLocked
}

// SetLsfMPTAuthorized sets the LsfMPTAuthorized flag.
func (c *MPToken) SetLsfMPTAuthorized() {
	c.Flags |= LsfMPTAuthorized
}

// SetLsfMPTAMM sets the LsfMPTAMM flag.
func (c *MPToken) SetLsfMPTAMM() {
	c.Flags |= LsfMPTAMM
}
