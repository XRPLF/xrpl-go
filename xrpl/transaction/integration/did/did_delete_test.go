package did

import (
	"testing"

	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/account"
	"github.com/Patel-Raj11/xrpl-go/xrpl/rpc"
	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil/integration"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	"github.com/stretchr/testify/require"
)

type DIDDeleteTest struct {
	Name   string
	DIDSet *transaction.DIDSet
}

func testIntegrationDIDDelete(t *testing.T, client integration.Client) {
	runner := integration.NewRunner(t, client, &integration.RunnerConfig{WalletCount: 1})
	err := runner.Setup()
	require.NoError(t, err)
	defer runner.Teardown()

	wallet := runner.GetWallet(0)

	tt := []DIDDeleteTest{
		{
			Name: "pass - base",
			DIDSet: &transaction.DIDSet{
				BaseTx:      transaction.BaseTx{Account: wallet.GetAddress()},
				Data:        "617474657374",
				DIDDocument: "646F63",
				URI:         "6469645F6578616D706C65",
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.Name, func(t *testing.T) {
			flatDIDSet := tc.DIDSet.Flatten()
			_, err := runner.TestTransaction(&flatDIDSet, wallet, "tesSUCCESS", nil)
			require.NoError(t, err)

			objects, err := client.GetAccountObjects(&account.ObjectsRequest{
				Account: wallet.GetAddress(),
				Type:    account.DIDObject,
			})
			require.NoError(t, err)
			require.Len(t, objects.AccountObjects, 1, "there should be exactly one DID after DIDSet")

			didDeleteTx := &transaction.DIDDelete{
				BaseTx: transaction.BaseTx{Account: wallet.GetAddress()},
			}
			flatDIDDeleteTx := didDeleteTx.Flatten()
			_, err = runner.TestTransaction(&flatDIDDeleteTx, wallet, "tesSUCCESS", nil)
			require.NoError(t, err)

			objects, err = client.GetAccountObjects(&account.ObjectsRequest{
				Account: wallet.GetAddress(),
				Type:    account.DIDObject,
			})
			require.NoError(t, err)
			require.Empty(t, objects.AccountObjects, "there should be no DID on the ledger after DIDDelete")
		})
	}
}

func TestIntegrationDIDDelete_Websocket(t *testing.T) {
	env := integration.GetWebsocketEnv(t)
	client := websocket.NewClient(websocket.NewClientConfig().WithHost(env.Host).WithFaucetProvider(env.FaucetProvider))
	testIntegrationDIDDelete(t, client)
}

func TestIntegrationDIDDelete_RPCClient(t *testing.T) {
	env := integration.GetRPCEnv(t)
	clientCfg, err := rpc.NewClientConfig(env.Host, rpc.WithFaucetProvider(env.FaucetProvider))
	require.NoError(t, err)
	client := rpc.NewClient(clientCfg)
	testIntegrationDIDDelete(t, client)
}
