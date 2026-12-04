package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Patel-Raj11/xrpl-go/pkg/crypto"
	"github.com/Patel-Raj11/xrpl-go/pkg/typecheck"
	"github.com/Patel-Raj11/xrpl-go/xrpl/currency"
	"github.com/Patel-Raj11/xrpl-go/xrpl/faucet"
	"github.com/Patel-Raj11/xrpl-go/xrpl/ledger-entry-types"
	txrequests "github.com/Patel-Raj11/xrpl-go/xrpl/queries/transactions"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/wallet"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	wstypes "github.com/Patel-Raj11/xrpl-go/xrpl/websocket/types"
)

func printJSON(data any) {
	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Printf("❌ Error marshaling to JSON: %s\n", err)
		return
	}
	fmt.Println(string(jsonBytes))
}

func main() {
	// Setup client
	fmt.Println("⏳ Setting up testnet WebSocket client...")
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233").
			WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
	)
	defer func() {
		if err := client.Disconnect(); err != nil {
			fmt.Printf("Error disconnecting: %s\n", err)
		}
	}()

	if err := client.Connect(); err != nil {
		fmt.Printf("❌ Error connecting to testnet: %s\n", err)
		return
	}

	if !client.IsConnected() {
		fmt.Println("❌ Failed to connect to testnet")
		return
	}

	fmt.Println("✅ Connected to testnet")
	fmt.Println()

	//
	// Configure wallets
	//
	fmt.Println("⏳ Setting up wallets...")
	oracleIssuer, err := wallet.New(crypto.ED25519())
	if err != nil {
		fmt.Printf("❌ Error creating oracle issuer wallet: %s\n", err)
		return
	}
	err = client.FundWallet(&oracleIssuer)
	if err != nil {
		fmt.Printf("❌ Error funding oracle issuer wallet: %s\n", err)
		return
	}
	fmt.Println("💸 Oracle issuer wallet funded!")
	fmt.Println()

	//
	// Create oracle set transaction
	//
	fmt.Println("⏳ Creating oracle set transaction...")

	// 1 minute ago
	lastUpdatedTime, ok := typecheck.ToUint32(time.Now().Add(-time.Second).Unix())
	if !ok {
		fmt.Println("❌ current timestamp is out of uint32 range")
		return
	}
	oracleDocumentID := uint32(1)

	oracleSet := transaction.OracleSet{
		BaseTx: transaction.BaseTx{
			Account: oracleIssuer.ClassicAddress,
		},
		OracleDocumentID: oracleDocumentID,
		LastUpdateTime:   lastUpdatedTime,
		URI:              hex.EncodeToString([]byte("https://example.com")),
		Provider:         hex.EncodeToString([]byte("Chainlink")),
		AssetClass:       hex.EncodeToString([]byte("currency")),
		PriceDataSeries: []ledger.PriceDataWrapper{
			{
				PriceData: ledger.PriceData{
					BaseAsset:  currency.ConvertStringToHex("ACGB"),
					QuoteAsset: "USD",
					AssetPrice: ledger.AssetPrice(123),
					Scale:      3,
				},
			},
		},
	}

	flatOracleSet := oracleSet.Flatten()

	fmt.Println("📄 Oracle Set Transaction JSON:")
	printJSON(flatOracleSet)
	fmt.Println()

	response, err := client.SubmitTxAndWait(flatOracleSet, &wstypes.SubmitOptions{
		Wallet:   &oracleIssuer,
		Autofill: true,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := checkResult(response, transaction.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Oracle set transaction submitted")
	fmt.Printf("🌐 Hash: %s\n", response.Hash.String())
	fmt.Printf("🌐 Validated: %t\n", response.Validated)
	fmt.Println()

	// Delete oracle
	fmt.Println("⏳ Deleting oracle...")

	oracleDelete := transaction.OracleDelete{
		BaseTx: transaction.BaseTx{
			Account: oracleIssuer.ClassicAddress,
		},
		OracleDocumentID: oracleDocumentID,
	}

	flatOracleDelete := oracleDelete.Flatten()

	fmt.Println("📄 Oracle Delete Transaction JSON:")
	printJSON(flatOracleDelete)
	fmt.Println()

	responseDelete, err := client.SubmitTxAndWait(flatOracleDelete, &wstypes.SubmitOptions{
		Wallet:   &oracleIssuer,
		Autofill: true,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := checkResult(responseDelete, transaction.TesSUCCESS); err != nil {
		fmt.Println("❌", err)
		return
	}

	fmt.Println("✅ Oracle deleted")
	fmt.Printf("🌐 Hash: %s\n", responseDelete.Hash.String())
	fmt.Printf("🌐 Validated: %t\n", responseDelete.Validated)
}

func checkResult(response *txrequests.TxResponse, expected transaction.TxResult) error {
	if !response.Validated || response.Meta.TransactionResult != expected.String() {
		return fmt.Errorf("transaction failed: validated=%t, result=%s, expected=%s", response.Validated, response.Meta.TransactionResult, expected)
	}
	return nil
}
