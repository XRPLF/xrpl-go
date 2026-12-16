package rpc

import (
	"context"
	"errors"
	"time"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

var (
	fundWalletMaxAttempts  = 20
	fundWalletPollInterval = 1 * time.Second
)

// FundWalletOptions configures wallet funding in FundWalletWithOptions.
type FundWalletOptions = clientinternal.FundWalletOptions

// FundWalletResult holds the funded wallet and its updated XRP balance.
type FundWalletResult struct {
	Wallet  *wallet.Wallet
	Balance string
}

// FundWallet funds a wallet with the client's faucet provider and polls the
// validated ledger until the account's balance increases. It returns
// ErrFundWalletBalanceNotUpdated if the balance fails to update within the
// poll window.
func (c *Client) FundWallet(w *wallet.Wallet) error {
	if w == nil || w.ClassicAddress == "" {
		return ErrCannotFundWalletWithoutClassicAddress
	}
	return clientinternal.FundWalletLegacy(context.Background(), clientinternal.FundWalletParams{
		Address:       w.ClassicAddress,
		Provider:      c.cfg.faucetProvider,
		RequestResult: c.requestResultFunc(),
		IsNotFound:    isFundWalletActNotFound,
		MaxAttempts:   fundWalletMaxAttempts,
		PollInterval:  fundWalletPollInterval,
	})
}

// FundWalletWithOptions funds an existing wallet (or generates a new ED25519 wallet
// when w is nil), polls the validated ledger until the balance increases, and returns
// the wallet alongside its updated XRP balance.
//
// When neither a client FaucetProvider nor opts.FaucetHost is configured, this method
// lazily discovers the server's network identity via server_info and selects the
// default faucet for Testnet (network ID 1) or Devnet (network ID 2). If a legacy
// FaucetProvider that does not implement common.FaucetProviderWithOptions is
// configured, passing custom faucet options returns ErrUnsupportedFaucetOptions, and
// a legacy provider cannot observe ctx cancellation once invoked.
func (c *Client) FundWalletWithOptions(
	ctx context.Context,
	w *wallet.Wallet,
	opts *FundWalletOptions,
) (*FundWalletResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	targetWallet := w
	isNewWallet := false
	if targetWallet == nil {
		generated, err := wallet.New(crypto.ED25519())
		if err != nil {
			return nil, err
		}
		targetWallet = &generated
		isNewWallet = true
	} else if targetWallet.ClassicAddress == "" {
		return nil, ErrCannotFundWalletWithoutClassicAddress
	}

	var networkID *uint32
	if c.cfg.faucetProvider == nil {
		if err := faucet.ValidateOptions(opts); err != nil {
			return nil, err
		}
		if opts == nil || opts.FaucetHost == "" {
			identity, err := c.ensureNetworkIdentity(ctx)
			if err != nil {
				return nil, err
			}
			networkID = identity.NetworkID
		} else {
			networkID, _ = c.NetworkIdentity()
		}
	} else {
		networkID, _ = c.NetworkIdentity()
	}

	balance, err := clientinternal.FundWallet(ctx, clientinternal.FundWalletParams{
		Address:       targetWallet.ClassicAddress,
		IsNewWallet:   isNewWallet,
		Options:       opts,
		Provider:      c.cfg.faucetProvider,
		NetworkID:     networkID,
		RequestResult: c.requestResultFunc(),
		IsNotFound:    isFundWalletActNotFound,
		MaxAttempts:   fundWalletMaxAttempts,
		PollInterval:  fundWalletPollInterval,
	})
	if err != nil {
		return nil, err
	}

	return &FundWalletResult{
		Wallet:  targetWallet,
		Balance: balance,
	}, nil
}

func isFundWalletActNotFound(err error) bool {
	var clientErr *ClientError
	return errors.As(err, &clientErr) && clientErr.ErrorString == actNotFound
}
