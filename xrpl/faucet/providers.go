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

	// DevnetFaucetHost is the hostname for the XRPL Devnet faucet service.
	DevnetFaucetHost = "faucet.devnet.rippletest.net"
	// DevnetFaucetPath is the API path for account operations on the Devnet faucet.
	DevnetFaucetPath = "/accounts"
)

type hostProvider struct {
	host        string
	accountPath string
}

// FundWallet sends a request to the configured faucet to fund the specified wallet address.
// It uses http.DefaultClient to preserve compatibility with callers that customize it.
func (fp *hostProvider) FundWallet(address types.Address) error {
	return requestFunding(context.Background(), address, fp.host, fp.accountPath, nil, http.DefaultClient, validateLegacyFaucetResponse)
}

// FundWalletWithOptions sends a context-aware request to the configured faucet with optional
// funding overrides (amount, host, path, protocol, usage context, and HTTP client).
func (fp *hostProvider) FundWalletWithOptions(
	ctx context.Context,
	address types.Address,
	opts *common.FaucetRequestOptions,
) error {
	return requestFunding(ctx, address, fp.host, fp.accountPath, opts, defaultHTTPClient, validateFaucetResponse)
}

// TestnetFaucetProvider implements the FaucetProvider and FaucetProviderWithOptions
// interfaces for the XRPL Testnet.
type TestnetFaucetProvider struct {
	hostProvider
}

// NewTestnetFaucetProvider creates and returns a new instance of TestnetFaucetProvider
// with predefined Testnet faucet host and account path.
func NewTestnetFaucetProvider() *TestnetFaucetProvider {
	return &TestnetFaucetProvider{
		hostProvider: hostProvider{
			host:        TestnetFaucetHost,
			accountPath: TestnetFaucetPath,
		},
	}
}

// DevnetFaucetProvider implements the FaucetProvider and FaucetProviderWithOptions
// interfaces for the XRPL Devnet.
type DevnetFaucetProvider struct {
	hostProvider
}

// NewDevnetFaucetProvider creates and returns a new instance of DevnetFaucetProvider
// with predefined Devnet faucet host and account path.
func NewDevnetFaucetProvider() *DevnetFaucetProvider {
	return &DevnetFaucetProvider{
		hostProvider: hostProvider{
			host:        DevnetFaucetHost,
			accountPath: DevnetFaucetPath,
		},
	}
}
