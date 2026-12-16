package client

import (
	"context"

	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// DefaultOrderbookLimit is the default per-side book_offers limit when GetOrderbookOptions.Limit is 0.
	DefaultOrderbookLimit = 20
)

// GetOrderbookOptions configures orderbook retrieval in GetOrderbook.
// A nil *GetOrderbookOptions queries the validated ledger with DefaultOrderbookLimit.
// Positive Limit values are passed directly to rippled's book_offers request;
// non-admin rippled servers clamp book_offers limits to 1-100.
type GetOrderbookOptions struct {
	LedgerHash  common.LedgerHash
	LedgerIndex common.LedgerSpecifier
	Limit       int
	Taker       types.Address
	Domain      *string
}

// Orderbook holds the buy and sell sides for a (base, counter) currency pair.
// Buy contains offers from book_offers(taker_pays: base, taker_gets: counter) (makers buying base with counter).
// Sell contains offers from book_offers(taker_pays: counter, taker_gets: base) (makers selling base for counter).
// Each side preserves rippled's ascending quality order (closest to mid-market first).
type Orderbook struct {
	Buy  []pathtypes.BookOffer `json:"buy"`
	Sell []pathtypes.BookOffer `json:"sell"`
}

// GetOrderbook fetches both sides of the orderbook for the (base, counter) pair:
// Buy is the forward book_offers(taker_pays: base, taker_gets: counter) response, and
// Sell is the reverse book_offers(taker_pays: counter, taker_gets: base) response.
// Positive opts.Limit values are forwarded directly to book_offers without client-side
// clamping (non-admin rippled servers clamp book_offers limits to 1-100); when opts.Limit
// is 0, DefaultOrderbookLimit is requested per side.
func GetOrderbook(
	ctx context.Context,
	requestResult RequestResultFunc,
	base ledger.Asset,
	counter ledger.Asset,
	opts *GetOrderbookOptions,
) (*Orderbook, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var cfg GetOrderbookOptions
	if opts != nil {
		cfg = *opts
	}
	if cfg.Limit < 0 {
		return nil, ErrInvalidLimit
	}
	if cfg.Limit == 0 {
		cfg.Limit = DefaultOrderbookLimit
	}
	if cfg.LedgerIndex == nil && cfg.LedgerHash == "" {
		cfg.LedgerIndex = common.Validated
	}

	fetch := func(ctx context.Context, pays, gets ledger.Asset) (path.BookOffersResponse, error) {
		var resp path.BookOffersResponse
		if err := requestResult(ctx, &path.BookOffersRequest{
			TakerPays:   pays,
			TakerGets:   gets,
			Taker:       cfg.Taker,
			LedgerHash:  cfg.LedgerHash,
			LedgerIndex: cfg.LedgerIndex,
			Limit:       cfg.Limit,
			Domain:      cfg.Domain,
		}, &resp); err != nil {
			return path.BookOffersResponse{}, err
		}
		return resp, nil
	}

	buyResp, err := fetch(ctx, base, counter)
	if err != nil {
		return nil, err
	}
	cfg.LedgerIndex = pinLedgerSpecifier(cfg.LedgerHash, cfg.LedgerIndex, buyResp.LedgerIndex)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	sellResp, err := fetch(ctx, counter, base)
	if err != nil {
		return nil, err
	}

	return &Orderbook{
		Buy:  truncateBookOffers(buyResp.Offers, cfg.Limit),
		Sell: truncateBookOffers(sellResp.Offers, cfg.Limit),
	}, nil
}

func truncateBookOffers(offers []pathtypes.BookOffer, limit int) []pathtypes.BookOffer {
	if len(offers) == 0 {
		return make([]pathtypes.BookOffer, 0)
	}
	if limit > 0 && len(offers) > limit {
		return offers[:limit]
	}
	return offers
}
