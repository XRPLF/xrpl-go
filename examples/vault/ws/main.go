package main

import (
	"fmt"

	"github.com/Patel-Raj11/xrpl-go/pkg/crypto"
	"github.com/Patel-Raj11/xrpl-go/xrpl/faucet"
	ledger "github.com/Patel-Raj11/xrpl-go/xrpl/ledger-entry-types"
	txrequests "github.com/Patel-Raj11/xrpl-go/xrpl/queries/transactions"
	transactions "github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/wallet"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	wstypes "github.com/Patel-Raj11/xrpl-go/xrpl/websocket/types"
)

func main() {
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

	fmt.Println("⏳ Connecting to server...")
	if err := client.Connect(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("⏳ Setting up wallet...")
	w, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Printf("Error creating wallet: %s\n", err)
		return
	}
	if err = client.FundWallet(&w); err != nil {
		fmt.Printf("Error funding wallet: %s\n", err)
		return
	}
	fmt.Println("💸 Wallet funded!")
	fmt.Println("💳 Wallet:", w.ClassicAddress)
	fmt.Println()

	submitOpts := &wstypes.SubmitOptions{
		Autofill: true,
		Wallet:   &w,
	}

	//
	// Create an XRP vault
	//
	fmt.Println("⏳ Creating XRP vault...")
	vaultCreate := &transactions.VaultCreate{
		BaseTx: transactions.BaseTx{
			Account: w.GetAddress(),
		},
		Asset: ledger.Asset{
			Currency: "XRP",
		},
	}

	response, err := client.SubmitTxAndWait(vaultCreate.Flatten(), submitOpts)
	if err != nil {
		fmt.Printf("Error submitting VaultCreate: %s\n", err)
		return
	}

	if err := checkResult(response, transactions.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Vault created!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	// Extract VaultID from metadata
	meta := response.Meta.AsTxObjMeta()
	var vaultID string
	for _, node := range meta.AffectedNodes {
		if node.CreatedNode != nil && node.CreatedNode.LedgerEntryType == ledger.VaultEntry {
			vaultID = node.CreatedNode.LedgerIndex
			break
		}
	}
	if vaultID == "" {
		fmt.Println("Vault ID not found in metadata")
		return
	}
	fmt.Printf("🌐 VaultID: %s\n", vaultID)
	fmt.Println()

	//
	// Deposit into the vault
	//
	fmt.Println("⏳ Depositing 1000000 drops into vault...")
	vaultDeposit := &transactions.VaultDeposit{
		BaseTx: transactions.BaseTx{
			Account: w.GetAddress(),
		},
		VaultID: types.Hash256(vaultID),
		Amount:  types.XRPCurrencyAmount(1000000),
	}

	response, err = client.SubmitTxAndWait(vaultDeposit.Flatten(), submitOpts)
	if err != nil {
		fmt.Printf("Error submitting VaultDeposit: %s\n", err)
		return
	}

	if err := checkResult(response, transactions.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Deposit successful!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	// Update vault settings
	//
	fmt.Println("⏳ Updating vault settings...")
	data := types.Data("DEADBEEF")
	vaultSet := &transactions.VaultSet{
		BaseTx: transactions.BaseTx{
			Account: w.GetAddress(),
		},
		VaultID: types.Hash256(vaultID),
		Data:    &data,
	}

	response, err = client.SubmitTxAndWait(vaultSet.Flatten(), submitOpts)
	if err != nil {
		fmt.Printf("Error submitting VaultSet: %s\n", err)
		return
	}

	if err := checkResult(response, transactions.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Vault settings updated!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	// Withdraw from the vault
	//
	fmt.Println("⏳ Withdrawing 1000000 drops from vault...")
	vaultWithdraw := &transactions.VaultWithdraw{
		BaseTx: transactions.BaseTx{
			Account: w.GetAddress(),
		},
		VaultID: types.Hash256(vaultID),
		Amount:  types.XRPCurrencyAmount(1000000),
	}

	response, err = client.SubmitTxAndWait(vaultWithdraw.Flatten(), submitOpts)
	if err != nil {
		fmt.Printf("Error submitting VaultWithdraw: %s\n", err)
		return
	}

	if err := checkResult(response, transactions.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Withdrawal successful!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()

	//
	// Delete the vault
	//
	fmt.Println("⏳ Deleting vault...")
	vaultDelete := &transactions.VaultDelete{
		BaseTx: transactions.BaseTx{
			Account: w.GetAddress(),
		},
		VaultID: types.Hash256(vaultID),
	}

	response, err = client.SubmitTxAndWait(vaultDelete.Flatten(), submitOpts)
	if err != nil {
		fmt.Printf("Error submitting VaultDelete: %s\n", err)
		return
	}

	if err := checkResult(response, transactions.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Vault deleted!")
	fmt.Printf("Hash: %s\n", response.Hash.String())
	fmt.Println()
}

//nolint:unparam // Keep the expected result explicit so readers can adapt the example.
func checkResult(response *txrequests.TxResponse, expected transactions.TxResult) error {
	if !response.Validated || response.Meta.TransactionResult != expected.String() {
		return fmt.Errorf("transaction failed: validated=%t, result=%s, expected=%s", response.Validated, response.Meta.TransactionResult, expected)
	}
	return nil
}
