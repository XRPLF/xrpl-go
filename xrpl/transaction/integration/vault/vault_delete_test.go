package vault

import (
	"testing"

	"github.com/Patel-Raj11/xrpl-go/xrpl/ledger-entry-types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/account"
	"github.com/Patel-Raj11/xrpl-go/xrpl/rpc"
	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil/integration"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	"github.com/stretchr/testify/require"
)

type vaultDeleteTest struct {
	Name        string
	VaultCreate *transaction.VaultCreate
	VaultDelete *transaction.VaultDelete
}

func integrationTestVaultDelete(t *testing.T, client integration.Client) {
	runner := integration.NewRunner(t, client, &integration.RunnerConfig{WalletCount: 1})
	err := runner.Setup()
	require.NoError(t, err)
	defer runner.Teardown()

	owner := runner.GetWallet(0)

	tt := []vaultDeleteTest{
		{
			Name: "pass - delete empty vault",
			VaultCreate: &transaction.VaultCreate{
				BaseTx: transaction.BaseTx{Account: owner.GetAddress()},
				Asset:  ledger.Asset{Currency: "XRP"},
			},
			VaultDelete: &transaction.VaultDelete{
				BaseTx: transaction.BaseTx{Account: owner.GetAddress()},
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.Name, func(t *testing.T) {
			flatVaultCreateTx := tc.VaultCreate.Flatten()
			_, err = runner.TestTransaction(&flatVaultCreateTx, owner, "tesSUCCESS", nil)
			require.NoError(t, err)

			vaultObjects, err := client.GetAccountObjects(&account.ObjectsRequest{
				Account: owner.GetAddress(),
				Type:    account.VaultObject,
			})
			require.NoError(t, err)
			require.Len(t, vaultObjects.AccountObjects, 1)

			tc.VaultDelete.VaultID = types.Hash256(vaultObjects.AccountObjects[0]["index"].(string))
			flatVaultDeleteTx := tc.VaultDelete.Flatten()
			_, err = runner.TestTransaction(&flatVaultDeleteTx, owner, "tesSUCCESS", nil)
			require.NoError(t, err)

			objects, err := client.GetAccountObjects(&account.ObjectsRequest{
				Account: owner.GetAddress(),
				Type:    account.VaultObject,
			})
			require.NoError(t, err)
			require.Empty(t, objects.AccountObjects)
		})
	}
}

func TestIntegrationVaultDelete_Websocket(t *testing.T) {
	env := integration.GetWebsocketEnv(t)
	client := websocket.NewClient(websocket.NewClientConfig().WithHost(env.Host).WithFaucetProvider(env.FaucetProvider))
	integrationTestVaultDelete(t, client)
}

func TestIntegrationVaultDelete_RPCClient(t *testing.T) {
	env := integration.GetRPCEnv(t)
	clientCfg, err := rpc.NewClientConfig(env.Host, rpc.WithFaucetProvider(env.FaucetProvider))
	require.NoError(t, err)
	client := rpc.NewClient(clientCfg)
	integrationTestVaultDelete(t, client)
}
