package integration

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/rpc"
	"github.com/XRPLF/xrpl-go/xrpl/testutil/integration"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
	"github.com/stretchr/testify/require"
)

func testIntegrationTrustSet(t *testing.T, client integration.Client) {
	runner := integration.NewRunner(t, client, &integration.RunnerConfig{
		WalletCount: 2,
	})

	err := runner.Setup()
	require.NoError(t, err)
	defer runner.Teardown()

	issuer := runner.GetWallet(0)
	receiver := runner.GetWallet(1)

	// Steps run in order on one trust line; each step depends on the state left by the previous one.
	steps := []struct {
		name                          string
		qualityIn, qualityOut         *uint32
		wantQualityIn, wantQualityOut uint
	}{
		{name: "create line without qualities"},
		{
			name:           "set qualities < 1",
			qualityIn:      new(uint32(990000000)),
			qualityOut:     new(uint32(980000000)),
			wantQualityIn:  990000000,
			wantQualityOut: 980000000,
		},
		{
			name:           "set qualities > 1",
			qualityIn:      new(uint32(1010000000)),
			qualityOut:     new(uint32(1020000000)),
			wantQualityIn:  1010000000,
			wantQualityOut: 1020000000,
		},
		{
			name:           "omitted qualities stay unchanged",
			wantQualityIn:  1010000000,
			wantQualityOut: 1020000000,
		},
		{
			name:           "explicit zero clears QualityIn only",
			qualityIn:      new(uint32(0)),
			wantQualityIn:  0,
			wantQualityOut: 1020000000,
		},
		{
			name:           "explicit zero clears QualityOut only",
			qualityOut:     new(uint32(0)),
			wantQualityIn:  0,
			wantQualityOut: 0,
		},
	}

	limit := types.IssuedCurrencyAmount{
		Currency: "USD",
		Issuer:   receiver.GetAddress(),
		Value:    "100000000000000",
	}

	for _, step := range steps {
		trustSet := transaction.TrustSet{
			BaseTx: transaction.BaseTx{
				Account: issuer.GetAddress(),
			},
			LimitAmount: limit,
			QualityIn:   step.qualityIn,
			QualityOut:  step.qualityOut,
		}
		flatTx := trustSet.Flatten()
		_, err := runner.TestSuccessfulTransactionAndWait(&flatTx, issuer, nil)
		require.NoError(t, err, step.name)

		accountLines, err := client.GetAccountLines(&account.LinesRequest{
			Account:     issuer.GetAddress(),
			LedgerIndex: common.Validated,
		})
		require.NoError(t, err, step.name)
		require.Len(t, accountLines.Lines, 1, step.name)
		require.Equal(t, step.wantQualityIn, accountLines.Lines[0].QualityIn, step.name)
		require.Equal(t, step.wantQualityOut, accountLines.Lines[0].QualityOut, step.name)
	}
}

func testIntegrationFrozenTrustlineTrustSet(t *testing.T, client integration.Client) {
	runner := integration.NewRunner(t, client, &integration.RunnerConfig{
		WalletCount: 2,
	})

	err := runner.Setup()
	require.NoError(t, err)
	defer runner.Teardown()

	issuer := runner.GetWallet(0)
	receiver := runner.GetWallet(1)

	t.Run("pass - frozen trustline test", func(t *testing.T) {
		trustSet := &transaction.TrustSet{
			BaseTx: transaction.BaseTx{
				Account: issuer.GetAddress(),
			},
			LimitAmount: types.IssuedCurrencyAmount{
				Currency: "USD",
				Issuer:   receiver.GetAddress(),
				Value:    "100000000000000",
			},
		}
		trustSet.SetSetDeepFreezeFlag()
		trustSet.SetSetFreezeFlag()
		flatSetupTx := trustSet.Flatten()
		_, err := runner.TestTransaction(&flatSetupTx, issuer, "tesSUCCESS", nil)
		require.NoError(t, err)

		accountLines, err := client.GetAccountLines(&account.LinesRequest{
			Account: issuer.GetAddress(),
		})
		require.NoError(t, err)
		require.Len(t, accountLines.Lines, 1)

		rippleState := accountLines.Lines[0]

		require.True(t, rippleState.Freeze)
	})
}

func TestIntegrationTrustSet_Websocket(t *testing.T) {
	env := integration.GetWebsocketEnv(t)
	client := websocket.NewClient(websocket.NewClientConfig().WithHost(env.Host).WithFaucetProvider(env.FaucetProvider))
	testIntegrationTrustSet(t, client)
	testIntegrationFrozenTrustlineTrustSet(t, client)
}

func TestIntegrationTrustSet_RPCClient(t *testing.T) {
	env := integration.GetRPCEnv(t)
	clientCfg, err := rpc.NewClientConfig(env.Host, rpc.WithFaucetProvider(env.FaucetProvider))
	require.NoError(t, err)
	client := rpc.NewClient(clientCfg)
	testIntegrationTrustSet(t, client)
	testIntegrationFrozenTrustlineTrustSet(t, client)
}
