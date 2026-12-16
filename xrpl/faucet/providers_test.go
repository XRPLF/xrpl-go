package faucet_test

import (
	"testing"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

// Note: These tests interact with the actual Testnet and Devnet faucets.
// Results may vary based on faucet state and rate limits.
func TestFaucetProviders_LiveFundWallet(t *testing.T) {
	providers := []struct {
		name     string
		provider common.FaucetProvider
	}{
		{name: "testnet", provider: faucet.NewTestnetFaucetProvider()},
		{name: "devnet", provider: faucet.NewDevnetFaucetProvider()},
	}

	for _, tt := range providers {
		t.Run(tt.name, func(t *testing.T) {
			testWallet, err := wallet.New(crypto.ED25519())
			if err != nil {
				t.Fatalf("Wallet creation error: %v", err)
			}
			if err := tt.provider.FundWallet(testWallet.ClassicAddress); err != nil {
				t.Errorf("FundWallet returned an error: %v", err)
			}
		})
	}
}
