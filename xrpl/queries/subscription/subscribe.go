// Package subscribe contains subscription functionality for XRPL streams.
package subscribe

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// Request requests periodic notifications from the server when certain events happen.
type Request struct {
	common.BaseRequest
	Streams          []string                `json:"streams,omitempty"`
	Accounts         []types.Address         `json:"accounts,omitempty"`
	AccountsProposed []types.Address         `json:"accounts_proposed,omitempty"`
	Books            []streamtypes.OrderBook `json:"books,omitempty"`
	URL              string                  `json:"url,omitempty"`
	URLUsername      string                  `json:"url_username,omitempty"`
	URLPassword      string                  `json:"url_password,omitempty"`
}

// Method returns the XRPL JSON-RPC method name for Request.
func (*Request) Method() string {
	return "subscribe"
}

// Validate ensures the Request book asset selectors are well-formed.
func (r *Request) Validate() error {
	for i, book := range r.Books {
		if err := common.ValidateBook(book.TakerGets, book.TakerPays); err != nil {
			return fmt.Errorf("books[%d]: %w", i, err)
		}
	}
	return nil
}

// APIVersion returns the XRPL API version for Request.
func (*Request) APIVersion() int {
	return version.RippledAPIV2
}

// ############################################################################
// Response
// ############################################################################

// Response acknowledges a subscription. An initial book snapshot can
// include Offers or separate Bids and Asks. These are book offers with
// optional funded amounts. Later updates arrive as stream notifications.
type Response struct {
	LoadBase         uint                  `json:"load_base,omitempty"`
	LoadFactor       uint                  `json:"load_factor,omitempty"`
	Random           string                `json:"random,omitempty"`
	ServerStatus     string                `json:"server_status,omitempty"`
	HostID           string                `json:"hostid,omitempty"`
	FeeBase          uint                  `json:"fee_base,omitempty"`
	FeeRef           uint                  `json:"fee_ref,omitempty"`
	LedgerHash       common.LedgerHash     `json:"ledger_hash,omitempty"`
	LedgerIndex      common.LedgerIndex    `json:"ledger_index,omitempty"`
	LedgerTime       uint64                `json:"ledger_time,omitempty"`
	NetworkID        *uint32               `json:"network_id,omitempty"`
	ReserveBase      uint                  `json:"reserve_base,omitempty"`
	ReserveInc       uint                  `json:"reserve_inc,omitempty"`
	ValidatedLedgers string                `json:"validated_ledgers,omitempty"`
	Offers           []pathtypes.BookOffer `json:"offers,omitzero"`
	Bids             []pathtypes.BookOffer `json:"bids,omitzero"`
	Asks             []pathtypes.BookOffer `json:"asks,omitzero"`
}
