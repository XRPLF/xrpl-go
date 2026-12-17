package main

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/rpc"
	transactions "github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

func main() {
	cfg, err := rpc.NewClientConfig(
		"https://s.altnet.rippletest.net:51234/",
	)
	if err != nil {
		panic(err)
	}

	client := rpc.NewClient(cfg)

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
	if err := client.Autofill(&tx); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("After autofill:", tx)

	// A supplied fee is preserved. Start with a fresh map to price two signers.
	multi := payment.Flatten()
	if err := client.AutofillMultisigned(&multi, 2); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Fee for two multisigners (drops):", multi["Fee"])
}
