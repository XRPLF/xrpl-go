package main

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	ledgerqueries "github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
)

func main() {
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233"),
	)
	defer func() {
		if err := client.Disconnect(); err != nil {
			fmt.Println("Error disconnecting:", err)
		}
	}()

	fmt.Println("⏳ Connecting to server...")
	if err := client.Connect(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("✅ Connected to server")
	fmt.Println()

	response, err := client.GetLedger(&ledgerqueries.Request{
		LedgerIndex: common.Validated,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	// A missing validated field is different from an explicit false.
	if response.Ledger == nil || response.Validated == nil || !*response.Validated {
		fmt.Println("The server did not return a validated ledger")
		return
	}
	fmt.Println("Validated hash:", response.Ledger.LedgerHash)
	fmt.Println("Validated index:", response.Ledger.LedgerIndex)

	// Without a selector, xrpld returns separate closed and open snapshots.
	snapshots, err := client.GetLedger(&ledgerqueries.Request{})
	if err != nil {
		fmt.Println(err)
		return
	}
	if snapshots.Closed != nil && snapshots.Open != nil {
		fmt.Println("Closed index:", snapshots.Closed.Ledger.LedgerIndex)
		fmt.Println("Open index:", snapshots.Open.Ledger.LedgerIndex)
	}
}
