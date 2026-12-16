package main

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	txrequests "github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	txnTypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
	"github.com/XRPLF/xrpl-go/xrpl/websocket/types"
)

var createPaymentTx = func(sender, receiver *wallet.Wallet, amount txnTypes.CurrencyAmount) *transaction.Payment {
	return &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         sender.GetAddress(),
			TransactionType: transaction.PaymentTx,
			Flags:           txnTypes.TfInnerBatchTxn,
		},
		Amount:      amount,
		Destination: receiver.GetAddress(),
	}
}

func main() {
	// Connect to testnet
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.devnet.rippletest.net:51233").
			WithFaucetProvider(faucet.NewDevnetFaucetProvider()),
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

	// Create and fund wallets
	userWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println(err)
		return
	}

	user2Wallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println(err)
		return
	}
	receiverWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("⏳ Funding wallets...")
	if err := client.FundWallet(&userWallet); err != nil {
		fmt.Println(err)
		return
	}
	if err := client.FundWallet(&user2Wallet); err != nil {
		fmt.Println(err)
		return
	}
	// A 5 XRP inner payment may be below the reserve needed to open an account.
	if err := client.FundWallet(&receiverWallet); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("💸 Wallets funded")

	printBalances := func() error {
		for _, account := range []struct {
			name    string
			address txnTypes.Address
		}{
			{"User", userWallet.GetAddress()},
			{"User2", user2Wallet.GetAddress()},
			{"Receiver", receiverWallet.GetAddress()},
		} {
			balance, err := client.GetXrpBalanceValidated(account.address)
			if err != nil {
				return err
			}
			fmt.Printf("💳 %s balance: %s XRP\n", account.name, balance)
		}
		return nil
	}

	fmt.Println("Initial balances")
	if err := printBalances(); err != nil {
		fmt.Println("Read balance:", err)
		return
	}

	fmt.Println("Batch with one sender")

	batchTx := &transaction.Batch{
		BaseTx: transaction.BaseTx{
			Account:         userWallet.GetAddress(),
			TransactionType: transaction.BatchTx,
		},
		RawTransactions: []transaction.RawTransaction{
			{RawTransaction: createPaymentTx(&userWallet, &receiverWallet, txnTypes.XRPCurrencyAmount(5_000_000))},
			{RawTransaction: createPaymentTx(&userWallet, &receiverWallet, txnTypes.XRPCurrencyAmount(5_000_000))},
		},
	}
	batchTx.SetAllOrNothingFlag()
	if valid, err := batchTx.Validate(); err != nil || !valid {
		fmt.Println("Batch validation error:", err)
		return
	}

	flattenedBatchTx := batchTx.Flatten()
	fmt.Println("⏳ Autofilling flattened batch transaction...")
	if err := client.Autofill(&flattenedBatchTx); err != nil {
		fmt.Println("Autofill error:", err)
		return
	}

	fmt.Println("⏳ Signing batch transaction...")
	response, err := client.SubmitTxAndWait(flattenedBatchTx, &types.SubmitOptions{
		Autofill: false,
		Wallet:   &userWallet,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := checkPayments(client, response, receiverWallet.GetAddress(), len(batchTx.RawTransactions)); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Batch transaction submitted")
	fmt.Printf("🌐 Hash: %s\n", response.Hash.String())
	fmt.Printf("🌐 Validated: %t\n", response.Validated)
	fmt.Println()

	if err := printBalances(); err != nil {
		fmt.Println("Read balance:", err)
		return
	}

	fmt.Println("Batch with two senders")

	multiBatchTx := &transaction.Batch{
		BaseTx: transaction.BaseTx{
			Account:         userWallet.GetAddress(),
			TransactionType: transaction.BatchTx,
		},
		RawTransactions: []transaction.RawTransaction{
			{RawTransaction: createPaymentTx(&userWallet, &receiverWallet, txnTypes.XRPCurrencyAmount(5_000_000))},
			{RawTransaction: createPaymentTx(&user2Wallet, &receiverWallet, txnTypes.XRPCurrencyAmount(5_000_000))},
		},
	}
	multiBatchTx.SetAllOrNothingFlag()
	if valid, err := multiBatchTx.Validate(); err != nil || !valid {
		fmt.Println("Multi-account Batch validation error:", err)
		return
	}

	flattenedMultiBatchTx := multiBatchTx.Flatten()
	fmt.Println("⏳ Autofilling flattened multi-account Batch transaction...")
	// Only the second account needs a BatchSigner. The first signs the outer Batch.
	if err := client.AutofillMultisigned(&flattenedMultiBatchTx, 1); err != nil {
		fmt.Println("Autofill error:", err)
		return
	}

	fmt.Println("⏳ Signing multi-account Batch transaction...")
	if err := wallet.SignMultiBatch(user2Wallet, &flattenedMultiBatchTx, nil); err != nil {
		fmt.Println("Signing error:", err)
		return
	}

	// SubmitTxAndWait adds the outer signature without changing the prepared fields.
	response, err = client.SubmitTxAndWait(flattenedMultiBatchTx, &types.SubmitOptions{
		Autofill: false,
		Wallet:   &userWallet,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := checkPayments(client, response, receiverWallet.GetAddress(), len(multiBatchTx.RawTransactions)); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Multi-account Batch transaction submitted")
	fmt.Printf("🌐 Hash: %s\n", response.Hash.String())
	fmt.Printf("🌐 Validated: %t\n", response.Validated)
	fmt.Println()

	if err := printBalances(); err != nil {
		fmt.Println("Read balance:", err)
	}
}

// A validated outer Batch can succeed without applying its inner payments.
// Check the receiver's history in the same ledger as the Batch.
func checkPayments(client *websocket.Client, response *txrequests.TxResponse, receiver txnTypes.Address, expected int) error {
	if !response.Validated || response.Meta.TransactionResult != transaction.TesSUCCESS.String() {
		return fmt.Errorf("batch failed: validated=%t, result=%s", response.Validated, response.Meta.TransactionResult)
	}
	history, err := client.GetAccountTransactions(&account.TransactionsRequest{
		Account:     receiver,
		LedgerIndex: response.LedgerIndex,
	})
	if err != nil {
		return err
	}
	applied := 0
	for _, tx := range history.Transactions {
		if tx.Meta.ParentBatchID == nil || tx.Meta.ParentBatchID.String() != response.Hash.String() {
			continue
		}
		if tx.Validated && tx.Tx.TxType() == transaction.PaymentTx && tx.Meta.TransactionResult == transaction.TesSUCCESS.String() {
			applied++
		}
	}
	if applied != expected {
		return fmt.Errorf("found %d of %d expected payments for Batch %s", applied, expected, response.Hash)
	}
	return nil
}
