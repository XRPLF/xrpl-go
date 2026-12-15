package faucet_test

import (
	"testing"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

// Note: This test interacts with the actual Testnet faucet.
// The result and behavior may vary based on the faucet's current state and rate limits.
// Manual verification of the printed result is recommended.
func TestTestnetFaucetProvider_FundWallet(t *testing.T) {
	// Create a new TestnetFaucetProvider
	provider := faucet.NewTestnetFaucetProvider()

	// Test wallet address
	testWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		t.Errorf("Wallet creation error: %v", err)
	}

	// Call FundWallet
	err = provider.FundWallet(testWallet.ClassicAddress)
	// Check for errors
	if err != nil {
		t.Errorf("FundWallet returned an error: %v", err)
	}
}
