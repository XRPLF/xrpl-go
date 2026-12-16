package subscribe

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// UnsubscribeOrderBook represents an order book subscription filter to stop receiving updates.
type UnsubscribeOrderBook struct {
	TakerGets ledger.Asset `json:"taker_gets"`
	TakerPays ledger.Asset `json:"taker_pays"`
	Both      bool         `json:"both,omitempty"`
	Domain    *string      `json:"domain,omitempty"`
}

// ############################################################################
// Request
// ############################################################################

// UnsubscribeRequest tells the server to stop sending messages for specific subscriptions.
type UnsubscribeRequest struct {
	common.BaseRequest
	Streams          []string               `json:"streams,omitempty"`
	Accounts         []types.Address        `json:"accounts,omitempty"`
	AccountsProposed []types.Address        `json:"accounts_proposed,omitempty"`
	Books            []UnsubscribeOrderBook `json:"books,omitempty"`
}

// Method returns the XRPL JSON-RPC method name for UnsubscribeRequest.
func (*UnsubscribeRequest) Method() string {
	return "unsubscribe"
}

// Validate ensures the UnsubscribeRequest is non-nil and its book asset selectors are well-formed.
func (r *UnsubscribeRequest) Validate() error {
	if r == nil {
		return streamtypes.ErrInvalidUnsubscribeRequest
	}
	for i, book := range r.Books {
		if err := common.ValidateBook(book.TakerGets, book.TakerPays); err != nil {
			return fmt.Errorf("books[%d]: %w", i, err)
		}
	}
	return nil
}

// APIVersion returns the XRPL API version for UnsubscribeRequest.
func (*UnsubscribeRequest) APIVersion() int {
	return version.RippledAPIV2
}

// ############################################################################
// Response
// ############################################################################

// UnsubscribeResponse is the expected response from the unsubscribe method.
type UnsubscribeResponse struct{}
