package client

import (
	"context"
	"testing"

	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/stretchr/testify/require"
)

func TestGetOrderbook(t *testing.T) {
	xrp := ledger.Asset{Currency: "XRP"}
	usd := ledger.Asset{Currency: "USD", Issuer: "rIssuer"}
	domain := "0000000000000000000000000000000000000000000000000000000000000001"

	t.Run("splits buy and sell, sorts by exact rational quality, and applies limit", func(t *testing.T) {
		calls := 0
		reqFn := func(_ context.Context, req Request, result any) error {
			r, ok := req.(*path.BookOffersRequest)
			require.True(t, ok)
			require.Equal(t, common.Validated, r.LedgerIndex)
			require.Equal(t, minOrderbookLimit, r.Limit) // clamped from user limit 2 to 10
			require.Equal(t, &domain, r.Domain)
			calls++
			if calls == 1 {
				require.Equal(t, xrp, r.TakerPays)
				require.Equal(t, usd, r.TakerGets)
				*result.(*path.BookOffersResponse) = path.BookOffersResponse{
					Offers: []pathtypes.BookOffer{
						// Precision beyond float64 (53 bits ~ 15-17 digits):
						// float64 cannot distinguish 1.00000000000000002 from 1.00000000000000001.
						{Sequence: 2, Flags: 0, Quality: "1.00000000000000002"},
						{Sequence: 1, Flags: 0, Quality: "1.00000000000000001"},
						{Sequence: 3, Flags: ledger.LsfSell, Quality: "2e-9"},
					},
				}
				return nil
			}
			require.Equal(t, usd, r.TakerPays)
			require.Equal(t, xrp, r.TakerGets)
			*result.(*path.BookOffersResponse) = path.BookOffersResponse{
				Offers: []pathtypes.BookOffer{
					{Sequence: 4, Flags: 0, Quality: "0.5"},
					{Sequence: 5, Flags: ledger.LsfSell, Quality: "1e-9"},
					{Sequence: 6, Flags: ledger.LsfSell, Quality: "3e-9"},
				},
			}
			return nil
		}

		book, err := GetOrderbook(context.Background(), reqFn, xrp, usd, &GetOrderbookOptions{
			Limit:  2,
			Domain: &domain,
		})
		require.NoError(t, err)
		require.Equal(t, 2, calls)
		require.Len(t, book.Buy, 2)
		require.Equal(t, uint32(4), book.Buy[0].Sequence) // 0.5
		require.Equal(t, uint32(1), book.Buy[1].Sequence) // 1.00000000000000001 (beats 1.00000000000000002)

		require.Len(t, book.Sell, 2)
		require.Equal(t, uint32(5), book.Sell[0].Sequence) // 1e-9
		require.Equal(t, uint32(3), book.Sell[1].Sequence) // 2e-9
	})

	t.Run("default limit is 20 and empty quality sorts as zero", func(t *testing.T) {
		calls := 0
		reqFn := func(_ context.Context, req Request, result any) error {
			r := req.(*path.BookOffersRequest)
			require.Equal(t, DefaultOrderbookLimit, r.Limit)
			calls++
			if calls == 1 {
				*result.(*path.BookOffersResponse) = path.BookOffersResponse{
					Offers: []pathtypes.BookOffer{
						{Sequence: 10, Flags: 0, Quality: "5"},
						{Sequence: 11, Flags: 0, Quality: ""},
					},
				}
			}
			return nil
		}

		book, err := GetOrderbook(context.Background(), reqFn, xrp, usd, nil)
		require.NoError(t, err)
		require.Equal(t, 2, calls)
		require.Len(t, book.Buy, 2)
		require.Equal(t, uint32(11), book.Buy[0].Sequence)
		require.Equal(t, uint32(10), book.Buy[1].Sequence)
		require.Empty(t, book.Sell)
	})

	t.Run("large limit clamps server request to 400 and unparseable qualities sort deterministically last", func(t *testing.T) {
		calls := 0
		reqFn := func(_ context.Context, req Request, result any) error {
			r := req.(*path.BookOffersRequest)
			require.Equal(t, maxOrderbookLimit, r.Limit)
			calls++
			if calls == 1 {
				*result.(*path.BookOffersResponse) = path.BookOffersResponse{
					Offers: []pathtypes.BookOffer{
						{Sequence: 1, Flags: 0, Quality: "not-a-number"},
						{Sequence: 2, Flags: 0, Quality: "3"},
						{Sequence: 3, Flags: 0, Quality: "NaN"},
						{Sequence: 4, Flags: 0, Quality: "1"},
					},
				}
				return nil
			}
			*result.(*path.BookOffersResponse) = path.BookOffersResponse{
				Offers: []pathtypes.BookOffer{
					{Sequence: 5, Flags: 0, Quality: "2"},
				},
			}
			return nil
		}

		book, err := GetOrderbook(context.Background(), reqFn, xrp, usd, &GetOrderbookOptions{Limit: 500})
		require.NoError(t, err)
		require.Len(t, book.Buy, 5)
		require.Equal(t, []uint32{4, 5, 2, 1, 3}, []uint32{
			book.Buy[0].Sequence,
			book.Buy[1].Sequence,
			book.Buy[2].Sequence,
			book.Buy[3].Sequence,
			book.Buy[4].Sequence,
		})
	})

	t.Run("pins validated ledger_index from forward response on reverse call", func(t *testing.T) {
		var seenSpecs []common.LedgerSpecifier
		calls := 0
		reqFn := func(_ context.Context, req Request, result any) error {
			r := req.(*path.BookOffersRequest)
			seenSpecs = append(seenSpecs, r.LedgerIndex)
			calls++
			if calls == 1 {
				*result.(*path.BookOffersResponse) = path.BookOffersResponse{
					LedgerIndex: common.LedgerIndex(98765),
					Offers:      []pathtypes.BookOffer{{Sequence: 1, Flags: 0, Quality: "1"}},
				}
				return nil
			}
			*result.(*path.BookOffersResponse) = path.BookOffersResponse{
				LedgerIndex: common.LedgerIndex(98765),
				Offers:      []pathtypes.BookOffer{{Sequence: 2, Flags: ledger.LsfSell, Quality: "2"}},
			}
			return nil
		}

		book, err := GetOrderbook(context.Background(), reqFn, xrp, usd, nil)
		require.NoError(t, err)
		require.Len(t, book.Buy, 1)
		require.Len(t, book.Sell, 1)
		require.Equal(t, []common.LedgerSpecifier{
			common.Validated,
			common.LedgerIndex(98765),
		}, seenSpecs)
	})

	t.Run("negative limit returns ErrInvalidLimit", func(t *testing.T) {
		book, err := GetOrderbook(context.Background(), nil, xrp, usd, &GetOrderbookOptions{Limit: -5})
		require.ErrorIs(t, err, ErrInvalidLimit)
		require.Nil(t, book)
	})

	t.Run("canceled context stops immediately", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		book, err := GetOrderbook(ctx, nil, xrp, usd, nil)
		require.ErrorIs(t, err, context.Canceled)
		require.Nil(t, book)
	})
}
