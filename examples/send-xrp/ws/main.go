package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Patel-Raj11/xrpl-go/pkg/crypto"
	"github.com/Patel-Raj11/xrpl-go/xrpl/currency"
	"github.com/Patel-Raj11/xrpl-go/xrpl/faucet"
	txrequests "github.com/Patel-Raj11/xrpl-go/xrpl/queries/transactions"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/wallet"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	wstypes "github.com/Patel-Raj11/xrpl-go/xrpl/websocket/types"
)

func main() {
	fmt.Println("⏳ Connecting to testnet...")
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233").
			WithFaucetProvider(faucet.NewTestnetFaucetProvider()).
			WithMaxRetries(20),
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

	fmt.Println("💸 Wallet funded")
	fmt.Println()

	xrpAmount, err := currency.XrpToDrops("1")
	if err != nil {
		fmt.Println(err)
		return
	}

	xrpAmountInt, err := strconv.ParseInt(xrpAmount, 10, 64)
	if err != nil {
		fmt.Println(err)
		return
	}

	if xrpAmountInt < 0 {
		fmt.Printf("❌ XRP amount %d cannot be negative\n", xrpAmountInt)
		return
	}

	fmt.Println("⏳ Sending 1 XRP to rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe...")
	p := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account: w.GetAddress(),
		},
		Destination: "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		Amount:      types.XRPCurrencyAmount(xrpAmountInt),
		DeliverMax:  types.XRPCurrencyAmount(xrpAmountInt),
	}

	flattenedTx := p.Flatten()

	if err := client.Autofill(&flattenedTx); err != nil {
		fmt.Println(err)
		return
	}

	txBlob, _, err := w.Sign(flattenedTx)
	if err != nil {
		fmt.Println(err)
		return
	}

	start := time.Now()
	res, err := client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := checkResult(res, transaction.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	metadata := res.Meta.AsPaymentMetadata()

	fmt.Println("✅ Payment submitted")
	fmt.Printf("🌐 Hash: %s\n", res.Hash)
	fmt.Printf("🌐 Validated: %t\n", res.Validated)
	fmt.Printf("🌐 DeliveredAmount (drops): %s\n", metadata.DeliveredAmount)
	fmt.Printf("⏱️  Took: %s\n", time.Since(start))

	fmt.Println()
	fmt.Println("⏳ Using SubmitTxAndWait with wallet")
	fmt.Println()

	flattenedTx2 := p.Flatten()
	start = time.Now()
	resp, err := client.SubmitTxAndWait(flattenedTx2, &wstypes.SubmitOptions{
		Autofill: true,
		Wallet:   &w,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := checkResult(resp, transaction.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	metadata = resp.Meta.AsPaymentMetadata()

	fmt.Println("✅ Payment submitted via SubmitTxAndWait")
	fmt.Printf("🌐 Hash: %s\n", resp.Hash)
	fmt.Printf("🌐 Validated: %t\n", resp.Validated)
	fmt.Printf("🌐 DeliveredAmount (drops): %s\n", metadata.DeliveredAmount)
	fmt.Printf("⏱️  Took: %s\n", time.Since(start))
}

func checkResult(response *txrequests.TxResponse, expected transaction.TxResult) error {
	if !response.Validated || response.Meta.TransactionResult != expected.String() {
		return fmt.Errorf("transaction failed: validated=%t, result=%s, expected=%s", response.Validated, response.Meta.TransactionResult, expected)
	}
	return nil
}
