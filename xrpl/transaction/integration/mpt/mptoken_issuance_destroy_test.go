package mpt

import (
	"testing"

	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/account"
	"github.com/Patel-Raj11/xrpl-go/xrpl/rpc"
	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil/integration"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	"github.com/stretchr/testify/require"
)

type MPTokenIssuanceDestroyTest struct {
	Name                  string
	MPTokenIssuanceCreate *transaction.MPTokenIssuanceCreate
}

func testIntegrationMptTokenIssuanceDestroy(t *testing.T, client integration.Client) {
	runner := integration.NewRunner(t, client, &integration.RunnerConfig{
		WalletCount: 1,
	})

	err := runner.Setup()
	require.NoError(t, err)
	defer runner.Teardown()

	sender := runner.GetWallet(0)
	encodedMetadata, err := testIntegrationMptTokenCreationMetadata()
	require.NoError(t, err)
	assetScale := uint8(2)
	maxAmount := types.MPTAmount(10000)

	tt := []MPTokenIssuanceDestroyTest{
		{
			Name: "pass - base",
			MPTokenIssuanceCreate: &transaction.MPTokenIssuanceCreate{
				BaseTx: transaction.BaseTx{
					Account: sender.GetAddress(),
				},
				MaximumAmount:   &maxAmount,
				AssetScale:      &assetScale,
				MPTokenMetadata: &encodedMetadata,
			},
		},
	}
	for _, tc := range tt {
		t.Run(tc.Name, func(t *testing.T) {
			flatIssuanceCreateTx := tc.MPTokenIssuanceCreate.Flatten()
			_, err := runner.TestTransaction(&flatIssuanceCreateTx, sender, "tesSUCCESS", nil)
			require.NoError(t, err)

			accountObjects, err := client.GetAccountObjects(&account.ObjectsRequest{
				Account: sender.GetAddress(),
				Type:    account.MPTIssuanceObject,
			})
			require.NoError(t, err)
			require.Len(t, accountObjects.AccountObjects, 1)

			issuanceTokenID := accountObjects.AccountObjects[0]["mpt_issuance_id"].(string)
			deleteTx := transaction.MPTokenIssuanceDestroy{
				BaseTx: transaction.BaseTx{
					Account: sender.GetAddress(),
				},
				MPTokenIssuanceID: issuanceTokenID,
			}
			flatIssuanceDeleteTx := deleteTx.Flatten()
			_, err = runner.TestTransaction(&flatIssuanceDeleteTx, sender, "tesSUCCESS", nil)
			require.NoError(t, err)
			accountObjectsFinal, err := client.GetAccountObjects(&account.ObjectsRequest{
				Account: sender.GetAddress(),
				Type:    account.MPTIssuanceObject,
			})
			require.NoError(t, err)
			require.Empty(t, accountObjectsFinal.AccountObjects)
		})
	}
}

func TestIntegrationMPTokenIssuanceDestroy_Websocket(t *testing.T) {
	env := integration.GetWebsocketEnv(t)
	client := websocket.NewClient(websocket.NewClientConfig().WithHost(env.Host).WithFaucetProvider(env.FaucetProvider))
	testIntegrationMptTokenIssuanceDestroy(t, client)
}

func TestIntegrationMPTokenIssuanceDestroy_RPCClient(t *testing.T) {
	env := integration.GetRPCEnv(t)
	clientCfg, err := rpc.NewClientConfig(env.Host, rpc.WithFaucetProvider(env.FaucetProvider))
	require.NoError(t, err)
	client := rpc.NewClient(clientCfg)
	testIntegrationMptTokenIssuanceDestroy(t, client)
}
