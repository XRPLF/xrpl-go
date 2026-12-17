package main

import (
	"context"
	"fmt"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/rpc"
)

func main() {
	fmt.Println("⏳ Funding wallet on testnet...")

	// For Devnet, use https://s.devnet.rippletest.net:51234/ instead.
	cfg, err := rpc.NewClientConfig("https://s.altnet.rippletest.net:51234/")
	if err != nil {
		panic(err)
	}

	client := rpc.NewClient(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// A nil wallet creates a new Ed25519 wallet. The network ID selects the faucet.
	result, err := client.FundWalletWithOptions(ctx, nil, &rpc.FundWalletOptions{
		UsageContext: "xrpl-go example",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Funded address:", result.Wallet.GetAddress())
	fmt.Println("Validated balance:", result.Balance, "XRP")
}
