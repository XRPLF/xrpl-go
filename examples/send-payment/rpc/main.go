package main

import (
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/rpc"
	transactions "github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

func main() {
	w, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println(err)
		return
	}

	receiverWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println(err)
		return
	}

	cfg, err := rpc.NewClientConfig(
		"https://s.altnet.rippletest.net:51234/",
		rpc.WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
	)
	if err != nil {
		panic(err)
	}

	client := rpc.NewClient(cfg)

	// Fund the receiver too. A payment of 1 XRP may be below the account reserve.
	for _, account := range []*wallet.Wallet{&w, &receiverWallet} {
		if err := client.FundWallet(account); err != nil {
			fmt.Println(err)
			return
		}
	}

	amount, err := currency.XrpToDrops("1")
	if err != nil {
		fmt.Println(err)
		return
	}

	amountUint, err := strconv.ParseUint(amount, 10, 64)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("⏳ Sending payment...")
	payment := transactions.Payment{
		BaseTx: transactions.BaseTx{
			Account:         w.GetAddress(),
			TransactionType: transactions.PaymentTx,
			Memos: []types.MemoWrapper{
				{
					Memo: types.Memo{
						MemoData:   hex.EncodeToString([]byte("Hello, World!")),
						MemoFormat: hex.EncodeToString([]byte("plain")),
						MemoType:   hex.EncodeToString([]byte("message")),
					},
				},
				{
					Memo: types.Memo{
						MemoData:   hex.EncodeToString([]byte("Hello, World 2!")),
						MemoFormat: hex.EncodeToString([]byte("text/plain")),
						MemoType:   hex.EncodeToString([]byte("message2")),
					},
				},
			},
		},
		Destination: receiverWallet.GetAddress(),
		Amount:      types.XRPCurrencyAmount(amountUint),
	}

	if _, err := payment.Validate(); err != nil {
		fmt.Println(err)
		return
	}
	flatTx := payment.Flatten()

	err = client.Autofill(&flatTx)
	if err != nil {
		fmt.Println(err)
		return
	}

	txBlob, _, err := w.Sign(flatTx)
	if err != nil {
		fmt.Println(err)
		return
	}

	response, err := client.SubmitTxBlobAndWait(txBlob, true)
	if err != nil {
		fmt.Println(err)
		return
	}

	if !response.Validated || response.Meta.TransactionResult != transactions.TesSUCCESS.String() {
		fmt.Printf("❌ Payment failed: validated=%t, result=%s\n", response.Validated, response.Meta.TransactionResult)
		return
	}

	fmt.Println("✅ Payment submitted")
	fmt.Printf("🌐 Hash: %s\n", response.Hash.String())
	fmt.Printf("🌐 Validated: %t\n", response.Validated)
}
