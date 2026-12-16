package websocket

import (
	"context"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/websocket/interfaces"
)

const (
	// PartialPaymentWarningID is the XRPL warning code attached to ClientResponse.Warnings
	// when a tx, account_tx, or transaction_entry response contains a partial payment.
	PartialPaymentWarningID = clientinternal.PartialPaymentWarningID
	// PartialPaymentWarningMessage is the message paired with PartialPaymentWarningID.
	PartialPaymentWarningMessage = clientinternal.PartialPaymentWarningMessage
	// DefaultOrderbookLimit is the default per-side book_offers limit for GetOrderbook.
	DefaultOrderbookLimit = clientinternal.DefaultOrderbookLimit
)

// RequestAllOptions configures multi-page collection in Client.RequestAll.
type RequestAllOptions = clientinternal.RequestAllOptions

// Balance represents an XRP or issued currency balance returned by Client.GetBalances.
type Balance = clientinternal.Balance

// GetBalancesOptions configures account balance retrieval in Client.GetBalances.
type GetBalancesOptions = clientinternal.GetBalancesOptions

// GetOrderbookOptions configures orderbook retrieval in Client.GetOrderbook.
type GetOrderbookOptions = clientinternal.GetOrderbookOptions

// Orderbook holds buy and sell offers returned by Client.GetOrderbook.
type Orderbook = clientinternal.Orderbook

// HasNextPage reports whether resp contains a non-empty pagination marker.
func HasNextPage(resp *ClientResponse) bool {
	return clientinternal.HasMarker(extractResponseMarker(resp))
}

// RequestNextPage sends req with the pagination marker from resp without mutating req.
// It returns ErrNoNextPage if resp does not contain a marker.
func (c *Client) RequestNextPage(
	ctx context.Context,
	req interfaces.Request,
	resp *ClientResponse,
) (*ClientResponse, error) {
	if clientinternal.IsNilRequest(req) {
		return nil, clientinternal.ValidateRequest(req)
	}
	return clientinternal.RequestNextPage(
		ctx,
		extractResponseMarker(resp),
		func(ctx context.Context, marker any) (*ClientResponse, error) {
			return c.requestWithMarker(ctx, req, marker)
		},
	)
}

// RequestAll fetches every page of req until the server stops returning a marker,
// without mutating req. Any Limit field on req applies per page (XRPL wire semantics),
// while opts.MaxPages bounds the total number of pages fetched (contrasting with
// xrpl.js's total-item limit). It checks ctx cancellation before every page, guards
// against repeated markers with ErrPaginationLoop, and returns the partial pages
// collected so far alongside ErrMaxPagesExceeded when opts.MaxPages is exceeded.
func (c *Client) RequestAll(
	ctx context.Context,
	req interfaces.Request,
	opts *RequestAllOptions,
) ([]*ClientResponse, error) {
	if clientinternal.IsNilRequest(req) {
		return nil, clientinternal.ValidateRequest(req)
	}
	return clientinternal.RequestAll(
		ctx,
		opts,
		clientinternal.ExtractRequestMarker(req),
		func(ctx context.Context, marker any) (*ClientResponse, error) {
			return c.requestWithMarker(ctx, req, marker)
		},
		extractResponseMarker,
	)
}

// GetBalances fetches an account's XRP balance (unless opts.Peer is set) and paginates
// all issued currency trustlines via account_lines.
func (c *Client) GetBalances(
	ctx context.Context,
	address types.Address,
	opts *GetBalancesOptions,
) ([]Balance, error) {
	return clientinternal.GetBalances(ctx, c.requestResultFunc(), address, opts)
}

// GetOrderbook fetches both forward and reverse book_offers for takerPays and takerGets,
// splits offers into buy and sell sides using LsfSell, sorts each side by exact rational
// quality, and applies opts.Limit when specified.
func (c *Client) GetOrderbook(
	ctx context.Context,
	takerPays ledger.Asset,
	takerGets ledger.Asset,
	opts *GetOrderbookOptions,
) (*Orderbook, error) {
	return clientinternal.GetOrderbook(ctx, c.requestResultFunc(), takerPays, takerGets, opts)
}

// HasPartialPayment reports whether tx and meta represent a succeeded partial payment
// whose delivered_amount differs from the transaction's DeliverMax/Amount.
func HasPartialPayment(tx transaction.FlatTransaction, meta any) bool {
	return clientinternal.HasPartialPayment(tx, meta)
}

// DetectPartialPaymentWarning returns a partial payment warning (ID 2001) if tx and meta
// represent a partial payment, or nil otherwise.
func DetectPartialPaymentWarning(tx transaction.FlatTransaction, meta any) *ResponseWarning {
	return clientinternal.DetectPartialPaymentWarning(tx, meta)
}

func extractResponseMarker(resp *ClientResponse) any {
	if resp == nil || resp.Result == nil {
		return nil
	}
	return resp.Result["marker"]
}
