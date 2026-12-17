# Request and response types

The packages under `xrpl/queries` define request and response types. Import the package for the method you need, such as `xrpl/queries/account`. Both clients accept the same request types for shared methods.

```text
request struct -> client method -> XRPL server -> response struct
```

Use [JSON-RPC](/docs/xrpl/rpc) or [WebSocket](/docs/xrpl/websocket) for the connection. The [XRPL API reference](https://xrpl.org/docs/references/http-websocket-apis/public-api-methods) defines server methods, fields, and errors. This guide explains their Go usage.

## Make a typed query

With a connected or configured `client`, in a function that returns an error:

```go
response, err := client.GetAccountInfo(&account.InfoRequest{
	Account:     address,
	LedgerIndex: common.Validated,
})
if err != nil {
	return err
}
fmt.Println(response.AccountData.Balance)
```

Import `account` from `xrpl/queries/account` and `common` from `xrpl/queries/common`. `AccountData` is already an `AccountRoot` from [`xrpl/ledger-entry-types`](/docs/xrpl/ledger-entry-types). For a complete program, see [Read an account](/docs/xrpl/rpc#read-an-account).

Use [Ledger data](/docs/xrpl/ledger-entry-types) when you need generic `GetLedgerEntry()` results or binary responses instead of a dedicated typed query.

## Choose a ledger

Use `common.Validated` for validated state. When several requests must describe the same snapshot, take the ledger hash or index from the first response, where the response includes it, and pass it on subsequent requests. Do not keep asking for the latest validated ledger if the results must agree on one snapshot.

Ledger selectors vary by request type. See [ledger index](https://xrpl.org/docs/references/protocol/data-types/basic-data-types#ledger-index) and the relevant method's XRPL reference for server behavior.

## Read multiple pages

Use `RequestAll` to collect pages without changing the request. This fragment prints trust lines. It assumes a `context.Context` named `ctx`, a `types.Address` named `address` and a function that returns an error. For WebSocket, use `websocket.RequestAllOptions` in place of `rpc.RequestAllOptions`.

```go
request := &account.LinesRequest{
	Account:     address,
	LedgerIndex: common.Validated,
	Limit:       100,
}
pages, err := client.RequestAll(ctx, request, &rpc.RequestAllOptions{MaxPages: 10})
if err != nil {
	return fmt.Errorf("read %d pages of trust lines: %w", len(pages), err)
}
for _, page := range pages {
	var response account.LinesResponse
	if err := page.GetResult(&response); err != nil {
		return err
	}
	for _, line := range response.Lines {
		fmt.Println(line.Currency, line.Balance)
	}
}
```

`Limit` applies to each request. `MaxPages` caps the number of pages. A nil options pointer or zero `MaxPages` leaves that count unlimited. If the server still returns a marker at the cap, `RequestAll` returns the pages already collected and `ErrMaxPagesExceeded`. A repeated marker returns `ErrPaginationLoop`. Check the error before treating any result as complete.

When the first page includes a numeric `ledger_index`, `RequestAll` reuses it on later pages unless the request already specifies a ledger hash or numeric index. For large results, read one page with `RequestContext`, check `rpc.HasNextPage(page)` or `websocket.HasNextPage(page)` and call `client.RequestNextPage(ctx, request, page)`. This method copies the opaque marker only. Supply a fixed ledger yourself if you need a single snapshot. A missing marker returns `ErrNoNextPage`.

In a v2 `account.TransactionsRequest`, use either a single ledger or a range. Even a bound of `-1` conflicts with a single ledger selector. To filter delegated transactions, set `Delegate` to a `*DelegateFilter` from `xrpl/queries/account/types`. Select `DelegateFilterActor` or `DelegateFilterAuthorizer` and optionally specify the other account in `CounterParty`.

For account history, see the [RPC](https://github.com/XRPLF/xrpl-go/tree/main/examples/queries/account-tx/rpc) and [WebSocket](https://github.com/XRPLF/xrpl-go/tree/main/examples/queries/account-tx/ws) examples. They decode each page and read the [balance changes](/docs/xrpl/transaction#read-transaction-metadata) from each transaction's metadata.

## Read balances and order books

Use `GetBalances` when you need amounts without the full trust line records. It defaults to the validated ledger, includes a positive XRP balance in **XRP**, and follows `account_lines` markers. A `Peer` filter skips XRP. `Limit` caps the total number of balances. This helper does not query MPT holdings.

```go
balances, err := client.GetBalances(ctx, address, nil)
if err != nil {
	return err
}
for _, balance := range balances {
	fmt.Println(balance.Currency, balance.Issuer, balance.Value)
}
```

Use `GetOrderbook` for both sides of a market. Import `ledger` from `xrpl/ledger-entry-types` and supply the USD issuer as a `types.Address`. The following example requests up to 20 offers per side from the validated ledger by default.

```go
base := ledger.Asset{Currency: "XRP"}
counter := ledger.Asset{Currency: "USD", Issuer: issuer}
book, err := client.GetOrderbook(ctx, base, counter, nil)
if err != nil {
	return err
}
fmt.Println("Buying XRP:", len(book.Buy), "Selling XRP:", len(book.Sell))
```

`Buy` contains offers to buy the base asset. `Sell` contains offers to sell it. Both slices preserve the server's order. Use `GetBookOffers` for one side. For an MPT, set only `ledger.Asset.MPTIssuanceID`. The two assets must differ.

## Find request types

The links below lead to the Go API, not a second copy of the server method catalogue.

| Package | Use it for |
| --- | --- |
| [account](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/account) | Account data, trust lines, objects, offers, and transaction history |
| [ledger](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/ledger) | Ledgers and individual ledger entries |
| [transactions](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/transactions) | Submission, transaction lookup, and simulation |
| [subscription](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/subscription) | WebSocket subscriptions |
| [path](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/path) | Paths, order books, and deposit authorization |
| [channel](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/channel) | Payment-channel signature verification |
| [nft](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/nft) | NFT offers |
| [amm](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/amm) | AMM information |
| [oracle](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/oracle) | Aggregated prices |
| [vault](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/vault) | Vault information |
| [clio](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/clio) | Clio-specific queries |
| [server](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/server) | Server state, fees, features, and definitions |
| [utility](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/utility) | Ping and random values |

## API versions and generic requests

The main request packages use API v2. Some packages also provide explicit v1 types, such as `xrpl/queries/account/v1`. The `amm`, `oracle`, `server`, and `vault` packages have no v1 types. Some requests have no v1 type even in packages with a `v1` directory, such as `account.GatewayBalancesRequest`, `ledger.EntryRequest`, and `transactions.SimulateRequest`. A v1 Go type is not interchangeable with the v2 type accepted by `GetAccountInfo`.

Use `GetTransaction` for a `transactions.TxRequest` and `GetTransactionEntry` for a transaction in a specific ledger. Both clients also expose `GetNoRippleCheck`, `GetNFTInfo`, `GetNFTHistory` and `GetNFTsByIssuer`. The last three require Clio. For sponsored ledger objects, use `GetAccountSponsoring` with a `clio.AccountSponsoringRequest` on a server that supports `account_sponsoring`. See [transaction lookup and partial payments](/docs/xrpl/submission#look-up-a-transaction).

Use `Request` or `RequestContext` for a different API version or to read the response envelope. Both [RPC](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/rpc#Client.Request) and [WebSocket](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/websocket#Client.Request) set `api_version` from the request type. Call `response.GetResult(&result)` with the matching response type. Each request's `Validate` method determines which checks run locally. Some methods leave all field checks to the server.

In expanded v2 results, read the transaction from `account.Transaction.Tx` for `account_tx` or `TxJSON` for `tx` and `nft_history`. Dynamic maps can contain `json.Number`. Use `seq, ok := typecheck.ToUint32(tx["Sequence"])` from `pkg/typecheck` and check `ok`. The `Meta` field preserves synthetic IDs such as `NFTokenID`. Call `Meta.AsTxObjMeta()` to pass the common fields to a function that expects `transaction.TxObjMeta`.

SDK type availability, server API version support, and amendment activation are separate questions. A Go struct does not establish that a target network supports the operation.

For `GetAccountInfo`, check optional pointers before reading `AccountFlags`, `PseudoAccount` or `QueueData`. In a queue, `SequenceCount` and `TicketCount` count the two kinds of transaction separately. A nil `MaxSpendDropsTotal` means the server omitted the total.

## Simulate before submitting

Use `transactions.SimulateRequest` with exactly one of `TxJSON` or `TxBlob`. `Binary` requests hex transaction and metadata output. Supply an unsigned transaction. See [simulation](/docs/xrpl/submission#simulate) for the SDK's validation boundary and the server reference.

In a function returning an error, with `transactions` imported from `xrpl/queries/transactions` and `transaction` from `xrpl/transaction`:

```go
request := transactions.SimulateRequest{
	TxJSON: transaction.FlatTransaction{
		"TransactionType": "Payment",
		"Account":         sender,
		"Destination":     destination,
		"Amount":          "1000000",
	},
}

response, err := client.Simulate(&request)
if err != nil {
	return err
}
fmt.Println(response.EngineResult, response.EngineResultMessage)
```

`SimulateRequest.ValidateNetworkID` is deprecated and only performs the same nil-request check as `Validate`. Clients do not strip signatures, so never send signed input to an untrusted simulation endpoint.

## Check an amendment

Use `client.GetAllFeatures(&server.FeatureAllRequest{})` to list the amendments the server knows. Select an amendment ID from the `Features` map and pass it to `client.GetFeature(&server.FeatureOneRequest{Feature: id})`. Look up the result by ID, even when querying by name. A transaction type name can differ from its amendment name. `Enabled` and `Supported` report activation and server support separately. For voting details, `Vetoed.Bool` holds a boolean when present and `Vetoed.Text` can hold a status such as `"Obsolete"`. A missing vote count differs from a count of zero.

## Cache server definitions

`GetServerDefinitions` accepts `&server.DefinitionsRequest{Hash: cachedHash}`. A matching hash allows a hash-only response. Retain the cached definitions when the response has no `Fields`.

A full response contains the five core sections. Servers implementing XLS-97 can also return transaction formats, ledger formats, and flag maps. The SDK rejects incomplete section groups and mismatched hash-only responses. See [server_definitions](https://xrpl.org/docs/references/http-websocket-apis/public-api-methods/server-info-methods/server_definitions) for the protocol response.

Fetching definitions does not replace the binary codec's embedded definitions automatically. See [Binary codec](/docs/binary-codec#protocol-definitions).
