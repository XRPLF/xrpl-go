package integration

import (
	"github.com/Patel-Raj11/xrpl-go/xrpl/common"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/account"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/amm"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/ledger"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/server"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/transactions"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
	"github.com/Patel-Raj11/xrpl-go/xrpl/wallet"
)

// FaucetProvider provides faucet funding for wallets in integration tests.
type FaucetProvider interface {
	common.FaucetProvider
}

// Client defines the interface for submitting transactions and funding wallets in integration tests.
type Client interface {
	FaucetProvider() common.FaucetProvider
	NetworkIdentity() (*uint32, string)

	FundWallet(wallet *wallet.Wallet) error
	Autofill(tx *transaction.FlatTransaction) error
	AutofillMultisigned(tx *transaction.FlatTransaction, nSigners uint64) error
	GetXrpBalanceValidated(address types.Address) (string, error)
	GetXrpDropsBalanceValidated(address types.Address) (types.XRPCurrencyAmount, error)
	SubmitTxBlob(txBlob string, failHard bool) (*transactions.SubmitResponse, error)
	SubmitTxBlobAndWait(txBlob string, failHard bool) (*transactions.TxResponse, error)
	SubmitMultisigned(blob string, validate bool) (*transactions.SubmitMultisignedResponse, error)
	GetAccountObjects(req *account.ObjectsRequest) (*account.ObjectsResponse, error)
	GetAccountLines(req *account.LinesRequest) (*account.LinesResponse, error)
	GetAccountOffers(req *account.OffersRequest) (*account.OffersResponse, error)
	GetAccountNFTs(req *account.NFTsRequest) (*account.NFTsResponse, error)
	GetAMMInfo(req *amm.InfoRequest) (*amm.InfoResponse, error)
	GetLedger(req *ledger.Request) (*ledger.Response, error)
	GetLedgerEntry(req *ledger.EntryRequest) (*ledger.EntryResponse, error)
	GetServerDefinitions(req *server.DefinitionsRequest) (*server.DefinitionsResponse, error)
	Simulate(req *transactions.SimulateRequest) (*transactions.SimulateResponse, error)
}

// Connectable defines methods to connect and disconnect the integration client.
type Connectable interface {
	Connect() error
	Disconnect() error
}
