package rpc

import (
	"context"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// DefaultOrderbookLimit is the default per-side book_offers limit used by GetOrderbook.
	DefaultOrderbookLimit = clientinternal.DefaultOrderbookLimit
	// PartialPaymentWarningID is the warning ID (2001) automatically attached to Response.Warnings
	// on raw Request/RequestContext/RequestNextPage/RequestAll calls for tx, account_tx, and
	// transaction_entry responses containing a partial payment. Typed wrappers decode result only;
	// use HasPartialPayment or DetectPartialPaymentWarning to check them.
	PartialPaymentWarningID = clientinternal.PartialPaymentWarningID
	// PartialPaymentWarningMessage is the warning message attached for a partial payment.
	PartialPaymentWarningMessage = clientinternal.PartialPaymentWarningMessage
)

// RequestAllOptions configures multi-page collection in RequestAll.
type RequestAllOptions = clientinternal.RequestAllOptions

// Balance represents an XRP or issued currency balance held by an account.
type Balance = clientinternal.Balance

// GetBalancesOptions configures account balance retrieval in GetBalances.
type GetBalancesOptions = clientinternal.GetBalancesOptions

// GetOrderbookOptions configures orderbook retrieval in GetOrderbook.
type GetOrderbookOptions = clientinternal.GetOrderbookOptions

// Orderbook holds buy and sell offers sorted by ascending quality.
type Orderbook = clientinternal.Orderbook

// HasNextPage reports whether resp contains a non-empty pagination marker.
func HasNextPage(resp XRPLResponse) bool {
	return clientinternal.HasMarker(extractResponseMarker(resp))
}

// RequestNextPage sends req with the pagination marker from resp without mutating req.
// It returns ErrNoNextPage if resp does not contain a marker.
func (c *Client) RequestNextPage(
	ctx context.Context,
	req XRPLRequest,
	resp XRPLResponse,
) (XRPLResponse, error) {
	if req == nil {
		return nil, ErrNilRequest
	}
	return clientinternal.RequestNextPage(
		ctx,
		extractResponseMarker(resp),
		func(ctx context.Context, marker any) (XRPLResponse, error) {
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
	req XRPLRequest,
	opts *RequestAllOptions,
) ([]XRPLResponse, error) {
	if req == nil {
		return nil, ErrNilRequest
	}
	return clientinternal.RequestAll(
		ctx,
		opts,
		func(ctx context.Context, marker any) (XRPLResponse, error) {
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
	takerPays pathtypes.BookOfferCurrency,
	takerGets pathtypes.BookOfferCurrency,
	opts *GetOrderbookOptions,
) (*Orderbook, error) {
	return clientinternal.GetOrderbook(
		ctx,
		func(
			ctx context.Context,
			pays pathtypes.BookOfferCurrency,
			gets pathtypes.BookOfferCurrency,
			reqOpts GetOrderbookOptions,
		) ([]pathtypes.BookOffer, error) {
			var resp path.BookOffersResponse
			if err := c.requestResult(ctx, &path.BookOffersRequest{
				TakerPays:   pays,
				TakerGets:   gets,
				Taker:       reqOpts.Taker,
				LedgerHash:  reqOpts.LedgerHash,
				LedgerIndex: reqOpts.LedgerIndex,
				Limit:       reqOpts.Limit,
				Domain:      reqOpts.Domain,
			}, &resp); err != nil {
				return nil, err
			}
			return resp.Offers, nil
		},
		takerPays,
		takerGets,
		opts,
	)
}

// HasPartialPayment reports whether tx and meta represent a succeeded partial payment
// whose delivered_amount differs from the transaction's DeliverMax/Amount.
func HasPartialPayment(tx transaction.FlatTransaction, meta any) bool {
	return clientinternal.HasPartialPayment(tx, meta)
}

// DetectPartialPaymentWarning returns a partial payment warning (ID 2001) if tx and meta
// represent a partial payment, or nil otherwise.
func DetectPartialPaymentWarning(tx transaction.FlatTransaction, meta any) *XRPLResponseWarning {
	if !clientinternal.HasPartialPayment(tx, meta) {
		return nil
	}
	return &XRPLResponseWarning{
		ID:      PartialPaymentWarningID,
		Message: PartialPaymentWarningMessage,
	}
}

func extractResponseMarker(resp XRPLResponse) any {
	if resp == nil {
		return nil
	}
	switch r := resp.(type) {
	case *Response:
		if r == nil {
			return nil
		}
		return r.Result["marker"]
	case Response:
		return r.Result["marker"]
	default:
		var payload struct {
			Marker any `json:"marker"`
		}
		if err := resp.GetResult(&payload); err != nil {
			return nil
		}
		return payload.Marker
	}
}

func attachPartialPaymentWarning(command string, resp *Response) {
	if resp == nil || !clientinternal.HasPartialPaymentInResponse(command, map[string]any(resp.Result)) {
		return
	}
	for _, w := range resp.Warnings {
		if w.ID == PartialPaymentWarningID {
			return
		}
	}
	resp.Warnings = append(resp.Warnings, XRPLResponseWarning{
		ID:      PartialPaymentWarningID,
		Message: PartialPaymentWarningMessage,
	})
}
