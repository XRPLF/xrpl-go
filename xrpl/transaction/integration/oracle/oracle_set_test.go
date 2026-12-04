package oracle

import (
	"encoding/hex"
	"strings"
	"testing"

	ledger "github.com/Patel-Raj11/xrpl-go/xrpl/ledger-entry-types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/account"
	queriesCommon "github.com/Patel-Raj11/xrpl-go/xrpl/queries/common"
	xrpledger "github.com/Patel-Raj11/xrpl-go/xrpl/queries/ledger"
	"github.com/Patel-Raj11/xrpl-go/xrpl/rpc"
	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil/integration"
	xrpltime "github.com/Patel-Raj11/xrpl-go/xrpl/time"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	"github.com/stretchr/testify/require"
)

func testIntegrationOracleSet(t *testing.T, client integration.Client) {
	t.Run("pass - base oracle set", func(t *testing.T) {
		runner := integration.NewRunner(t, client, &integration.RunnerConfig{WalletCount: 1})
		err := runner.Setup()
		require.NoError(t, err)
		defer runner.Teardown()

		owner := runner.GetWallet(0)
		currentLedger, err := client.GetLedger(&xrpledger.Request{
			LedgerIndex: queriesCommon.Validated,
		})
		require.NoError(t, err)

		closeTime := int64(currentLedger.Ledger.CloseTime)

		oracleSetTx := &transaction.OracleSet{
			BaseTx:           transaction.BaseTx{Account: owner.GetAddress()},
			OracleDocumentID: 1234,
			LastUpdateTime:   uint32(xrpltime.RippleTimeToUnixSeconds(closeTime)) + 20,
			PriceDataSeries: []ledger.PriceDataWrapper{
				{
					PriceData: ledger.PriceData{
						BaseAsset:  "XRP",
						QuoteAsset: "USD",
						AssetPrice: ledger.AssetPrice(740),
						Scale:      3,
					},
				},
				{
					PriceData: ledger.PriceData{
						BaseAsset:  "XRP",
						QuoteAsset: "INR",
						AssetPrice: ledger.AssetPrice(0xffffffffffffffff),
						Scale:      3,
					},
				},
			},
			Provider:   hex.EncodeToString([]byte("chainlink")),
			URI:        "6469645F6578616D706C65",
			AssetClass: hex.EncodeToString([]byte("currency")),
		}

		flatOracleSetTx := oracleSetTx.Flatten()
		_, err = runner.TestTransaction(&flatOracleSetTx, owner, "tesSUCCESS", nil)
		require.NoError(t, err)

		objects, err := client.GetAccountObjects(&account.ObjectsRequest{
			Account: owner.GetAddress(),
			Type:    account.OracleObject,
		})
		require.NoError(t, err)
		require.Len(t, objects.AccountObjects, 1, "there should be exactly one oracle on the ledger")

		oracle := integration.DecodeLedgerObject[ledger.Oracle](t, objects.AccountObjects[0])
		require.Equal(t, ledger.OracleEntry, oracle.LedgerEntryType)
		require.Zero(t, oracle.Flags)
		require.Equal(t, owner.GetAddress(), oracle.Owner)
		require.Equal(t, oracleSetTx.LastUpdateTime, oracle.LastUpdateTime)
		require.Equal(t, strings.ToLower(oracleSetTx.AssetClass), strings.ToLower(oracle.AssetClass))
		require.Equal(t, strings.ToLower(oracleSetTx.Provider), strings.ToLower(oracle.Provider))
		require.NotEmpty(t, oracle.OwnerNode)

		require.ElementsMatch(t, oracleSetTx.PriceDataSeries, oracle.PriceDataSeries)
	})
}

func TestIntegrationOracleSet_Websocket(t *testing.T) {
	env := integration.GetWebsocketEnv(t)
	client := websocket.NewClient(websocket.NewClientConfig().WithHost(env.Host).WithFaucetProvider(env.FaucetProvider))
	testIntegrationOracleSet(t, client)
}

func TestIntegrationOracleSet_RPCClient(t *testing.T) {
	env := integration.GetRPCEnv(t)
	clientCfg, err := rpc.NewClientConfig(env.Host, rpc.WithFaucetProvider(env.FaucetProvider))
	require.NoError(t, err)
	client := rpc.NewClient(clientCfg)
	testIntegrationOracleSet(t, client)
}
