package ledger

import (
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// LsfMPTCanLock if set, indicates that the issuer can lock an individual balance or all balances of this MPT.
	// If not set, the MPT cannot be locked in any way.
	LsfMPTCanLock uint32 = 0x00000002
	// LsfMPTRequireAuth if set, indicates that individual holders must be authorized. This enables issuers to limit who can hold their assets.
	LsfMPTRequireAuth uint32 = 0x00000004
	// LsfMPTCanEscrow if set, indicates that individual holders can place their balances into an escrow.
	LsfMPTCanEscrow uint32 = 0x00000008
	// LsfMPTCanTrade if set, indicates that individual holders can trade their balances using the XRP Ledger DEX or AMM.
	LsfMPTCanTrade uint32 = 0x00000010
	// LsfMPTCanTransfer if set, indicates that tokens held by non-issuers can be transferred to other accounts.
	// If not set, indicates that tokens held by non-issuers cannot be transferred except back to the issuer; this enables use cases such as store credit.
	LsfMPTCanTransfer uint32 = 0x00000020
	// LsfMPTCanClawback if set, indicates that the issuer may use the Clawback transaction to claw back value from individual holders.
	LsfMPTCanClawback uint32 = 0x00000040
	// LsfMPTCanHoldConfidentialBalance if set, indicates that holders can hold confidential balances.
	LsfMPTCanHoldConfidentialBalance uint32 = 0x00000080
)

// Ledger-state immutable flags for MPTokenIssuance.
const (
	// LsifMPTCanLock indicates that CanLock can no longer be enabled.
	LsifMPTCanLock uint32 = 0x00000002
	// LsifMPTRequireAuth indicates that RequireAuth can no longer be enabled.
	LsifMPTRequireAuth uint32 = 0x00000004
	// LsifMPTCanEscrow indicates that CanEscrow can no longer be enabled.
	LsifMPTCanEscrow uint32 = 0x00000008
	// LsifMPTCanTrade indicates that CanTrade can no longer be enabled.
	LsifMPTCanTrade uint32 = 0x00000010
	// LsifMPTCanTransfer indicates that CanTransfer can no longer be enabled.
	LsifMPTCanTransfer uint32 = 0x00000020
	// LsifMPTCanClawback indicates that CanClawback can no longer be enabled.
	LsifMPTCanClawback uint32 = 0x00000040
	// LsifMPTCanHoldConfidentialBalance indicates that confidential balances can no longer be enabled.
	LsifMPTCanHoldConfidentialBalance uint32 = 0x00000080
	// LsifMPTMetadata indicates that MPTokenMetadata can no longer be changed.
	LsifMPTMetadata uint32 = 0x00010000
	// LsifMPTTransferFee indicates that TransferFee can no longer be changed.
	LsifMPTTransferFee uint32 = 0x00020000
)

// An MPTokenIssuance entry represents a single MPT issuance and holds data associated with the issuance itself.
// You can create an MPTokenIssuance using an MPTokenIssuanceCreate transaction, and can delete it with an MPTokenIssuanceDestroy transaction.
type MPTokenIssuance struct {
	// The unique ID for this ledger entry. In JSON, this field is represented with different names depending on the
	// context and API method. (Note, even though this is specified as "optional" in the code, every ledger entry
	// should have one unless it's legacy data from very early in the XRP Ledger's history.)
	Index types.Hash256 `json:"index,omitempty"`
	// The type of ledger entry.
	LedgerEntryType EntryType
	// Set of bit-flags for this ledger entry.
	Flags uint32
	// The address of the account that controls both the issuance amounts and characteristics of a particular fungible token.
	Issuer types.Address
	// Where to put the decimal place when displaying amounts of this MPT.
	// More formally, the asset scale is a non-negative integer (0, 1, 2, …) such that one standard unit equals 10^(-scale) of a corresponding fractional unit.
	// For example, if a US Dollar Stablecoin has an asset scale of 2, then 1 unit of that MPT would equal 0.01 US Dollars.
	// This indicates to how many decimal places the MPT can be subdivided. The default is 0, meaning that the MPT cannot be divided into smaller than 1 unit.
	AssetScale uint8 `json:",omitempty"`
	// The maximum number of MPTs that can exist at one time, represented as an unsigned integer string. If omitted, the maximum is currently limited to 2^63-1.
	MaximumAmount string `json:",omitempty"`
	// The total amount of MPTs of this issuance currently in circulation, represented as an unsigned integer string. This value increases when the issuer sends MPTs to a non-issuer, and decreases whenever the issuer receives MPTs.
	OutstandingAmount string
	// This value specifies the fee, in tenths of a basis point, charged by the issuer for secondary sales of the token, if such sales are allowed at all.
	// Valid values for this field are between 0 and 50,000 inclusive. A value of 1 is equivalent to 1/10 of a basis point or 0.001%, allowing transfer rates between 0% and 50%.
	// A TransferFee of 50,000 corresponds to 50%. The default value for this field is 0. Any decimals in the transfer fee are rounded down.
	// The fee can be rounded down to zero if the payment is small. Issuers should make sure that their MPT's AssetScale is large enough.
	TransferFee uint16 `json:",omitempty"`
	// Arbitrary metadata about this issuance, in hex format. The limit for this field is 1024 bytes.
	MPTokenMetadata string `json:",omitempty"`
	// A hexadecimal hint indicating which page of the owner directory links to this entry, in case the directory consists of multiple pages.
	OwnerNode string
	// The identifying hash of the transaction that most recently modified this entry.
	PreviousTxnID types.Hash256
	// The index of the ledger that contains the transaction that most recently modified this object.
	PreviousTxnLgrSeq uint32
	// The Sequence (or Ticket) number of the transaction that created this issuance.
	// This helps to uniquely identify the issuance and distinguish it from any other later MPT issuances created by this account.
	Sequence uint32
	// The amount of tokens currently locked up (for example, in escrow or payment channels), represented as an unsigned integer string. (Requires the TokenEscrow amendment.)
	LockedAmount string `json:",omitempty"`
	// DomainID is the ledger entry ID of a permissioned domain that grants access to the MPT.
	DomainID string `json:",omitempty"`
	// ImmutableFlags indicates which issuance capabilities and fields can no longer change.
	ImmutableFlags uint32 `json:",omitempty"`
	// ReferenceHolding identifies the ledger entry that holds this issuance's reference balance.
	ReferenceHolding types.Hash256 `json:",omitempty"`
	// IssuerEncryptionKey is the issuer's compressed ElGamal public key for confidential balances.
	IssuerEncryptionKey string `json:",omitempty"`
	// AuditorEncryptionKey is an optional auditor's compressed ElGamal public key.
	AuditorEncryptionKey string `json:",omitempty"`
	// IssuerKeyEpoch is the key rotation epoch for the issuer's encryption key.
	// Omitted on the ledger when 0 (unrotated); present values are >= 1.
	IssuerKeyEpoch uint32 `json:",omitempty"`
	// AuditorKeyEpoch is the key rotation epoch for the auditor's encryption key.
	// Omitted on the ledger when 0 (unrotated); present values are >= 1.
	AuditorKeyEpoch uint32 `json:",omitempty"`
	// InitialIssuerEncryptionKey is the issuer ElGamal public key that was in use at epoch 0.
	InitialIssuerEncryptionKey string `json:",omitempty"`
	// ConfidentialOutstandingAmount is the total amount held in confidential balances.
	ConfidentialOutstandingAmount string `json:",omitempty"`
	// The account paying this object's owner reserve. Requires the Sponsor amendment.
	Sponsor types.Address `json:",omitempty"`
}

// EntryType returns the type of the ledger entry.
func (*MPTokenIssuance) EntryType() EntryType {
	return MPTokenIssuanceEntry
}

// SetLsfMPTLocked sets the LsfMPTLocked flag.
func (c *MPTokenIssuance) SetLsfMPTLocked() {
	c.Flags |= LsfMPTLocked
}

// SetLsfMPTCanLock sets the LsfMPTCanLock flag.
func (c *MPTokenIssuance) SetLsfMPTCanLock() {
	c.Flags |= LsfMPTCanLock
}

// SetLsfMPTRequireAuth sets the LsfMPTRequireAuth flag.
func (c *MPTokenIssuance) SetLsfMPTRequireAuth() {
	c.Flags |= LsfMPTRequireAuth
}

// SetLsfMPTCanEscrow sets the LsfMPTCanEscrow flag.
func (c *MPTokenIssuance) SetLsfMPTCanEscrow() {
	c.Flags |= LsfMPTCanEscrow
}

// SetLsfMPTCanTrade sets the LsfMPTCanTrade flag.
func (c *MPTokenIssuance) SetLsfMPTCanTrade() {
	c.Flags |= LsfMPTCanTrade
}

// SetLsfMPTCanTransfer sets the LsfMPTCanTransfer flag.
func (c *MPTokenIssuance) SetLsfMPTCanTransfer() {
	c.Flags |= LsfMPTCanTransfer
}

// SetLsfMPTCanClawback sets the LsfMPTCanClawback flag.
func (c *MPTokenIssuance) SetLsfMPTCanClawback() {
	c.Flags |= LsfMPTCanClawback
}

// SetLsfMPTCanHoldConfidentialBalance sets the confidential balance capability.
func (c *MPTokenIssuance) SetLsfMPTCanHoldConfidentialBalance() {
	c.Flags |= LsfMPTCanHoldConfidentialBalance
}
