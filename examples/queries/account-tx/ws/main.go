package main

import (
	"context"
	"fmt"
	"time"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
)

func main() {
	fmt.Println("⏳ Connecting to testnet...")
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233").
			WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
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

	// Funding a fresh account gives this query a transaction to retrieve.
	w, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("⏳ Funding wallet...")
	if err := client.FundWallet(&w); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("⏳ Fetching account transactions...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Limit bounds a single request. MaxPages bounds the whole query.
	request := &account.TransactionsRequest{
		Account:        w.ClassicAddress,
		LedgerIndexMin: -1,
		LedgerIndexMax: -1,
		Limit:          20,
	}
	pages, err := client.RequestAll(ctx, request, &websocket.RequestAllOptions{MaxPages: 5})
	if err != nil {
		fmt.Printf("Read %d pages before the query stopped: %v\n", len(pages), err)
		return
	}

	for _, page := range pages {
		var result account.TransactionsResponse
		if err := page.GetResult(&result); err != nil {
			fmt.Println(err)
			return
		}
		for _, tx := range result.Transactions {
			fmt.Println(tx.Hash, tx.Tx.TxType(), tx.Meta.TransactionResult)
			meta := tx.Meta.AsTxObjMeta()
			changes, err := transaction.GetBalanceChanges(&meta)
			if err != nil {
				fmt.Println(err)
				return
			}
			for _, change := range changes {
				for _, balance := range change.Balances {
					fmt.Println(change.Account, balance.Value, balance.Currency, balance.Issuer)
				}
			}
		}
	}
}
