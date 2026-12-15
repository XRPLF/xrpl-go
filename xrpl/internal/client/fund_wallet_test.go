package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	ledgerentry "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	querycommon "github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

type stubFaucetProvider struct {
	calledWith types.Address
	err        error
}

func (s *stubFaucetProvider) FundWallet(addr types.Address) error {
	s.calledWith = addr
	return s.err
}

type stubFaucetProviderWithOpts struct {
	calledWith types.Address
	gotOpts    *common.FaucetRequestOptions
	err        error
}

func (s *stubFaucetProviderWithOpts) FundWallet(addr types.Address) error {
	s.calledWith = addr
	return s.err
}

func (s *stubFaucetProviderWithOpts) FundWalletWithOptions(
	_ context.Context,
	addr types.Address,
	opts *common.FaucetRequestOptions,
) error {
	s.calledWith = addr
	s.gotOpts = opts
	return s.err
}

func mockBalanceRequestResult(
	t *testing.T,
	fn func(addr types.Address) (types.XRPCurrencyAmount, error),
) RequestResultFunc {
	t.Helper()
	return func(_ context.Context, req Request, result any) error {
		infoReq, ok := req.(*account.InfoRequest)
		require.True(t, ok)
		require.Equal(t, querycommon.Validated, infoReq.LedgerIndex)
		bal, err := fn(infoReq.Account)
		if err != nil {
			return err
		}
		*result.(*account.InfoResponse) = account.InfoResponse{
			AccountData: ledgerentry.AccountRoot{Balance: bal},
		}
		return nil
	}
}

func TestFundWallet(t *testing.T) {
	errNotFound := errors.New("actNotFound")
	isNotFound := func(err error) bool { return errors.Is(err, errNotFound) }

	t.Run("custom faucet host sends options and polls new wallet", func(t *testing.T) {
		var (
			gotAddr types.Address
			gotOpts *FundWalletOptions
		)
		polls := 0
		balance, err := FundWallet(context.Background(), FundWalletParams{
			Address:     "rNewWallet",
			IsNewWallet: true,
			Options: &FundWalletOptions{
				Amount:         "50",
				FaucetHost:     "localhost:8000",
				FaucetPath:     "/faucet",
				FaucetProtocol: "http",
				UsageContext:   "integration",
			},
			FundWithHost: func(_ context.Context, addr types.Address, opts *FundWalletOptions) error {
				gotAddr = addr
				gotOpts = opts
				return nil
			},
			RequestResult: mockBalanceRequestResult(t, func(addr types.Address) (types.XRPCurrencyAmount, error) {
				require.Equal(t, types.Address("rNewWallet"), addr)
				polls++
				if polls == 1 {
					return 0, errNotFound
				}
				return 50_000_000, nil
			}),
			IsNotFound:   isNotFound,
			MaxAttempts:  3,
			PollInterval: time.Millisecond,
		})
		require.NoError(t, err)
		require.Equal(t, "50", balance)
		require.Equal(t, 2, polls)
		require.Equal(t, types.Address("rNewWallet"), gotAddr)
		require.NotNil(t, gotOpts)
		require.Equal(t, "50", gotOpts.Amount)
		require.Equal(t, "localhost:8000", gotOpts.FaucetHost)
		require.Equal(t, "integration", gotOpts.UsageContext)
	})

	t.Run("uses FaucetProviderWithOptions when configured", func(t *testing.T) {
		provider := &stubFaucetProviderWithOpts{}
		calls := 0
		balance, err := FundWallet(context.Background(), FundWalletParams{
			Address:  "rExisting",
			Provider: provider,
			Options:  &FundWalletOptions{Amount: "100", UsageContext: "test"},
			RequestResult: mockBalanceRequestResult(t, func(_ types.Address) (types.XRPCurrencyAmount, error) {
				calls++
				if calls == 1 {
					return 10_000_000, nil
				}
				return 110_000_000, nil
			}),
			IsNotFound:   isNotFound,
			MaxAttempts:  2,
			PollInterval: time.Millisecond,
		})
		require.NoError(t, err)
		require.Equal(t, "110", balance)
		require.Equal(t, types.Address("rExisting"), provider.calledWith)
		require.NotNil(t, provider.gotOpts)
		require.Equal(t, "100", provider.gotOpts.Amount)
	})

	t.Run("FaucetHost option still delegates to configured FaucetProviderWithOptions", func(t *testing.T) {
		provider := &stubFaucetProviderWithOpts{}
		fundWithHostCalled := false
		balance, err := FundWallet(context.Background(), FundWalletParams{
			Address:     "rCustomHost",
			IsNewWallet: true,
			Provider:    provider,
			Options:     &FundWalletOptions{FaucetHost: "override.example.com", Amount: "25"},
			FundWithHost: func(_ context.Context, _ types.Address, _ *FundWalletOptions) error {
				fundWithHostCalled = true
				return nil
			},
			RequestResult: mockBalanceRequestResult(t, func(_ types.Address) (types.XRPCurrencyAmount, error) {
				return 25_000_000, nil
			}),
			IsNotFound:   isNotFound,
			MaxAttempts:  2,
			PollInterval: time.Millisecond,
		})
		require.NoError(t, err)
		require.Equal(t, "25", balance)
		require.False(t, fundWithHostCalled)
		require.Equal(t, types.Address("rCustomHost"), provider.calledWith)
		require.NotNil(t, provider.gotOpts)
		require.Equal(t, "override.example.com", provider.gotOpts.FaucetHost)
	})

	t.Run("legacy FaucetProvider remains compatible", func(t *testing.T) {
		provider := &stubFaucetProvider{}
		balance, err := FundWallet(context.Background(), FundWalletParams{
			Address:     "rLegacy",
			IsNewWallet: true,
			Provider:    provider,
			RequestResult: mockBalanceRequestResult(t, func(_ types.Address) (types.XRPCurrencyAmount, error) {
				return 1000_000_000, nil
			}),
			IsNotFound:   isNotFound,
			MaxAttempts:  2,
			PollInterval: time.Millisecond,
		})
		require.NoError(t, err)
		require.Equal(t, "1000", balance)
		require.Equal(t, types.Address("rLegacy"), provider.calledWith)
	})

	t.Run("legacy FaucetProvider rejects custom options with ErrUnsupportedFaucetOptions", func(t *testing.T) {
		provider := &stubFaucetProvider{}
		_, err := FundWallet(context.Background(), FundWalletParams{
			Address:     "rLegacy",
			IsNewWallet: true,
			Provider:    provider,
			Options:     &FundWalletOptions{Amount: "50"},
			IsNotFound:  isNotFound,
			MaxAttempts: 1,
		})
		require.ErrorIs(t, err, ErrUnsupportedFaucetOptions)
		require.Empty(t, provider.calledWith)
	})

	t.Run("mainnet network ID returns ErrFaucetProviderRequired with context", func(t *testing.T) {
		mainnet := uint32(0)
		_, err := FundWallet(context.Background(), FundWalletParams{
			Address:        "rMainnet",
			IsNewWallet:    true,
			NetworkID:      &mainnet,
			FundWithHost:   func(context.Context, types.Address, *FundWalletOptions) error { return nil },
			HostForNetwork: func(uint32) string { return "" },
			IsNotFound:     isNotFound,
			MaxAttempts:    1,
		})
		require.ErrorIs(t, err, ErrFaucetProviderRequired)
		require.ErrorContains(t, err, "network ID 0")
	})

	t.Run("missing provider and host returns ErrFaucetProviderRequired", func(t *testing.T) {
		_, err := FundWallet(context.Background(), FundWalletParams{
			Address:     "rNoProvider",
			IsNewWallet: true,
			IsNotFound:  isNotFound,
			MaxAttempts: 1,
		})
		require.ErrorIs(t, err, ErrFaucetProviderRequired)
	})

	t.Run("context cancellation during poll stops immediately", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		provider := &stubFaucetProvider{}
		_, err := FundWallet(ctx, FundWalletParams{
			Address:     "rCancel",
			IsNewWallet: true,
			Provider:    provider,
			RequestResult: mockBalanceRequestResult(t, func(_ types.Address) (types.XRPCurrencyAmount, error) {
				cancel()
				return 0, errNotFound
			}),
			IsNotFound:   isNotFound,
			MaxAttempts:  5,
			PollInterval: time.Millisecond,
		})
		require.ErrorIs(t, err, context.Canceled)
	})
}
