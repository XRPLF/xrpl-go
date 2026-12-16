package main

import (
	"fmt"

	transactions "github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
)

func main() {
	wsClient := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233"),
	)

	defer func() {
		if err := wsClient.Disconnect(); err != nil {
			fmt.Println("Error disconnecting:", err)
		}
	}()

	fmt.Println("⏳ Connecting to server...")
	if err := wsClient.Connect(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("🌐 Connection:", wsClient.IsConnected())

	// Use a funded Testnet account to look up its sequence. No keys are needed.
	// Replace this address if the network resets. This example never submits.
	payment := transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account:         "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
			TransactionType: transactions.PaymentTx,
		},
		Destination: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		Amount:      types.XRPCurrencyAmount(1_000_000),
	}
	if _, err := payment.Validate(); err != nil {
		fmt.Println(err)
		return
	}

	tx := payment.Flatten()
	fmt.Println("Before autofill:", tx)
	if err := wsClient.Autofill(&tx); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("After autofill:", tx)

	// A supplied fee is preserved. Start with a fresh map to price two signers.
	multi := payment.Flatten()
	if err := wsClient.AutofillMultisigned(&multi, 2); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Fee for two multisigners (drops):", multi["Fee"])
}
