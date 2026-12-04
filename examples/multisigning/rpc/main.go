package main

import (
	"fmt"
	"maps"

	"github.com/Patel-Raj11/xrpl-go/pkg/hexutil"
	"github.com/Patel-Raj11/xrpl-go/xrpl"
	"github.com/Patel-Raj11/xrpl-go/xrpl/faucet"
	"github.com/Patel-Raj11/xrpl-go/xrpl/ledger-entry-types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/rpc"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/wallet"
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

	// Example-only seed for testnet demos. Do not commit real seeds or use this in production.
	w1, err := wallet.FromSeed("sEdTtvLmJmrb7GaivhWoXRkvU4NDjVf", "")
	if err != nil {
		fmt.Println(err)
		return
	}

	// Example-only seed for testnet demos. Do not commit real seeds or use this in production.
	w2, err := wallet.FromSeed("sEdSFiKMQp7RvYLgH7t7FEpwNRWv2Gr", "")
	if err != nil {
		fmt.Println(err)
		return
	}

	// Example-only seed for testnet demos. Do not commit real seeds or use this in production.
	master, err := wallet.FromSeed("sEdTMm2yv8c8Rg8YHFHQA9TxVMFy1ze", "")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("⏳ Funding wallets...")

	if err := client.FundWallet(&w1); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("💸 Wallet 1 funded")

	if err := client.FundWallet(&w2); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("💸 Wallet 2 funded")

	if err := client.FundWallet(&master); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("💸 Master wallet funded")
	fmt.Println()
	fmt.Println("⏳ Setting up signer list...")

	ss := &transaction.SignerListSet{
		BaseTx: transaction.BaseTx{
			Account: master.GetAddress(),
		},
		SignerQuorum: uint32(2),
		SignerEntries: []ledger.SignerEntryWrapper{
			{
				SignerEntry: ledger.SignerEntry{
					Account:      w1.GetAddress(),
					SignerWeight: 1,
				},
			},
			{
				SignerEntry: ledger.SignerEntry{
					Account:      w2.GetAddress(),
					SignerWeight: 1,
				},
			},
			{
				SignerEntry: ledger.SignerEntry{
					Account:      "XVYRdEocC28DRx94ZFGP3qNJ1D5Ln7ecXFMd3vREB5Pesju",
					SignerWeight: 1,
				},
			},
		},
	}

	flatSs := ss.Flatten()

	if err := client.Autofill(&flatSs); err != nil {
		fmt.Println(err)
		return
	}

	blob, _, err := master.Sign(flatSs)
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := client.SubmitTxBlobAndWait(blob, false)
	if err != nil {
		fmt.Println(err)
		return
	}

	if !res.Validated || res.Meta.TransactionResult != transaction.TesSUCCESS.String() {
		fmt.Printf("❌ SignerListSet failed: validated=%t, result=%s\n", res.Validated, res.Meta.TransactionResult)
		return
	}

	fmt.Println("✅ SignerListSet transaction submitted!")
	fmt.Printf("🌐 Hash: %s\n", res.Hash.String())
	fmt.Println()

	fmt.Println("⏳ Setting up AccountSet multisign transaction...")

	as := &transaction.AccountSet{
		BaseTx: transaction.BaseTx{
			Account: master.GetAddress(),
		},
		Domain: types.Domain(hexutil.EncodeToUpperHex([]byte("example.com"))),
	}

	flatAs := as.Flatten()

	if err := client.AutofillMultisigned(&flatAs, 2); err != nil {
		fmt.Println(err)
		return
	}

	w1As := maps.Clone(flatAs)

	blob1, _, err := w1.Multisign(w1As)
	if err != nil {
		fmt.Println(err)
		return
	}

	w2As := maps.Clone(flatAs)

	blob2, _, err := w2.Multisign(w2As)
	if err != nil {
		fmt.Println(err)
		return
	}

	blob, err = xrpl.Multisign(blob1, blob2)
	if err != nil {
		fmt.Println(err)
		return
	}

	mRes, err := client.SubmitMultisigned(blob, false)
	if err != nil {
		fmt.Println(err)
		return
	}

	// SubmitMultisigned returns a preliminary result, not a validated outcome.
	fmt.Printf("🌐 Preliminary multisigned result: %s\n", mRes.EngineResult)
	fmt.Println("Wait for a validated transaction result before treating it as successful.")
}
