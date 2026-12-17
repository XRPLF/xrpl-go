package rpc

import (
	"context"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// PartialPaymentWarningID is the XRPL warning code attached to raw Response.Warnings
	// when a JSON tx, account_tx, or transaction_entry response contains a partial payment.
	// Because Clio servers also emit warning ID 2001 on every response, callers should use
	// HasPartialPayment or match both ID and PartialPaymentWarningMessage.
	PartialPaymentWarningID = clientinternal.PartialPaymentWarningID
	// PartialPaymentWarningMessage is the message paired with PartialPaymentWarningID.
	PartialPaymentWarningMessage = clientinternal.PartialPaymentWarningMessage
	// DefaultOrderbookLimit is the default per-side book_offers limit for GetOrderbook.
	DefaultOrderbookLimit = clientinternal.DefaultOrderbookLimit
)

// RequestAllOptions bounds [Client.RequestAll]. A zero MaxPages means no cap.
// A negative value returns [ErrInvalidMaxPages]. If more pages remain at
// the cap, the client returns the pages collected and [ErrMaxPagesExceeded].
type RequestAllOptions = clientinternal.RequestAllOptions

// Balance represents an XRP or issued currency balance returned by Client.GetBalances.
type Balance = clientinternal.Balance

// GetBalancesOptions selects a ledger, optional trust line Peer and total
// Limit for [Client.GetBalances]. Zero means no limit. A negative Limit
// returns [ErrInvalidLimit].
type GetBalancesOptions = clientinternal.GetBalancesOptions

// GetOrderbookOptions configures orderbook retrieval in Client.GetOrderbook.
type GetOrderbookOptions = clientinternal.GetOrderbookOptions

// Orderbook holds buy and sell offers returned by Client.GetOrderbook.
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
	return clientinternal.RequestNextPage(
		ctx,
		extractResponseMarker(resp),
		func(ctx context.Context, marker any) (XRPLResponse, error) {
			return c.requestWithOverlay(ctx, req, marker, 0)
		},
	)
}

// RequestAll fetches every page of req until the server stops returning a marker,
// without mutating req. Any Limit field on req is sent on each page as rippled's
// per-page limit, while opts.MaxPages bounds the total number of pages fetched.
// After the first page, if the response includes a numeric ledger_index, later pages
// pin that ledger_index unless req already specifies ledger_hash or a numeric
// ledger_index. RequestAll checks ctx cancellation before every page, guards against
// repeated markers with ErrPaginationLoop, and returns any pages collected so far
// alongside any error.
func (c *Client) RequestAll(
	ctx context.Context,
	req XRPLRequest,
	opts *RequestAllOptions,
) ([]XRPLResponse, error) {
	return clientinternal.RequestAll(
		ctx,
		opts,
		clientinternal.ExtractRequestMarker(req),
		func(ctx context.Context, marker any, pinnedLedger common.LedgerIndex) (XRPLResponse, error) {
			return c.requestWithOverlay(ctx, req, marker, pinnedLedger)
		},
		extractResponseMarker,
		extractResponseLedgerIndex,
	)
}

// GetBalances returns positive XRP holdings in XRP units followed by trust
// line balances. A Peer filter excludes XRP. MPT balances are not included.
// With nil options it reads the validated ledger and follows all pages.
func (c *Client) GetBalances(
	ctx context.Context,
	address types.Address,
	opts *GetBalancesOptions,
) ([]Balance, error) {
	return clientinternal.GetBalances(ctx, c.requestResultFunc(), address, opts)
}

// GetOrderbook fetches both sides of the orderbook for the (base, counter) pair:
// Buy is the forward book_offers(taker_pays: base, taker_gets: counter) response and
// Sell is the reverse book_offers(taker_pays: counter, taker_gets: base) response,
// preserving rippled's ascending quality order. Positive opts.Limit values are forwarded
// directly to book_offers without client-side clamping (non-admin rippled servers clamp
// book_offers limits to 1-100); when opts.Limit is 0, DefaultOrderbookLimit is requested.
func (c *Client) GetOrderbook(
	ctx context.Context,
	base ledger.Asset,
	counter ledger.Asset,
	opts *GetOrderbookOptions,
) (*Orderbook, error) {
	return clientinternal.GetOrderbook(ctx, c.requestResultFunc(), base, counter, opts)
}

// HasPartialPayment reports whether a Payment sets tfPartialPayment and its
// delivered amount differs from DeliverMax or Amount, including "unavailable".
// It ignores failed transactions and missing delivery data. Check validation
// and TransactionResult separately before using the delivered amount.
func HasPartialPayment(tx transaction.FlatTransaction, meta any) bool {
	return clientinternal.HasPartialPayment(tx, meta)
}

// DetectPartialPaymentWarning returns a partial payment warning (ID 2001) if tx and meta
// represent a partial payment, or nil otherwise.
func DetectPartialPaymentWarning(tx transaction.FlatTransaction, meta any) *XRPLResponseWarning {
	return clientinternal.DetectPartialPaymentWarning(tx, meta)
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

func extractResponseLedgerIndex(resp XRPLResponse) common.LedgerIndex {
	if resp == nil {
		return 0
	}
	switch r := resp.(type) {
	case *Response:
		if r == nil {
			return 0
		}
		return clientinternal.ExtractResponseLedgerIndex(r.Result)
	case Response:
		return clientinternal.ExtractResponseLedgerIndex(r.Result)
	default:
		var payload struct {
			LedgerIndex common.LedgerIndex `json:"ledger_index"`
		}
		if err := resp.GetResult(&payload); err != nil {
			return 0
		}
		return payload.LedgerIndex
	}
}
