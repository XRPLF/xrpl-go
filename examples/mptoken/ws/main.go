package main

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	transactions "github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
)

func main() {
	fmt.Println("⏳ Connecting to testnet...")
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233").
			WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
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
		panic("Failed to connect to testnet")
	}

	fmt.Println("✅ Connected to testnet")
	fmt.Println()

	fmt.Println("⏳ Funding issuer...")
	// Create and fund the cold wallet (issuer)
	issuerWallet, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println("❌ Error creating cold wallet:", err)
		return
	}
	if err := client.FundWallet(&issuerWallet); err != nil {
		fmt.Println("❌ Error funding cold wallet:", err)
		return
	}
	fmt.Println("💸 Cold wallet funded!")

	amount := types.MPTAmount(10000)

	fmt.Println("⏳ Creating an MPT issuance...")
	// Create the MPTokenIssuanceCreate transaction.
	issuanceTx := &transactions.MPTokenIssuanceCreate{
		BaseTx: transactions.BaseTx{
			Account:         issuerWallet.GetAddress(),
			TransactionType: transactions.MPTokenIssuanceCreateTx,
		},
		AssetScale:      types.AssetScale(2),
		TransferFee:     types.TransferFee(314),
		MaximumAmount:   &amount,
		MPTokenMetadata: types.MPTokenMetadata("464F4F"), // "FOO" in hex
	}
	// Since TransferFee is provided, enable the TfMPTCanTransfer flag.
	issuanceTx.SetMPTCanTransferFlag()

	if _, err := issuanceTx.Validate(); err != nil {
		fmt.Println("Invalid issuance:", err)
		return
	}

	// Flatten, autofill, sign, and submit the transaction.
	flattenedTx := issuanceTx.Flatten()
	if err := client.Autofill(&flattenedTx); err != nil {
		fmt.Println("❌ Error autofilling issuance transaction:", err)
		return
	}

	txBlob, _, err := issuerWallet.Sign(flattenedTx)
	if err != nil {
		fmt.Println("❌ Error signing issuance transaction:", err)
		return
	}

	response, err := client.SubmitTxBlobAndWait(txBlob, false)
	if err != nil {
		fmt.Println("❌ Error submitting issuance transaction:", err)
		return
	}

	if !response.Validated || response.Meta.TransactionResult != transactions.TesSUCCESS.String() {
		fmt.Printf("❌ MPToken issuance failed: validated=%t, result=%s\n", response.Validated, response.Meta.TransactionResult)
		return
	}

	fmt.Println("✅ MPToken Issuance Create transaction validated!")
	fmt.Println("🌐 Transaction Hash:", response.Hash.String())
	if id := response.Meta.MPTIssuanceID; id != nil {
		fmt.Println("MPT issuance ID:", id.String())
	}
}
