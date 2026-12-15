package client

import (
	"context"
	"math/big"
	"slices"

	"github.com/XRPLF/xrpl-go/xrpl/internal/decimal"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// DefaultOrderbookLimit is the default per-side book_offers limit when GetOrderbookOptions.Limit is 0.
	DefaultOrderbookLimit = 20

	minOrderbookLimit = 10
	maxOrderbookLimit = 400
)

// GetOrderbookOptions configures orderbook retrieval in GetOrderbook.
// A nil *GetOrderbookOptions queries the validated ledger with DefaultOrderbookLimit.
type GetOrderbookOptions struct {
	LedgerHash  common.LedgerHash
	LedgerIndex common.LedgerSpecifier
	Limit       int
	Taker       types.Address
	Domain      *string
}

// Orderbook holds buy and sell offers sorted by ascending quality (closest to mid-market first).
type Orderbook struct {
	Buy  []pathtypes.BookOffer `json:"buy"`
	Sell []pathtypes.BookOffer `json:"sell"`
}

// GetOrderbook fetches both forward and reverse book_offers for the given currency pair,
// splits offers into buy and sell sides using LsfSell, sorts each side by exact rational
// quality, and applies opts.Limit when specified.
func GetOrderbook(
	ctx context.Context,
	requestResult RequestResultFunc,
	takerPays ledger.Asset,
	takerGets ledger.Asset,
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

	userLimit := cfg.Limit
	if userLimit == 0 {
		cfg.Limit = DefaultOrderbookLimit
	} else {
		cfg.Limit = clampInt(userLimit, minOrderbookLimit, maxOrderbookLimit)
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

	forwardResp, err := fetch(ctx, takerPays, takerGets)
	if err != nil {
		return nil, err
	}
	cfg.LedgerIndex = pinLedgerSpecifier(cfg.LedgerHash, cfg.LedgerIndex, forwardResp.LedgerIndex)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	reverseResp, err := fetch(ctx, takerGets, takerPays)
	if err != nil {
		return nil, err
	}

	buy := make([]pathtypes.BookOffer, 0)
	sell := make([]pathtypes.BookOffer, 0)

	appendSeparated := func(offers []pathtypes.BookOffer) {
		for _, offer := range offers {
			if offer.Flags&ledger.LsfSell == 0 {
				buy = append(buy, offer)
			} else {
				sell = append(sell, offer)
			}
		}
	}
	appendSeparated(forwardResp.Offers)
	appendSeparated(reverseResp.Offers)

	buy = sortAndLimitBookOffers(buy, userLimit)
	sell = sortAndLimitBookOffers(sell, userLimit)

	return &Orderbook{
		Buy:  buy,
		Sell: sell,
	}, nil
}

func sortAndLimitBookOffers(offers []pathtypes.BookOffer, limit int) []pathtypes.BookOffer {
	slices.SortStableFunc(offers, compareBookOfferQuality)
	if limit > 0 && len(offers) > limit {
		return offers[:limit]
	}
	return offers
}

func compareBookOfferQuality(a, b pathtypes.BookOffer) int {
	qa, okA := parseOfferQuality(a.Quality)
	qb, okB := parseOfferQuality(b.Quality)
	switch {
	case okA && okB:
		return qa.Cmp(qb)
	case !okA && !okB:
		return 0
	case !okA:
		return 1
	default:
		return -1
	}
}

func parseOfferQuality(quality string) (*big.Rat, bool) {
	if quality == "" {
		return new(big.Rat), true
	}
	return decimal.ParseAmount(quality)
}
