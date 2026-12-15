package client

import (
	"context"
	"testing"

	ledgerentry "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestGetBalances(t *testing.T) {
	t.Run("XRP and multi-page trustlines", func(t *testing.T) {
		infoCalls := 0
		linesCalls := 0
		reqFn := func(_ context.Context, req Request, result any) error {
			switch r := req.(type) {
			case *account.InfoRequest:
				infoCalls++
				require.Equal(t, types.Address("rAccount"), r.Account)
				require.Equal(t, common.Validated, r.LedgerIndex)
				*result.(*account.InfoResponse) = account.InfoResponse{
					AccountData: ledgerentry.AccountRoot{Balance: 12345678},
				}
			case *account.LinesRequest:
				linesCalls++
				require.Equal(t, types.Address("rAccount"), r.Account)
				require.Equal(t, common.Validated, r.LedgerIndex)
				if linesCalls == 1 {
					require.Nil(t, r.Marker)
					*result.(*account.LinesResponse) = account.LinesResponse{
						Lines: []accounttypes.TrustLine{
							{Account: "rIssuer1", Currency: "USD", Balance: "100.5"},
						},
						Marker: "page-2",
					}
				} else {
					require.Equal(t, "page-2", r.Marker)
					*result.(*account.LinesResponse) = account.LinesResponse{
						Lines: []accounttypes.TrustLine{
							{Account: "rIssuer2", Currency: "EUR", Balance: "50"},
						},
					}
				}
			default:
				t.Fatalf("unexpected request type %T", req)
			}
			return nil
		}

		got, err := GetBalances(context.Background(), reqFn, "rAccount", nil)
		require.NoError(t, err)
		require.Equal(t, 1, infoCalls)
		require.Equal(t, 2, linesCalls)
		require.Equal(t, []Balance{
			{Currency: "XRP", Value: "12.345678"},
			{Currency: "USD", Value: "100.5", Issuer: "rIssuer1"},
			{Currency: "EUR", Value: "50", Issuer: "rIssuer2"},
		}, got)
	})

	t.Run("peer filter skips account_info", func(t *testing.T) {
		reqFn := func(_ context.Context, req Request, result any) error {
			r, ok := req.(*account.LinesRequest)
			require.True(t, ok, "account_info must not be called when Peer is set")
			require.Equal(t, types.Address("rPeer"), r.Peer)
			require.Equal(t, common.LedgerHash("ABCD"), r.LedgerHash)
			require.Nil(t, r.LedgerIndex)
			*result.(*account.LinesResponse) = account.LinesResponse{
				Lines: []accounttypes.TrustLine{
					{Account: "rPeer", Currency: "USD", Balance: "42"},
				},
			}
			return nil
		}

		got, err := GetBalances(context.Background(), reqFn, "rAccount", &GetBalancesOptions{
			Peer:       "rPeer",
			LedgerHash: "ABCD",
		})
		require.NoError(t, err)
		require.Equal(t, []Balance{
			{Currency: "USD", Value: "42", Issuer: "rPeer"},
		}, got)
	})

	t.Run("limit caps returned balances and stops pagination", func(t *testing.T) {
		linesCalls := 0
		reqFn := func(_ context.Context, req Request, result any) error {
			switch r := req.(type) {
			case *account.InfoRequest:
				*result.(*account.InfoResponse) = account.InfoResponse{
					AccountData: ledgerentry.AccountRoot{Balance: 1000000},
				}
			case *account.LinesRequest:
				linesCalls++
				require.Equal(t, 10, r.Limit) // clamped to minAccountLinesLimit
				*result.(*account.LinesResponse) = account.LinesResponse{
					Lines: []accounttypes.TrustLine{
						{Account: "rIss1", Currency: "USD", Balance: "10"},
						{Account: "rIss2", Currency: "EUR", Balance: "20"},
					},
					Marker: "should-not-fetch",
				}
			}
			return nil
		}

		got, err := GetBalances(context.Background(), reqFn, "rAccount", &GetBalancesOptions{Limit: 2})
		require.NoError(t, err)
		require.Equal(t, 1, linesCalls)
		require.Equal(t, []Balance{
			{Currency: "XRP", Value: "1"},
			{Currency: "USD", Value: "10", Issuer: "rIss1"},
		}, got)
	})

	t.Run("negative limit returns ErrInvalidLimit", func(t *testing.T) {
		got, err := GetBalances(context.Background(), nil, "rAccount", &GetBalancesOptions{Limit: -1})
		require.ErrorIs(t, err, ErrInvalidLimit)
		require.Nil(t, got)
	})

	t.Run("repeated marker returns ErrPaginationLoop", func(t *testing.T) {
		reqFn := func(_ context.Context, req Request, result any) error {
			switch req.(type) {
			case *account.InfoRequest:
				*result.(*account.InfoResponse) = account.InfoResponse{}
			case *account.LinesRequest:
				*result.(*account.LinesResponse) = account.LinesResponse{
					Marker: "stuck",
				}
			}
			return nil
		}

		got, err := GetBalances(context.Background(), reqFn, "rAccount", nil)
		require.ErrorIs(t, err, ErrPaginationLoop)
		require.Nil(t, got)
	})

	t.Run("pins validated ledger_index across account_lines pages", func(t *testing.T) {
		var seenLedgerSpecs []common.LedgerSpecifier
		linesCalls := 0
		reqFn := func(_ context.Context, req Request, result any) error {
			switch r := req.(type) {
			case *account.InfoRequest:
				seenLedgerSpecs = append(seenLedgerSpecs, r.LedgerIndex)
				*result.(*account.InfoResponse) = account.InfoResponse{
					LedgerIndex: common.LedgerIndex(12345),
					AccountData: ledgerentry.AccountRoot{Balance: 1_000_000},
				}
			case *account.LinesRequest:
				linesCalls++
				seenLedgerSpecs = append(seenLedgerSpecs, r.LedgerIndex)
				if linesCalls == 1 {
					*result.(*account.LinesResponse) = account.LinesResponse{
						LedgerIndex: common.LedgerIndex(12345),
						Lines:       []accounttypes.TrustLine{{Account: "rIss1", Currency: "USD", Balance: "10"}},
						Marker:      "p2",
					}
				} else {
					*result.(*account.LinesResponse) = account.LinesResponse{
						LedgerIndex: common.LedgerIndex(12345),
						Lines:       []accounttypes.TrustLine{{Account: "rIss2", Currency: "EUR", Balance: "20"}},
					}
				}
			}
			return nil
		}

		got, err := GetBalances(context.Background(), reqFn, "rAccount", nil)
		require.NoError(t, err)
		require.Len(t, got, 3)
		require.Equal(t, []common.LedgerSpecifier{
			common.Validated,
			common.LedgerIndex(12345),
			common.LedgerIndex(12345),
		}, seenLedgerSpecs)
	})
}
