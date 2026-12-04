package payment

import (
	"os"
	"testing"

	addresscodec "github.com/Patel-Raj11/xrpl-go/address-codec"
	"github.com/Patel-Raj11/xrpl-go/xrpl/hash"
	clientinternal "github.com/Patel-Raj11/xrpl-go/xrpl/internal/client"
	ledger "github.com/Patel-Raj11/xrpl-go/xrpl/ledger-entry-types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/account"
	"github.com/Patel-Raj11/xrpl-go/xrpl/rpc"
	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil/integration"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/websocket"
	"github.com/stretchr/testify/require"
)

func testIntegrationPayment(t *testing.T, client integration.Client) {
	runner := integration.NewRunner(t, client, &integration.RunnerConfig{WalletCount: 2})
	err := runner.Setup()
	require.NoError(t, err)
	defer runner.Teardown()

	sender := runner.GetWallet(0)
	receiver := runner.GetWallet(1)

	t.Run("pass - base payment", func(t *testing.T) {
		paymentTx := &transaction.Payment{
			BaseTx:      transaction.BaseTx{Account: sender.GetAddress()},
			Amount:      types.XRPCurrencyAmount(1000),
			Destination: receiver.GetAddress(),
		}
		flatPaymentTx := paymentTx.Flatten()
		_, err = runner.TestTransaction(&flatPaymentTx, sender, "tesSUCCESS", nil)
		require.NoError(t, err)
	})

	t.Run("pass - X-address autofill and network identity", func(t *testing.T) {
		testnetAddress := os.Getenv(integration.IntegrationEnvVar) != string(integration.LocalnetEnv)
		sourceXAddress, err := addresscodec.ClassicAddressToXAddress(
			sender.GetAddress().String(),
			0,
			true,
			testnetAddress,
		)
		require.NoError(t, err)
		destinationXAddress, err := addresscodec.ClassicAddressToXAddress(
			receiver.GetAddress().String(),
			14,
			true,
			testnetAddress,
		)
		require.NoError(t, err)

		paymentTx := &transaction.Payment{
			BaseTx:      transaction.BaseTx{Account: types.Address(sourceXAddress)},
			Amount:      types.XRPCurrencyAmount(1000),
			Destination: types.Address(destinationXAddress),
		}
		flatPaymentTx := paymentTx.Flatten()
		_, err = runner.TestTransaction(&flatPaymentTx, sender, "tesSUCCESS", nil)
		require.NoError(t, err)
		networkID, buildVersion := client.NetworkIdentity()
		networkIDRequired, err := clientinternal.NetworkIDRequired(clientinternal.NetworkIdentity{
			NetworkID:    networkID,
			BuildVersion: buildVersion,
		})
		require.NoError(t, err)
		require.Equal(t, sender.GetAddress().String(), flatPaymentTx["Account"])
		require.Equal(t, uint32(0), flatPaymentTx["SourceTag"])
		require.Equal(t, receiver.GetAddress().String(), flatPaymentTx["Destination"])
		require.Equal(t, uint32(14), flatPaymentTx["DestinationTag"])
		if networkIDRequired {
			require.NotNil(t, networkID)
			require.Equal(t, *networkID, flatPaymentTx["NetworkID"])
		} else {
			require.NotContains(t, flatPaymentTx, "NetworkID")
		}
	})

	t.Run("pass - payment specifying amount field", func(t *testing.T) {
		paymentTx := &transaction.Payment{
			BaseTx:      transaction.BaseTx{Account: sender.GetAddress()},
			Amount:      types.XRPCurrencyAmount(1000),
			Destination: receiver.GetAddress(),
		}
		flatPaymentTx := paymentTx.Flatten()
		res, err := runner.TestTransaction(&flatPaymentTx, sender, "tesSUCCESS", nil)
		require.NoError(t, err)
		require.Equal(t, 0, res.EngineResultCode)
		require.Equal(t, "1000", res.Tx["Amount"])
	})

	t.Run("pass - payment specifying delivery max field", func(t *testing.T) {
		paymentTx := &transaction.Payment{
			BaseTx:      transaction.BaseTx{Account: sender.GetAddress()},
			DeliverMax:  types.XRPCurrencyAmount(1000),
			Destination: receiver.GetAddress(),
		}
		flatPaymentTx := paymentTx.Flatten()
		res, err := runner.TestTransaction(&flatPaymentTx, sender, "tesSUCCESS", nil)
		require.NoError(t, err)
		require.Equal(t, 0, res.EngineResultCode)
		require.Equal(t, "1000", res.Tx["Amount"])
	})

	t.Run("pass - payment with identical DeliverMax and Amount fields", func(t *testing.T) {
		paymentTx := &transaction.Payment{
			BaseTx:      transaction.BaseTx{Account: sender.GetAddress()},
			Amount:      types.XRPCurrencyAmount(1000),
			DeliverMax:  types.XRPCurrencyAmount(1000),
			Destination: receiver.GetAddress(),
		}
		flatPaymentTx := paymentTx.Flatten()
		res, err := runner.TestTransaction(&flatPaymentTx, sender, "tesSUCCESS", nil)
		require.NoError(t, err)
		require.Equal(t, 0, res.EngineResultCode)
		require.Equal(t, "1000", res.Tx["Amount"])
	})

	t.Run("pass - MPT payment", func(t *testing.T) {
		issuer := sender
		holder := receiver

		mptIssuanceCreateTx := &transaction.MPTokenIssuanceCreate{
			BaseTx: transaction.BaseTx{Account: issuer.GetAddress()},
		}
		flatMptIssuanceCreateTx := mptIssuanceCreateTx.Flatten()
		res, err := runner.TestTransaction(&flatMptIssuanceCreateTx, issuer, "tesSUCCESS", nil)
		require.NoError(t, err)

		sequence := integration.TxFieldUint32(t, res.Tx, "Sequence")

		mptID, err := hash.MPTID(sequence, issuer.GetAddress().String())
		require.NoError(t, err)

		objects, err := client.GetAccountObjects(&account.ObjectsRequest{
			Account: issuer.GetAddress(),
			Type:    account.MPTIssuanceObject,
		})
		require.NoError(t, err)
		require.Len(t, objects.AccountObjects, 1, "should be exactly one issuance on the ledger")

		issuance := integration.DecodeLedgerObject[ledger.MPTokenIssuance](t, objects.AccountObjects[0])
		require.Equal(t, ledger.MPTokenIssuanceEntry, issuance.LedgerEntryType)
		require.Equal(t, issuer.GetAddress(), issuance.Issuer)
		require.Equal(t, sequence, issuance.Sequence)

		mptTokenAuthTx := &transaction.MPTokenAuthorize{
			BaseTx:            transaction.BaseTx{Account: holder.GetAddress()},
			MPTokenIssuanceID: mptID,
		}
		flatMptTokenAuthTx := mptTokenAuthTx.Flatten()
		_, err = runner.TestTransaction(&flatMptTokenAuthTx, holder, "tesSUCCESS", nil)
		require.NoError(t, err)

		objects, err = client.GetAccountObjects(&account.ObjectsRequest{
			Account: holder.GetAddress(),
			Type:    account.MPTokenObject,
		})
		require.NoError(t, err)
		require.Len(t, objects.AccountObjects, 1, "holder owns 1 MPToken on the ledger")

		heldToken := integration.DecodeLedgerObject[ledger.MPToken](t, objects.AccountObjects[0])
		require.Equal(t, ledger.MPTokenEntry, heldToken.LedgerEntryType)
		require.Equal(t, holder.GetAddress(), heldToken.Account)
		require.Equal(t, types.Hash192(mptID), heldToken.MPTokenIssuanceID)

		paymentAmount := "100"
		paymentTx := &transaction.Payment{
			BaseTx: transaction.BaseTx{Account: issuer.GetAddress()},
			Amount: types.MPTCurrencyAmount{
				MPTIssuanceID: mptID,
				Value:         paymentAmount,
			},
			Destination: holder.GetAddress(),
		}
		flatPaymentTx := paymentTx.Flatten()
		_, err = runner.TestTransaction(&flatPaymentTx, issuer, "tesSUCCESS", nil)
		require.NoError(t, err)

		objects, err = client.GetAccountObjects(&account.ObjectsRequest{
			Account: issuer.GetAddress(),
			Type:    account.MPTIssuanceObject,
		})
		require.NoError(t, err)
		require.Len(t, objects.AccountObjects, 1)

		issuance = integration.DecodeLedgerObject[ledger.MPTokenIssuance](t, objects.AccountObjects[0])
		require.Equal(t, paymentAmount, issuance.OutstandingAmount)

		objects, err = client.GetAccountObjects(&account.ObjectsRequest{
			Account: holder.GetAddress(),
			Type:    account.MPTokenObject,
		})
		require.NoError(t, err)
		require.Len(t, objects.AccountObjects, 1)

		heldToken = integration.DecodeLedgerObject[ledger.MPToken](t, objects.AccountObjects[0])
		require.Equal(t, paymentAmount, heldToken.MPTAmount)
	})
}

func testIntegrationPaymentPaths(t *testing.T, client integration.Client) {
	runner := integration.NewRunner(t, client, &integration.RunnerConfig{WalletCount: 3})
	require.NoError(t, runner.Setup())
	defer runner.Teardown()

	issuer, sender, receiver := runner.GetWallet(0), runner.GetWallet(1), runner.GetWallet(2)
	accountSet := transaction.AccountSet{
		BaseTx:  transaction.BaseTx{Account: issuer.GetAddress()},
		SetFlag: transaction.AsfDefaultRipple,
	}
	flat := accountSet.Flatten()
	_, err := runner.TestSuccessfulTransactionAndWait(&flat, issuer, nil)
	require.NoError(t, err)

	usd := types.IssuedCurrencyAmount{Currency: "USD", Issuer: issuer.GetAddress(), Value: "10"}
	for _, holder := range runner.GetWallets()[1:] {
		trustSet := transaction.TrustSet{
			BaseTx:      transaction.BaseTx{Account: holder.GetAddress()},
			LimitAmount: usd,
		}
		flat = trustSet.Flatten()
		_, err = runner.TestSuccessfulTransactionAndWait(&flat, holder, nil)
		require.NoError(t, err)
	}

	payment := transaction.Payment{
		BaseTx:      transaction.BaseTx{Account: issuer.GetAddress()},
		Amount:      usd,
		Destination: sender.GetAddress(),
	}
	flat = payment.Flatten()
	_, err = runner.TestSuccessfulTransactionAndWait(&flat, issuer, nil)
	require.NoError(t, err)

	payment = transaction.Payment{
		BaseTx:      transaction.BaseTx{Account: sender.GetAddress(), Flags: transaction.TfRippleNotDirect},
		Amount:      usd,
		Destination: receiver.GetAddress(),
		Paths:       [][]transaction.PathStep{{{Account: issuer.GetAddress()}}},
	}
	flat = payment.Flatten()
	_, err = runner.TestSuccessfulTransactionAndWait(&flat, sender, nil)
	require.NoError(t, err)
}

func TestIntegrationPaymentPaths_Websocket(t *testing.T) {
	env := integration.GetWebsocketEnv(t)
	client := websocket.NewClient(websocket.NewClientConfig().WithHost(env.Host).WithFaucetProvider(env.FaucetProvider))
	testIntegrationPaymentPaths(t, client)
}

func TestIntegrationPaymentPaths_RPCClient(t *testing.T) {
	env := integration.GetRPCEnv(t)
	clientCfg, err := rpc.NewClientConfig(env.Host, rpc.WithFaucetProvider(env.FaucetProvider))
	require.NoError(t, err)
	client := rpc.NewClient(clientCfg)
	testIntegrationPaymentPaths(t, client)
}

func TestIntegrationPayment_Websocket(t *testing.T) {
	env := integration.GetWebsocketEnv(t)
	client := websocket.NewClient(websocket.NewClientConfig().WithHost(env.Host).WithFaucetProvider(env.FaucetProvider))
	testIntegrationPayment(t, client)
}

func TestIntegrationPayment_RPCClient(t *testing.T) {
	env := integration.GetRPCEnv(t)
	clientCfg, err := rpc.NewClientConfig(env.Host, rpc.WithFaucetProvider(env.FaucetProvider))
	require.NoError(t, err)
	client := rpc.NewClient(clientCfg)
	testIntegrationPayment(t, client)
}
