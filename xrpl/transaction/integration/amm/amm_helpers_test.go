package amm

import (
	"testing"

	ledger "github.com/Patel-Raj11/xrpl-go/xrpl/ledger-entry-types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/account"
	accounttypes "github.com/Patel-Raj11/xrpl-go/xrpl/queries/account/types"
	ammqueries "github.com/Patel-Raj11/xrpl-go/xrpl/queries/amm"
	querycommon "github.com/Patel-Raj11/xrpl-go/xrpl/queries/common"
	"github.com/Patel-Raj11/xrpl-go/xrpl/testutil/integration"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/wallet"
	"github.com/stretchr/testify/require"
)

// ammPool holds the state for an AMM pool created during integration tests.
type ammPool struct {
	issuerWallet *wallet.Wallet
	lpWallet     *wallet.Wallet
	testWallet   *wallet.Wallet
	asset        ledger.Asset
	asset2       ledger.Asset
}

// createAMMPool creates the base AMM pool (issuer + lp wallets, trust line, payment, AMMCreate).
func createAMMPool(t *testing.T, runner *integration.Runner, client integration.Client, enableClawback bool) *ammPool {
	t.Helper()

	issuerWallet := runner.GetWallet(0)
	lpWallet := runner.GetWallet(1)

	accountSetTx := &transaction.AccountSet{
		BaseTx: transaction.BaseTx{
			Account: issuerWallet.GetAddress(),
		},
		SetFlag: transaction.AsfDefaultRipple,
	}
	flatAccountSetTx := accountSetTx.Flatten()
	_, err := runner.TestSuccessfulTransactionAndWait(&flatAccountSetTx, issuerWallet, nil)
	require.NoError(t, err)

	if enableClawback {
		clawbackTx := &transaction.AccountSet{
			BaseTx: transaction.BaseTx{
				Account: issuerWallet.GetAddress(),
			},
			SetFlag: transaction.AsfAllowTrustLineClawback,
		}
		flatClawbackTx := clawbackTx.Flatten()
		_, err = runner.TestSuccessfulTransactionAndWait(&flatClawbackTx, issuerWallet, nil)
		require.NoError(t, err)
	}

	trustSetTx := &transaction.TrustSet{
		BaseTx: transaction.BaseTx{
			Account: lpWallet.GetAddress(),
		},
		LimitAmount: types.IssuedCurrencyAmount{
			Currency: "USD",
			Issuer:   issuerWallet.GetAddress(),
			Value:    "1000",
		},
	}
	trustSetTx.SetClearNoRippleFlag()
	flatTrustSetTx := trustSetTx.Flatten()
	_, err = runner.TestSuccessfulTransactionAndWait(&flatTrustSetTx, lpWallet, nil)
	require.NoError(t, err)

	paymentTx := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account: issuerWallet.GetAddress(),
		},
		Destination: lpWallet.GetAddress(),
		Amount: types.IssuedCurrencyAmount{
			Currency: "USD",
			Issuer:   issuerWallet.GetAddress(),
			Value:    "500",
		},
	}
	flatPaymentTx := paymentTx.Flatten()
	_, err = runner.TestSuccessfulTransactionAndWait(&flatPaymentTx, issuerWallet, nil)
	require.NoError(t, err)

	ammCreateTx := &transaction.AMMCreate{
		BaseTx: transaction.BaseTx{
			Account: lpWallet.GetAddress(),
		},
		Amount:     types.XRPCurrencyAmount(250),
		Amount2:    types.IssuedCurrencyAmount{Currency: "USD", Issuer: issuerWallet.GetAddress(), Value: "250"},
		TradingFee: 12,
	}
	flatAMMCreateTx := ammCreateTx.Flatten()
	_, err = runner.TestSuccessfulTransactionAndWait(&flatAMMCreateTx, lpWallet, nil)
	require.NoError(t, err)

	return &ammPool{
		issuerWallet: issuerWallet,
		lpWallet:     lpWallet,
		asset:        ledger.Asset{Currency: "XRP"},
		asset2:       ledger.Asset{Currency: "USD", Issuer: issuerWallet.GetAddress()},
	}
}

// setupAMMPool creates the AMM pool and deposits from a testWallet so it becomes an LP.
// Equivalent to the JS setupAMMPool utility.
func setupAMMPool(t *testing.T, runner *integration.Runner, client integration.Client) *ammPool {
	t.Helper()
	return setupAMMPoolWithValidation(t, runner, client, false)
}

// setupValidatedAMMPool creates an AMM pool and waits for its setup deposit to be validated.
func setupValidatedAMMPool(t *testing.T, runner *integration.Runner, client integration.Client) *ammPool {
	t.Helper()
	return setupAMMPoolWithValidation(t, runner, client, true)
}

func setupAMMPoolWithValidation(t *testing.T, runner *integration.Runner, client integration.Client, waitForValidation bool) *ammPool {
	t.Helper()

	pool := createAMMPool(t, runner, client, false)

	testWallet := runner.GetWallet(2)
	pool.testWallet = testWallet

	// testWallet deposits 1000 XRP drops (single asset) to become an LP
	depositTx := &transaction.AMMDeposit{
		BaseTx: transaction.BaseTx{
			Account: testWallet.GetAddress(),
		},
		Asset:  pool.asset,
		Asset2: pool.asset2,
		Amount: types.XRPCurrencyAmount(1000),
	}
	depositTx.SetSingleAssetFlag()
	flatDepositTx := depositTx.Flatten()

	var err error
	if waitForValidation {
		_, err = runner.TestSuccessfulTransactionAndWait(&flatDepositTx, testWallet, nil)
	} else {
		_, err = runner.TestTransaction(&flatDepositTx, testWallet, "tesSUCCESS", nil)
	}

	require.NoError(t, err)

	return pool
}

// getAMMInfo fetches AMM pool info and returns the AMM object.
func getAMMInfo(t *testing.T, client integration.Client, pool *ammPool) ammqueries.Info {
	t.Helper()
	res, err := client.GetAMMInfo(&ammqueries.InfoRequest{
		Asset:  pool.asset,
		Asset2: pool.asset2,
	})
	require.NoError(t, err)
	return res.AMM
}

// getValidatedAMMInfo fetches AMM pool info from the most recently validated ledger.
func getValidatedAMMInfo(t *testing.T, client integration.Client, pool *ammPool) ammqueries.Info {
	t.Helper()
	res, err := client.GetAMMInfo(&ammqueries.InfoRequest{
		Asset:       pool.asset,
		Asset2:      pool.asset2,
		LedgerIndex: querycommon.Validated,
	})
	require.NoError(t, err)
	require.True(t, res.Validated)
	return res.AMM
}

// getLPToken returns the LP token currency code and issuer from the wallet's account lines.
// LP tokens have a 40-character hex currency code.
func getLPToken(t *testing.T, client integration.Client, walletAddr types.Address) accounttypes.TrustLine {
	t.Helper()

	lines, err := client.GetAccountLines(&account.LinesRequest{
		Account: walletAddr,
	})
	require.NoError(t, err)

	for _, line := range lines.Lines {
		if len(line.Currency) == 40 {
			return line
		}
	}
	require.FailNow(t, "LP token trust line not found", "wallet: %s", walletAddr)
	return accounttypes.TrustLine{}
}
