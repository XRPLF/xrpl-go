package client

import (
	"context"
	"fmt"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// FundWalletOptions configures wallet funding in FundWalletWithOptions.
type FundWalletOptions = common.FaucetRequestOptions

// FundWalletParams bundles transport callbacks and configuration for FundWallet.
type FundWalletParams struct {
	Address        types.Address
	IsNewWallet    bool
	Options        *FundWalletOptions
	Provider       common.FaucetProvider
	NetworkID      *uint32
	FundWithHost   func(ctx context.Context, addr types.Address, opts *FundWalletOptions) error
	HostForNetwork func(networkID uint32) string
	GetBalance     func(ctx context.Context, addr types.Address) (types.XRPCurrencyAmount, error)
	IsNotFound     func(error) bool
	MaxAttempts    int
	PollInterval   time.Duration
}

// FundWallet requests funding from a faucet and polls the validated ledger until
// the account's XRP balance increases. It returns the updated balance in XRP.
func FundWallet(ctx context.Context, params FundWalletParams) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if params.Address == "" {
		return "", ErrCannotFundWalletWithoutClassicAddress
	}

	invokeFaucet, err := resolveFaucetInvoker(params)
	if err != nil {
		return "", err
	}

	var startBalance types.XRPCurrencyAmount
	if !params.IsNewWallet {
		balance, err := params.GetBalance(ctx, params.Address)
		if err != nil && !params.IsNotFound(err) {
			return "", err
		}
		if err == nil {
			startBalance = balance
		}
	}

	if err := invokeFaucet(ctx, params.Address); err != nil {
		return "", err
	}

	for range params.MaxAttempts {
		if err := Wait(ctx, params.PollInterval); err != nil {
			return "", err
		}
		balance, err := params.GetBalance(ctx, params.Address)
		if err != nil {
			if params.IsNotFound(err) {
				continue
			}
			return "", err
		}
		if balance > startBalance {
			return currency.DropsToXrp(balance.String())
		}
	}

	return "", ErrFundWalletBalanceNotUpdated
}

func resolveFaucetInvoker(params FundWalletParams) (func(ctx context.Context, addr types.Address) error, error) {
	if params.Options != nil && params.Options.FaucetHost != "" {
		if params.FundWithHost == nil {
			return nil, ErrFaucetProviderRequired
		}
		optsCopy := *params.Options
		return func(ctx context.Context, addr types.Address) error {
			return params.FundWithHost(ctx, addr, &optsCopy)
		}, nil
	}

	if params.Provider != nil {
		if withOpts, ok := params.Provider.(common.FaucetProviderWithOptions); ok {
			var optsCopy *FundWalletOptions
			if params.Options != nil {
				c := *params.Options
				optsCopy = &c
			}
			return func(ctx context.Context, addr types.Address) error {
				return withOpts.FundWalletWithOptions(ctx, addr, optsCopy)
			}, nil
		}
		if hasProviderOptions(params.Options) {
			return nil, ErrUnsupportedFaucetOptions
		}
		return func(ctx context.Context, addr types.Address) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			return params.Provider.FundWallet(addr)
		}, nil
	}

	if params.NetworkID != nil && params.HostForNetwork != nil && params.FundWithHost != nil {
		if host := params.HostForNetwork(*params.NetworkID); host != "" {
			var optsCopy FundWalletOptions
			if params.Options != nil {
				optsCopy = *params.Options
			}
			optsCopy.FaucetHost = host
			return func(ctx context.Context, addr types.Address) error {
				return params.FundWithHost(ctx, addr, &optsCopy)
			}, nil
		}
		return nil, fmt.Errorf("%w: no default faucet for network ID %d", ErrFaucetProviderRequired, *params.NetworkID)
	}

	return nil, ErrFaucetProviderRequired
}

func hasProviderOptions(opts *FundWalletOptions) bool {
	if opts == nil {
		return false
	}
	return opts.Amount != "" ||
		opts.UsageContext != "" ||
		opts.FaucetPath != "" ||
		opts.FaucetProtocol != "" ||
		opts.HTTPClient != nil
}
