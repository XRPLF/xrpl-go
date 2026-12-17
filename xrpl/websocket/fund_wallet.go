package websocket

import (
	"context"
	"errors"
	"time"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

var (
	fundWalletMaxAttempts  = 20
	fundWalletPollInterval = 1 * time.Second
)

// FundWalletOptions configures [Client.FundWalletWithOptions]. Amount is in XRP.
// FaucetHost is a host or host:port. The built-in faucet defaults to HTTPS
// and the path /accounts.
type FundWalletOptions = clientinternal.FundWalletOptions

// FundWalletResult holds the funded wallet and its updated XRP balance.
type FundWalletResult struct {
	Wallet  *wallet.Wallet
	Balance string
}

// FundWallet uses the configured provider and waits for a validated balance
// increase. It returns [ErrFaucetProviderRequired] without a provider and
// [ErrFundWalletBalanceNotUpdated] if the polling window expires.
// Use [Client.FundWalletWithOptions] for network-based faucet selection.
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

// FundWalletWithOptions funds an existing wallet (or generates a new Ed25519 wallet
// when w is nil), polls the validated ledger until the balance increases, and returns
// the wallet alongside its updated XRP balance.
//
// Without a configured provider or FaucetHost, the connected network ID
// selects the Testnet (1) or Devnet (2) faucet.
//
// It returns ErrNotConnected immediately if the WebSocket client is not connected,
// before generating a wallet or posting to a faucet. If a legacy FaucetProvider that
// does not implement common.FaucetProviderWithOptions is configured, passing custom
// faucet options returns ErrUnsupportedFaucetOptions, and a legacy provider cannot
// observe ctx cancellation once invoked.
func (c *Client) FundWalletWithOptions(
	ctx context.Context,
	w *wallet.Wallet,
	opts *FundWalletOptions,
) (*FundWalletResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !c.IsConnected() {
		return nil, ErrNotConnected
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

	networkID, _ := c.NetworkIdentity()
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
	var wsErr *ErrorWebsocketClientXrplResponse
	return errors.As(err, &wsErr) && wsErr.Type == actNotFound
}
