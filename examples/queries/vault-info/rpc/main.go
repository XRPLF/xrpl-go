package main

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/vault"
	"github.com/XRPLF/xrpl-go/xrpl/rpc"
	rpctypes "github.com/XRPLF/xrpl-go/xrpl/rpc/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

func main() {
	cfg, err := rpc.NewClientConfig(
		"https://s.devnet.rippletest.net:51234/",
		rpc.WithFaucetProvider(faucet.NewDevnetFaucetProvider()),
	)
	if err != nil {
		panic(err)
	}

	client := rpc.NewClient(cfg)

	// Create an empty XRP vault so the query does not depend on a saved ID.
	w, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println("❌ Error creating wallet:", err)
		return
	}
	fmt.Println("⏳ Funding wallet...")
	if err := client.FundWallet(&w); err != nil {
		fmt.Println("❌ Error funding wallet:", err)
		return
	}

	fmt.Println("⏳ Creating XRP vault...")
	create := transaction.VaultCreate{
		BaseTx: transaction.BaseTx{Account: w.ClassicAddress},
		Asset:  ledger.Asset{Currency: "XRP"},
	}
	response, err := client.SubmitTxAndWait(create.Flatten(), &rpctypes.SubmitOptions{
		Autofill: true,
		Wallet:   &w,
	})
	if err != nil {
		fmt.Println("❌ Error creating vault:", err)
		return
	}
	if !response.Validated || response.Meta.TransactionResult != transaction.TesSUCCESS.String() {
		fmt.Println("❌ Vault creation failed:", response.Meta.TransactionResult)
		return
	}
	fmt.Printf("🌐 Hash: %s\n", response.Hash.String())

	var vaultID string
	for _, node := range response.Meta.AsTxObjMeta().AffectedNodes {
		if node.CreatedNode != nil && node.CreatedNode.LedgerEntryType == "Vault" {
			vaultID = node.CreatedNode.LedgerIndex
			break
		}
	}
	if vaultID == "" {
		fmt.Println("❌ Vault ID not found in metadata")
		return
	}

	// Query the vault created by this run.
	fmt.Println("⏳ Fetching vault info...")
	res, err := client.GetVaultInfo(&vault.InfoRequest{
		VaultID: vaultID,
	})
	if err != nil {
		fmt.Printf("❌ Error querying vault info: %s\n", err)
		return
	}

	fmt.Println("✅ Vault info retrieved:")
	fmt.Printf("  Owner: %s\n", res.Vault.Owner)
	fmt.Printf("  Account: %s\n", res.Vault.Account)
	// An empty vault can omit the asset totals. Don't treat an omitted value as a number.
	if res.Vault.AssetsTotal != "" {
		fmt.Printf("  AssetsTotal: %s\n", res.Vault.AssetsTotal)
	}
	if res.Vault.AssetsAvailable != "" {
		fmt.Printf("  AssetsAvailable: %s\n", res.Vault.AssetsAvailable)
	}
	if !res.Validated {
		fmt.Println("This snapshot is provisional. Query the validated ledger before using it as final.")
	}
	fmt.Println()
}
