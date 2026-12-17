package rpc

import (
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	account "github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/amm"
	channel "github.com/XRPLF/xrpl-go/xrpl/queries/channel"
	"github.com/XRPLF/xrpl-go/xrpl/queries/clio"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	ledger "github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	nft "github.com/XRPLF/xrpl-go/xrpl/queries/nft"
	"github.com/XRPLF/xrpl-go/xrpl/queries/oracle"
	path "github.com/XRPLF/xrpl-go/xrpl/queries/path"
	server "github.com/XRPLF/xrpl-go/xrpl/queries/server"
	"github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	utility "github.com/XRPLF/xrpl-go/xrpl/queries/utility"
	"github.com/XRPLF/xrpl-go/xrpl/queries/vault"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// GetAccountInfo retrieves information about an account on the XRP Ledger.
func (c *Client) GetAccountInfo(req *account.InfoRequest) (*account.InfoResponse, error) {
	return clientinternal.DecodeResult[account.InfoResponse](c.Request(req))
}

// GetAccountChannels retrieves a list of payment channels associated with an account.
func (c *Client) GetAccountChannels(req *account.ChannelsRequest) (*account.ChannelsResponse, error) {
	return clientinternal.DecodeResult[account.ChannelsResponse](c.Request(req))
}

// GetAccountObjects retrieves a list of objects owned by an account on the XRP Ledger.
func (c *Client) GetAccountObjects(req *account.ObjectsRequest) (*account.ObjectsResponse, error) {
	return clientinternal.DecodeResult[account.ObjectsResponse](c.Request(req))
}

// GetAccountSponsoring retrieves raw sponsored objects. The server must support
// account_sponsoring, identified as Clio-only by XRPL.js.
func (c *Client) GetAccountSponsoring(req *clio.AccountSponsoringRequest) (*clio.AccountSponsoringResponse, error) {
	return clientinternal.DecodeResult[clio.AccountSponsoringResponse](c.Request(req))
}

// GetAccountLines retrieves one page of trust lines for an account.
func (c *Client) GetAccountLines(req *account.LinesRequest) (*account.LinesResponse, error) {
	return clientinternal.DecodeResult[account.LinesResponse](c.Request(req))
}

// GetXrpBalance retrieves the XRP balance of a given account address.
// It returns the balance as a string in XRP (not drops) and any error encountered.
func (c *Client) GetXrpBalance(address types.Address) (string, error) {
	return clientinternal.GetXRPBalance(c.GetAccountInfo, address, nil)
}

// GetXrpBalanceValidated retrieves the XRP balance of a given account address
// from the most recently validated ledger. It returns the balance as a string
// in XRP (not drops) and any error encountered.
func (c *Client) GetXrpBalanceValidated(address types.Address) (string, error) {
	return clientinternal.GetXRPBalance(c.GetAccountInfo, address, common.Validated)
}

// GetXrpDropsBalanceValidated retrieves the XRP balance of a given account
// address from the most recently validated ledger in drops. Prefer this over
// GetXrpBalanceValidated when callers need integer drops (avoids a round-trip
// through a decimal XRP string).
func (c *Client) GetXrpDropsBalanceValidated(address types.Address) (types.XRPCurrencyAmount, error) {
	return clientinternal.GetXRPDropsBalance(c.GetAccountInfo, address, common.Validated)
}

// GetAccountNFTs retrieves a list of NFTs owned by an account on the XRP Ledger.
func (c *Client) GetAccountNFTs(req *account.NFTsRequest) (*account.NFTsResponse, error) {
	return clientinternal.DecodeResult[account.NFTsResponse](c.Request(req))
}

// GetAccountCurrencies retrieves a list of currencies that an account can send or receive.
func (c *Client) GetAccountCurrencies(req *account.CurrenciesRequest) (*account.CurrenciesResponse, error) {
	return clientinternal.DecodeResult[account.CurrenciesResponse](c.Request(req))
}

// GetAccountOffers retrieves a list of offers made by an account that are currently active
// in the XRP Ledger's decentralized exchange.
func (c *Client) GetAccountOffers(req *account.OffersRequest) (*account.OffersResponse, error) {
	return clientinternal.DecodeResult[account.OffersResponse](c.Request(req))
}

// GetAccountTransactions retrieves one page of account history.
// Use [Client.RequestAll] to follow pagination markers.
func (c *Client) GetAccountTransactions(req *account.TransactionsRequest) (*account.TransactionsResponse, error) {
	return clientinternal.DecodeResult[account.TransactionsResponse](c.Request(req))
}

// GetGatewayBalances retrieves the gateway balances for an account.
func (c *Client) GetGatewayBalances(req *account.GatewayBalancesRequest) (*account.GatewayBalancesResponse, error) {
	return clientinternal.DecodeResult[account.GatewayBalancesResponse](c.Request(req))
}

// GetNoRippleCheck checks the DefaultRipple setting and NoRipple trust line flags
// for an account against recommended settings.
func (c *Client) GetNoRippleCheck(req *account.NoRippleCheckRequest) (*account.NoRippleCheckResponse, error) {
	return clientinternal.DecodeResult[account.NoRippleCheckResponse](c.Request(req))
}

// Channel queries

// GetChannelVerify verifies the signature of a payment channel claim.
func (c *Client) GetChannelVerify(req *channel.VerifyRequest) (*channel.VerifyResponse, error) {
	return clientinternal.DecodeResult[channel.VerifyResponse](c.Request(req))
}

// Transaction queries

// GetTransaction looks up a transaction by hash or CTID. Check Validated
// before interpreting Meta.TransactionResult. For JSON Payments, use
// [HasPartialPayment] with TxJSON and Meta to check for partial delivery.
func (c *Client) GetTransaction(req *transactions.TxRequest) (*transactions.TxResponse, error) {
	return clientinternal.DecodeResult[transactions.TxResponse](c.Request(req))
}

// GetTransactionEntry retrieves a single transaction from a specific ledger version.
func (c *Client) GetTransactionEntry(req *transactions.EntryRequest) (*transactions.EntryResponse, error) {
	return clientinternal.DecodeResult[transactions.EntryResponse](c.Request(req))
}

// Simulate executes an unsigned transaction as a dry run without submitting it
// to the network. Results reflect current ledger state and do not guarantee the
// outcome of a later submission. Request fields are validated by the server.
func (c *Client) Simulate(req *transactions.SimulateRequest) (*transactions.SimulateResponse, error) {
	if req == nil {
		return nil, transactions.ErrInvalidSimulateRequest
	}
	response, err := c.Request(req)
	return clientinternal.DecodeSimulate(req, response, err)
}

// Ledger queries

// GetLedgerIndex returns the index of the most recently validated ledger.
func (c *Client) GetLedgerIndex() (common.LedgerIndex, error) {
	return clientinternal.GetLedgerIndex(c.GetLedger)
}

// GetClosedLedger retrieves information about the last closed ledger.
func (c *Client) GetClosedLedger() (*ledger.ClosedResponse, error) {
	return clientinternal.DecodeResult[ledger.ClosedResponse](c.Request(&ledger.ClosedRequest{}))
}

// GetCurrentLedger retrieves information about the current working ledger.
func (c *Client) GetCurrentLedger() (*ledger.CurrentResponse, error) {
	return clientinternal.DecodeResult[ledger.CurrentResponse](c.Request(&ledger.CurrentRequest{}))
}

// GetLedgerData retrieves contents of a ledger.
func (c *Client) GetLedgerData(req *ledger.DataRequest) (*ledger.DataResponse, error) {
	return clientinternal.DecodeResult[ledger.DataResponse](c.Request(req))
}

// GetLedger retrieves a selected ledger or the server's default snapshots.
// Check Ledger and Validated for nil before dereferencing them.
func (c *Client) GetLedger(req *ledger.Request) (*ledger.Response, error) {
	return clientinternal.DecodeResult[ledger.Response](c.Request(req))
}

// GetLedgerEntry retrieves an entry by index or by one typed selector.
func (c *Client) GetLedgerEntry(req *ledger.EntryRequest) (*ledger.EntryResponse, error) {
	return clientinternal.DecodeResult[ledger.EntryResponse](c.Request(req))
}

// NFT queries

// GetNFTBuyOffers retrieves one page of buy offers for a specific NFT.
func (c *Client) GetNFTBuyOffers(req *nft.NFTokenBuyOffersRequest) (*nft.NFTokenBuyOffersResponse, error) {
	return clientinternal.DecodeResult[nft.NFTokenBuyOffersResponse](c.Request(req))
}

// GetNFTSellOffers retrieves one page of sell offers for a specific NFT.
func (c *Client) GetNFTSellOffers(req *nft.NFTokenSellOffersRequest) (*nft.NFTokenSellOffersResponse, error) {
	return clientinternal.DecodeResult[nft.NFTokenSellOffersResponse](c.Request(req))
}

// GetNFTInfo retrieves information about a specific NFToken (Clio-only command).
func (c *Client) GetNFTInfo(req *clio.NFTInfoRequest) (*clio.NFTInfoResponse, error) {
	return clientinternal.DecodeResult[clio.NFTInfoResponse](c.Request(req))
}

// GetNFTHistory retrieves transactions that modified a specific NFToken (Clio-only command).
func (c *Client) GetNFTHistory(req *clio.NFTHistoryRequest) (*clio.NFTHistoryResponse, error) {
	return clientinternal.DecodeResult[clio.NFTHistoryResponse](c.Request(req))
}

// GetNFTsByIssuer retrieves NFToken objects issued by an account (Clio-only command).
func (c *Client) GetNFTsByIssuer(req *clio.NFTsByIssuerRequest) (*clio.NFTsByIssuerResponse, error) {
	return clientinternal.DecodeResult[clio.NFTsByIssuerResponse](c.Request(req))
}

// Path queries

// GetBookOffers retrieves a list of offers between two currencies.
func (c *Client) GetBookOffers(req *path.BookOffersRequest) (*path.BookOffersResponse, error) {
	return clientinternal.DecodeResult[path.BookOffersResponse](c.Request(req))
}

// GetDepositAuthorized checks whether one account is authorized to send payments directly to another.
func (c *Client) GetDepositAuthorized(req *path.DepositAuthorizedRequest) (*path.DepositAuthorizedResponse, error) {
	return clientinternal.DecodeResult[path.DepositAuthorizedResponse](c.Request(req))
}

// FindPathCreate creates a path finding request that will be monitored until it expires or is closed.
func (c *Client) FindPathCreate(req *path.FindCreateRequest) (*path.FindResponse, error) {
	return clientinternal.DecodeResult[path.FindResponse](c.Request(req))
}

// FindPathClose closes an existing path finding request.
func (c *Client) FindPathClose(req *path.FindCloseRequest) (*path.FindResponse, error) {
	return clientinternal.DecodeResult[path.FindResponse](c.Request(req))
}

// FindPathStatus checks the status of an existing path finding request.
func (c *Client) FindPathStatus(req *path.FindStatusRequest) (*path.FindResponse, error) {
	return clientinternal.DecodeResult[path.FindResponse](c.Request(req))
}

// GetRipplePathFind finds paths for a payment between two accounts.
func (c *Client) GetRipplePathFind(req *path.RipplePathFindRequest) (*path.RipplePathFindResponse, error) {
	return clientinternal.DecodeResult[path.RipplePathFindResponse](c.Request(req))
}

// Server queries

// GetServerInfo retrieves information about the server.
func (c *Client) GetServerInfo(req *server.InfoRequest) (*server.InfoResponse, error) {
	return clientinternal.DecodeResult[server.InfoResponse](c.Request(req))
}

// GetServerDefinitions retrieves the serialization definitions supported by the server.
// A request hash that matches the server's definitions produces a hash-only response.
func (c *Client) GetServerDefinitions(req *server.DefinitionsRequest) (*server.DefinitionsResponse, error) {
	response, err := c.Request(req)
	return clientinternal.DecodeServerDefinitions(req, response, err)
}

// GetAllFeatures retrieves information about all features supported by the server.
func (c *Client) GetAllFeatures(req *server.FeatureAllRequest) (*server.FeatureAllResponse, error) {
	return clientinternal.DecodeResult[server.FeatureAllResponse](c.Request(req))
}

// GetFeature retrieves information about a specific feature supported by the server.
func (c *Client) GetFeature(req *server.FeatureOneRequest) (*server.FeatureResponse, error) {
	return clientinternal.DecodeResult[server.FeatureResponse](c.Request(req))
}

// GetFee retrieves the current transaction fee settings from the server.
func (c *Client) GetFee(req *server.FeeRequest) (*server.FeeResponse, error) {
	return clientinternal.DecodeResult[server.FeeResponse](c.Request(req))
}

// GetManifest retrieves public information about a known validator.
func (c *Client) GetManifest(req *server.ManifestRequest) (*server.ManifestResponse, error) {
	return clientinternal.DecodeResult[server.ManifestResponse](c.Request(req))
}

// GetServerState retrieves information about the current state of the server.
func (c *Client) GetServerState(req *server.StateRequest) (*server.StateResponse, error) {
	return clientinternal.DecodeResult[server.StateResponse](c.Request(req))
}

// Oracle queries

// GetAggregatePrice retrieves the aggregate price of an asset.
func (c *Client) GetAggregatePrice(req *oracle.GetAggregatePriceRequest) (*oracle.GetAggregatePriceResponse, error) {
	return clientinternal.DecodeResult[oracle.GetAggregatePriceResponse](c.Request(req))
}

// AMM queries

// GetAMMInfo retrieves information about an AMM instance.
func (c *Client) GetAMMInfo(req *amm.InfoRequest) (*amm.InfoResponse, error) {
	return clientinternal.DecodeResult[amm.InfoResponse](c.Request(req))
}

// Vault queries

// GetVaultInfo retrieves information about a Vault instance.
func (c *Client) GetVaultInfo(req *vault.InfoRequest) (*vault.Response, error) {
	return clientinternal.DecodeResult[vault.Response](c.Request(req))
}

// Utility queries

// Ping tests the connection to the server.
func (c *Client) Ping(req *utility.PingRequest) (*utility.PingResponse, error) {
	return clientinternal.DecodeResult[utility.PingResponse](c.Request(req))
}

// GetRandom provides a random number from the server.
func (c *Client) GetRandom(req *utility.RandomRequest) (*utility.RandomResponse, error) {
	return clientinternal.DecodeResult[utility.RandomResponse](c.Request(req))
}
