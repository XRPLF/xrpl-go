package v1

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ObjectType defines the type of ledger object for the account_objects request.
type ObjectType string

const (
	// AccountObject represents a ledger object of type 'account'.
	AccountObject ObjectType = "account"
	// AMMObject represents a ledger object of type 'amm'.
	AMMObject ObjectType = "amm"
	// CheckObject represents a ledger object of type 'check'.
	CheckObject ObjectType = "check"
	// CredentialObject represents a ledger object of type 'credential'.
	CredentialObject ObjectType = "credential"
	// DelegateObject represents a ledger object of type 'delegate'.
	DelegateObject ObjectType = "delegate"
	// DepositPreauthObject represents a ledger object of type 'deposit_preauth'.
	DepositPreauthObject ObjectType = "deposit_preauth"
	// DIDObject represents a ledger object of type 'did'.
	DIDObject ObjectType = "did"
	// EscrowObject represents a ledger object of type 'escrow'.
	EscrowObject ObjectType = "escrow"
	// LoanObject represents a ledger object of type 'loan'.
	LoanObject ObjectType = "loan"
	// LoanBrokerObject represents a ledger object of type 'loan_broker'.
	LoanBrokerObject ObjectType = "loan_broker"
	// MPTokenObject represents a ledger object of type 'mptoken'.
	MPTokenObject ObjectType = "mptoken"
	// MPTIssuanceObject represents a ledger object of type 'mpt_issuance'.
	MPTIssuanceObject ObjectType = "mpt_issuance"
	// NFTOfferObject represents a ledger object of type 'nft_offer'.
	NFTOfferObject ObjectType = "nft_offer"
	// NFTokenPageObject represents a ledger object of type 'nft_page'.
	NFTokenPageObject ObjectType = "nft_page"
	// OfferObject represents a ledger object of type 'offer'.
	OfferObject ObjectType = "offer"
	// OracleObject represents a ledger object of type 'oracle'.
	OracleObject ObjectType = "oracle"
	// PaymentChannelObject represents a ledger object of type 'payment_channel'.
	PaymentChannelObject ObjectType = "payment_channel"
	// PermissionedDomainObject represents a ledger object of type 'permissioned_domain'.
	PermissionedDomainObject ObjectType = "permissioned_domain"
	// SignerListObject represents a ledger object of type 'signer_list'.
	SignerListObject ObjectType = "signer_list"
	// SponsorshipObject represents a ledger object of type 'sponsorship'.
	SponsorshipObject ObjectType = "sponsorship"
	// StateObject represents a ledger object of type 'state'.
	StateObject ObjectType = "state"
	// TicketObject represents a ledger object of type 'ticket'.
	TicketObject ObjectType = "ticket"
	// VaultObject represents a ledger object of type 'vault'.
	VaultObject ObjectType = "vault"
)

// ############################################################################
// Request
// ############################################################################

// ObjectsRequest returns raw ledger objects owned by an account.
type ObjectsRequest struct {
	common.BaseRequest
	Account types.Address `json:"account"`
	Type    ObjectType    `json:"type,omitempty"`
	// Sponsored filters sponsored (true) or unsponsored (false) objects. Nil includes both.
	Sponsored            *bool                  `json:"sponsored,omitempty"`
	DeletionBlockersOnly bool                   `json:"deletion_blockers_only,omitempty"`
	LedgerHash           common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex          common.LedgerSpecifier `json:"ledger_index,omitempty"`
	Limit                int                    `json:"limit,omitempty"`
	Marker               any                    `json:"marker,omitempty"`
}

// Method returns the JSON-RPC method name for ObjectsRequest.
func (*ObjectsRequest) Method() string {
	return "account_objects"
}

// APIVersion returns the Rippled API version for ObjectsRequest.
func (*ObjectsRequest) APIVersion() int {
	return version.RippledAPIV1
}

// Validate checks the ObjectsRequest parameters for validity.
// TODO implement v2
func (*ObjectsRequest) Validate() error {
	return nil
}

// ############################################################################
// Response
// ############################################################################

// ObjectsResponse is the response returned by the account_objects method.
type ObjectsResponse struct {
	Account            types.Address             `json:"account"`
	AccountObjects     []ledger.FlatLedgerObject `json:"account_objects"`
	LedgerHash         common.LedgerHash         `json:"ledger_hash,omitempty"`
	LedgerIndex        common.LedgerIndex        `json:"ledger_index,omitempty"`
	LedgerCurrentIndex common.LedgerIndex        `json:"ledger_current_index,omitempty"`
	Limit              int                       `json:"limit,omitempty"`
	Marker             any                       `json:"marker,omitempty"`
	Validated          bool                      `json:"validated,omitempty"`
}
