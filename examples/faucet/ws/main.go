package main

import (
	"context"
	"fmt"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/websocket"
)

func main() {
	fmt.Println("⏳ Connecting to testnet...")
	// For Devnet, use wss://s.devnet.rippletest.net:51233 instead.
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233"),
	)
	defer func() {
		if err := client.Disconnect(); err != nil {
			fmt.Println("Error disconnecting:", err)
		}
	}()

	if err := client.Connect(); err != nil {
		fmt.Println(err)
		return
	}

	if !client.IsConnected() {
		fmt.Println("❌ Failed to connect to testnet")
		return
	}

	fmt.Println("✅ Connected to testnet")
	fmt.Println()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// A nil wallet creates a new Ed25519 wallet. The network ID selects the faucet.
	result, err := client.FundWalletWithOptions(ctx, nil, &websocket.FundWalletOptions{
		UsageContext: "xrpl-go example",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Funded address:", result.Wallet.GetAddress())
	fmt.Println("Validated balance:", result.Balance, "XRP")
}
