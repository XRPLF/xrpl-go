package faucet

import (
	"context"
	"net/http"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// DevnetFaucetHost is the hostname for the XRPL Devnet faucet service.
	DevnetFaucetHost = "faucet.devnet.rippletest.net"
	// DevnetFaucetPath is the API path for account operations on the Devnet faucet.
	DevnetFaucetPath = "/accounts"
)

// DevnetFaucetProvider implements the FaucetProvider and FaucetProviderWithOptions
// interfaces for the XRPL Devnet.
type DevnetFaucetProvider struct {
	host        string // The hostname of the Devnet faucet
	accountPath string // The API path for account-related operations
}

// NewDevnetFaucetProvider creates and returns a new instance of DevnetFaucetProvider
// with predefined Devnet faucet host and account path.
func NewDevnetFaucetProvider() *DevnetFaucetProvider {
	return &DevnetFaucetProvider{
		host:        DevnetFaucetHost,
		accountPath: DevnetFaucetPath,
	}
}

// FundWallet sends a request to the Devnet faucet to fund the specified wallet address.
// It uses http.DefaultClient to preserve compatibility with callers that customize it.
// It returns an error if the funding request fails.
func (fp *DevnetFaucetProvider) FundWallet(address types.Address) error {
	return requestFunding(context.Background(), address, fp.host, fp.accountPath, nil, http.DefaultClient, validateLegacyFaucetResponse)
}

// FundWalletWithOptions sends a context-aware request to the Devnet faucet with optional
// funding overrides (amount, host, path, protocol, usage context, and HTTP client).
func (fp *DevnetFaucetProvider) FundWalletWithOptions(
	ctx context.Context,
	address types.Address,
	opts *common.FaucetRequestOptions,
) error {
	return requestFunding(ctx, address, fp.host, fp.accountPath, opts, defaultHTTPClient, validateFaucetResponse)
}
