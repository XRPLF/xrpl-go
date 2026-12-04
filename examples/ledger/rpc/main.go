package main

import (
	"fmt"

	"github.com/Patel-Raj11/xrpl-go/xrpl/faucet"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/common"
	ledgerqueries "github.com/Patel-Raj11/xrpl-go/xrpl/queries/ledger"
	"github.com/Patel-Raj11/xrpl-go/xrpl/rpc"
)

func main() {
	cfg, err := rpc.NewClientConfig(
		"https://s.altnet.rippletest.net:51234/",
		rpc.WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
	)
	if err != nil {
		panic(err)
	}

	client := rpc.NewClient(cfg)

	fmt.Println("⏳ Fetching ledger...")
	ledger, err := client.GetLedger(&ledgerqueries.Request{
		LedgerIndex: common.Validated,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("✅ Ledger retrieved")
	fmt.Println("🌐 Hash:", ledger.Ledger.LedgerHash)
	fmt.Println("🌐 Index:", ledger.Ledger.LedgerIndex)
}
