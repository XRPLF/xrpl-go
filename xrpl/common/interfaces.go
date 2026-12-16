//revive:disable:var-naming
package common

import (
	"context"
	"net/http"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// FaucetProvider defines an interface for interacting with XRPL faucets.
// Implementations of this interface can be used to fund wallets on different
// XRPL networks (e.g., Devnet, Testnet) by requesting XRP from their respective faucets.
type FaucetProvider interface {
	// FundWallet sends a request to the faucet to fund the specified wallet address.
	// It returns an error if the funding request fails.
	FundWallet(address types.Address) error
}

// FaucetRequestOptions configures optional parameters for a faucet funding request.
type FaucetRequestOptions struct {
	// Amount is the optional XRP amount to request from the faucet (sent as "xrpAmount").
	Amount string
	// FaucetHost overrides the faucet hostname (for example "faucet.altnet.rippletest.net" or "localhost:8000").
	FaucetHost string
	// FaucetPath overrides the faucet request path (defaults to "/accounts").
	FaucetPath string
	// FaucetProtocol overrides the URL scheme ("https" or "http"; defaults to "https").
	FaucetProtocol string
	// UsageContext tags the faucet request with an optional caller context string.
	UsageContext string
	// HTTPClient optionally overrides the HTTP client used for the faucet request.
	HTTPClient *http.Client
}

// FaucetProviderWithOptions is an optional extension of FaucetProvider that
// supports caller cancellation and per-request funding options.
type FaucetProviderWithOptions interface {
	FaucetProvider
	FundWalletWithOptions(ctx context.Context, address types.Address, opts *FaucetRequestOptions) error
}
