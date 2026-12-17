package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	qledger "github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	txrequests "github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	xrpltime "github.com/XRPLF/xrpl-go/xrpl/time"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
	wstypes "github.com/XRPLF/xrpl-go/xrpl/websocket/types"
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

	// Use the last validated close time for this sample observation.
	// OracleSet needs Unix seconds, while the ledger reports Ripple seconds.
	current, err := client.GetLedger(&qledger.Request{LedgerIndex: common.Validated})
	if err != nil {
		fmt.Println(err)
		return
	}
	if current.Ledger == nil {
		fmt.Println("Missing validated ledger")
		return
	}
	lastUpdatedTime, ok := typecheck.ToUint32(xrpltime.RippleTimeToUnixSeconds(int64(current.Ledger.CloseTime)))
	if !ok {
		fmt.Println("Oracle timestamp is out of uint32 range")
		return
	}
	oracleDocumentID := uint32(1)

	oracleSet := transaction.OracleSet{
		BaseTx: transaction.BaseTx{
			Account:         oracleIssuer.GetAddress(),
			TransactionType: transaction.OracleSetTx,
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

	if _, err := oracleSet.Validate(); err != nil {
		fmt.Println(err)
		return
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
			Account:         oracleIssuer.GetAddress(),
			TransactionType: transaction.OracleDeleteTx,
		},
		OracleDocumentID: oracleDocumentID,
	}

	if _, err := oracleDelete.Validate(); err != nil {
		fmt.Println(err)
		return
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
