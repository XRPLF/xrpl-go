package faucet

import (
	"context"
	"net/http"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// TestnetFaucetHost is the hostname for the XRPL Testnet faucet service.
	TestnetFaucetHost = "faucet.altnet.rippletest.net"
	// TestnetFaucetPath is the API path for account operations on the Testnet faucet.
	TestnetFaucetPath = "/accounts"
)

// TestnetFaucetProvider implements the FaucetProvider and FaucetProviderWithOptions
// interfaces for the XRPL Testnet.
type TestnetFaucetProvider struct {
	host        string
	accountPath string
}

// NewTestnetFaucetProvider creates and returns a new instance of TestnetFaucetProvider
// with predefined Testnet faucet host and account path.
func NewTestnetFaucetProvider() *TestnetFaucetProvider {
	return &TestnetFaucetProvider{
		host:        TestnetFaucetHost,
		accountPath: TestnetFaucetPath,
	}
}

// FundWallet sends a request to the Testnet faucet to fund the specified wallet address.
// It uses http.DefaultClient to preserve compatibility with callers that customize it.
// It returns an error if the funding request fails.
func (fp *TestnetFaucetProvider) FundWallet(address types.Address) error {
	return requestFunding(context.Background(), address, fp.host, fp.accountPath, nil, http.DefaultClient, validateLegacyFaucetResponse)
}

// FundWalletWithOptions sends a context-aware request to the Testnet faucet with optional
// funding overrides (amount, host, path, protocol, usage context, and HTTP client).
func (fp *TestnetFaucetProvider) FundWalletWithOptions(
	ctx context.Context,
	address types.Address,
	opts *common.FaucetRequestOptions,
) error {
	return requestFunding(ctx, address, fp.host, fp.accountPath, opts, defaultHTTPClient, validateFaucetResponse)
}
