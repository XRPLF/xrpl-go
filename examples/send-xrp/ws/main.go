package main

import (
	"fmt"
	"time"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	txrequests "github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
	wstypes "github.com/XRPLF/xrpl-go/xrpl/websocket/types"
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

	receiver, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println(err)
		return
	}

	// Fund both wallets so the first payment does not have to open an account.
	for _, account := range []*wallet.Wallet{&w, &receiver} {
		if err := client.FundWallet(account); err != nil {
			fmt.Println(err)
			return
		}
	}

	// Send two separate payments of 1 XRP each. Sign the first one explicitly.
	fmt.Println("Sending 1 XRP to", receiver.GetAddress())
	p := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         w.GetAddress(),
			TransactionType: transaction.PaymentTx,
		},
		Destination: receiver.GetAddress(),
		Amount:      types.XRPCurrencyAmount(1_000_000),
	}
	if _, err := p.Validate(); err != nil {
		fmt.Println(err)
		return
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

	// Start from a fresh map so the client can fill a new sequence for the second payment.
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
