package main

import (
	"fmt"

	"github.com/Patel-Raj11/xrpl-go/pkg/crypto"
	"github.com/Patel-Raj11/xrpl-go/xrpl/faucet"
	txrequests "github.com/Patel-Raj11/xrpl-go/xrpl/queries/transactions"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	txnTypes "github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/wallet"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket/types"
)

func main() {
	// Connect to the XRPL devnet
	fmt.Println("⏳ Connecting to devnet...")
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
		fmt.Println("❌ Error connecting to devnet:", err)
		return
	}

	if !client.IsConnected() {
		fmt.Println("❌ Failed to connect to devnet")
		return
	}
	fmt.Println("✅ Connected to devnet")
	fmt.Println()

	// Fund wallets
	fmt.Println("⏳ Funding wallets...")

	// Create and fund the NFT minter wallet
	nftMinter, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println("❌ Error creating NFT minter wallet:", err)
		return
	}
	if err := client.FundWallet(&nftMinter); err != nil {
		fmt.Println("❌ Error funding NFT minter wallet:", err)
		return
	}
	fmt.Println("💸 NFT minter wallet funded!")

	// Create and fund the NFT buyer wallet
	nftBuyer, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Println("❌ Error creating NFT buyer wallet:", err)
		return
	}
	if err := client.FundWallet(&nftBuyer); err != nil {
		fmt.Println("❌ Error funding NFT buyer wallet:", err)
		return
	}
	fmt.Println("💸 NFT buyer wallet funded!")
	fmt.Println()

	// Mint an NFT
	fmt.Println("⏳ Minting NFT...")
	nftMint := transaction.NFTokenMint{
		BaseTx: transaction.BaseTx{
			Account:         nftMinter.ClassicAddress,
			TransactionType: transaction.NFTokenMintTx,
		},
		Destination:  nftBuyer.ClassicAddress,
		Amount:       txnTypes.XRPCurrencyAmount(1000000), // 1 XRP
		NFTokenTaxon: 0,
		URI:          txnTypes.NFTokenURI("68747470733A2F2F676F6F676C652E636F6D"), // https://google.com
	}
	nftMint.SetTransferableFlag()

	responseMint, err := client.SubmitTxAndWait(nftMint.Flatten(), &types.SubmitOptions{
		Autofill: true,
		Wallet:   &nftMinter,
	})
	if err != nil {
		fmt.Println("❌ Error minting NFT:", err)
		return
	}
	if err := checkResult(responseMint, transaction.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}
	fmt.Println("✅ NFT minted successfully! - 🌎 Hash:", responseMint.Hash)
	fmt.Println()

	// Extract the NFT token offer ID from the transaction metadata
	fmt.Println("⏳ Extracting offer ID...")
	metaMap := responseMint.Meta.AsNFTokenMintMetadata()

	if metaMap.OfferID == nil {
		fmt.Println("❌ offer_id not found or not a string")
		return
	}

	fmt.Println("🌎 offer_id:", *metaMap.OfferID)
	fmt.Println()

	// Accept the NFT offer
	fmt.Println("⏳ Accepting NFT offer...")
	nftAccept := transaction.NFTokenAcceptOffer{
		BaseTx: transaction.BaseTx{
			Account:         nftBuyer.ClassicAddress,
			TransactionType: transaction.NFTokenAcceptOfferTx,
		},
		NFTokenSellOffer: txnTypes.Hash256(*metaMap.OfferID),
	}

	response, err := client.SubmitTxAndWait(nftAccept.Flatten(), &types.SubmitOptions{
		Autofill: true,
		Wallet:   &nftBuyer,
	})
	if err != nil {
		fmt.Println("❌ Error accepting NFT offer:", err)
		return
	}
	if err := checkResult(response, transaction.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}
	fmt.Println("✅ NFT offer accepted successfully! - 🌎 Hash:", response.Hash)
}

func checkResult(response *txrequests.TxResponse, expected transaction.TxResult) error {
	if !response.Validated || response.Meta.TransactionResult != expected.String() {
		return fmt.Errorf("transaction failed: validated=%t, result=%s, expected=%s", response.Validated, response.Meta.TransactionResult, expected)
	}
	return nil
}
