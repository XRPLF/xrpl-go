package client

import (
	"context"
	"fmt"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	querycommon "github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// FundWalletOptions configures wallet funding in FundWalletWithOptions.
type FundWalletOptions = common.FaucetRequestOptions

// FundWalletParams bundles transport callbacks and configuration for FundWallet.
type FundWalletParams struct {
	Address       types.Address
	IsNewWallet   bool
	Options       *FundWalletOptions
	Provider      common.FaucetProvider
	NetworkID     *uint32
	RequestResult RequestResultFunc
	IsNotFound    func(error) bool
	MaxAttempts   int
	PollInterval  time.Duration

	// Optional overrides for testing; default to faucet.Fund and faucet.HostForNetwork.
	FundWithHost   func(ctx context.Context, addr types.Address, opts *FundWalletOptions) error
	HostForNetwork func(networkID uint32) string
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

	return fundAndPollBalance(ctx, params, invokeFaucet)
}

// FundWalletLegacy invokes params.Provider.FundWallet directly (preserving legacy
// provider semantics) and polls the validated ledger until the account's XRP
// balance increases.
func FundWalletLegacy(ctx context.Context, params FundWalletParams) error {
	if params.Address == "" {
		return ErrCannotFundWalletWithoutClassicAddress
	}
	if params.Provider == nil {
		return ErrFaucetProviderRequired
	}
	_, err := fundAndPollBalance(ctx, params, func(_ context.Context, addr types.Address) error {
		return params.Provider.FundWallet(addr)
	})
	return err
}

func fundAndPollBalance(
	ctx context.Context,
	params FundWalletParams,
	invokeFaucet func(ctx context.Context, addr types.Address) error,
) (string, error) {
	var startBalance types.XRPCurrencyAmount
	if !params.IsNewWallet {
		balance, err := getValidatedBalanceDrops(ctx, params.RequestResult, params.Address)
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
		balance, err := getValidatedBalanceDrops(ctx, params.RequestResult, params.Address)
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

func getValidatedBalanceDrops(
	ctx context.Context,
	requestResult RequestResultFunc,
	addr types.Address,
) (types.XRPCurrencyAmount, error) {
	var info account.InfoResponse
	if err := requestResult(ctx, &account.InfoRequest{
		Account:     addr,
		LedgerIndex: querycommon.Validated,
	}, &info); err != nil {
		return 0, err
	}
	return info.AccountData.Balance, nil
}

func resolveFaucetInvoker(params FundWalletParams) (func(ctx context.Context, addr types.Address) error, error) {
	fundWithHost := params.FundWithHost
	if fundWithHost == nil {
		fundWithHost = faucet.Fund
	}
	hostForNetwork := params.HostForNetwork
	if hostForNetwork == nil {
		hostForNetwork = faucet.HostForNetwork
	}

	if params.Provider != nil {
		if withOpts, ok := params.Provider.(common.FaucetProviderWithOptions); ok {
			switch params.Provider.(type) {
			case *faucet.TestnetFaucetProvider, *faucet.DevnetFaucetProvider:
				if err := faucet.ValidateOptions(params.Options); err != nil {
					return nil, err
				}
			}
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

	if err := faucet.ValidateOptions(params.Options); err != nil {
		return nil, err
	}

	if params.Options != nil && params.Options.FaucetHost != "" {
		optsCopy := *params.Options
		return func(ctx context.Context, addr types.Address) error {
			return fundWithHost(ctx, addr, &optsCopy)
		}, nil
	}

	if params.NetworkID != nil {
		if host := hostForNetwork(*params.NetworkID); host != "" {
			var optsCopy FundWalletOptions
			if params.Options != nil {
				optsCopy = *params.Options
			}
			optsCopy.FaucetHost = host
			return func(ctx context.Context, addr types.Address) error {
				return fundWithHost(ctx, addr, &optsCopy)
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
		opts.FaucetHost != "" ||
		opts.FaucetPath != "" ||
		opts.FaucetProtocol != "" ||
		opts.HTTPClient != nil
}
