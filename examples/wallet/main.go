package main

import (
	"encoding/hex"
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	transactions "github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

const (
	destinationAddress = "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg"
	currency           = "USD"
	value              = "100"
	issuer             = "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg"
)

func main() {
	fmt.Println("Demo only. Never fund these addresses or print real seeds, private keys or mnemonics in your application.")
	const demoMnemonic = "monster march exile fee forget response seven push dragon oil clinic attack black miss craft surface patient stomach tank float cabbage visual image resource"
	mnemonicWallet, err := wallet.FromMnemonic(demoMnemonic, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("Wallet from a public example mnemonic")
	fmt.Println("Mnemonic:", demoMnemonic)
	fmt.Println("Private key:", mnemonicWallet.PrivateKey)
	fmt.Println("Public key:", mnemonicWallet.PublicKey)
	fmt.Println("Classic address:", mnemonicWallet.GetAddress())
	fmt.Printf("Seed: %q (mnemonic derivation does not produce an XRPL family seed)\n", mnemonicWallet.Seed)

	w, err := wallet.New(crypto.ED25519())
	if err != nil {
		panic(err)
	}
	fmt.Println("\nWallet from a random seed")
	fmt.Println("Private key:", w.PrivateKey)
	fmt.Println("Public key:", w.PublicKey)
	fmt.Println("Classic address:", w.GetAddress())
	fmt.Println("Seed:", w.Seed)

	walletFromSeed, err := wallet.FromSeed(w.Seed, "")
	if err != nil {
		panic(err)
	}
	fmt.Println("\nWallet recovered with FromSeed")
	fmt.Println("Private key:", walletFromSeed.PrivateKey)
	fmt.Println("Public key:", walletFromSeed.PublicKey)
	fmt.Println("Classic address:", walletFromSeed.GetAddress())
	fmt.Println("Seed:", walletFromSeed.Seed)

	// FromSecret is shorthand for FromSeed(seed, "").
	walletFromSecret, err := wallet.FromSecret(w.Seed)
	if err != nil {
		panic(err)
	}
	fmt.Println("\nWallet recovered with FromSecret")
	fmt.Println("Private key:", walletFromSecret.PrivateKey)
	fmt.Println("Public key:", walletFromSecret.PublicKey)
	fmt.Println("Classic address:", walletFromSecret.GetAddress())
	fmt.Println("Seed:", walletFromSecret.Seed)

	// The fee, sequence and expiry below are illustrative. This example never submits.
	tx := transactions.Payment{
		BaseTx: transactions.BaseTx{
			TransactionType:    transactions.PaymentTx,
			Sequence:           1,
			Fee:                types.XRPCurrencyAmount(12),
			LastLedgerSequence: 100,
			Memos: []types.MemoWrapper{
				{
					Memo: types.Memo{
						MemoData:   hex.EncodeToString([]byte("Hello, World!")),
						MemoFormat: hex.EncodeToString([]byte("text/plain")),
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
		Amount: types.IssuedCurrencyAmount{
			Issuer:   issuer,
			Currency: currency,
			Value:    value,
		},
		Destination: types.Address(destinationAddress),
	}

	// Sign a separate Payment from each account and verify it locally.
	for _, signer := range []*wallet.Wallet{&walletFromSeed, &mnemonicWallet} {
		tx.Account = signer.GetAddress()
		if _, err := tx.Validate(); err != nil {
			panic(err)
		}
		flat := tx.Flatten()
		fmt.Println("\nSigning account:", signer.GetAddress())
		fmt.Println("Unsigned payment:", flat)
		blob, hash, err := signer.Sign(flat)
		if err != nil {
			panic(err)
		}
		valid, err := signer.VerifyTransaction(blob)
		if err != nil {
			panic(err)
		}
		fmt.Println("Signed blob:", blob)
		fmt.Println("Transaction hash:", hash)
		fmt.Println("Signature verified:", valid)
	}
}
