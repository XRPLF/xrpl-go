# Upgrade from v0.3.x to v0.4.0

This guide compares **v0.3.1** with **v0.4.0** of the core Go module. If you use v0.3.0, also review the [v0.3.1 changes](/changelog/v0.3.x/v0_3_1). The [core v0.4.0 changelog](/changelog/v0.4.x/v0_4_0) lists the API changes by package. The [confidential module](/changelog/confidential/v0.2.x/v0_2_0) has a separate version.

**Check the derived wallet address before signing.** The same mnemonic can now select a different account. Keep the original bytes and a trusted record of the expected address. Follow [Wallet mnemonics](#wallet-mnemonics) if they differ.

## Migration checklist

1. Upgrade to Go 1.26.12 or later.
2. [Update module paths and dependencies](#update-the-module-path).
3. [Replace removed APIs and update affected types](#update-source-code).
4. Review changes to [JSON serialization](#json-responses-and-type-switches) and [transaction validation](#transaction-validation-errors).
5. [Verify wallet addresses and signing behavior](#wallet-constructors-and-signing-signatures).
6. [Run the offline migration checks](#verify-the-migration).

| Search the application for | Start here |
| --- | --- |
| `Peersyst`, `examples/clients`, `go.mod` | [Module and client setup](#update-the-module-path) |
| `IsZero`, `QualityIn`, `Asset2`, [positional literals](#positional-literals) | [Transaction fields](#amounts-and-transaction-fields) |
| `NFToken`, `FeeSettings`, `OverpaymentFee`, `DepositPreauthObj` | [Ledger entries](#ledger-entry-types) |
| `SetAPIVersion`, `QueueData`, `Validated`, `AccountState` | [Requests and ledgers](#rpc-queries) |
| `BookOfferCurrency`, `LedgerIndex`, `Paths`, `Credentials` | [Books and paths](#book-offers-and-ledger-selectors) |
| `TxJSON`, `Metadata`, `ValidatorListExpires`, `TrimThreshold` | [History and server responses](#history-and-metadata) |
| `json.Unmarshal` in loops, `amm.Info`, `EscrowCreate`, `Clawback` | [Reused JSON targets](#reused-json-targets) |
| `MarshalJSON`, `UnmarshalJSON`, `float64`, type switches | [JSON and wrappers](#json-responses-and-type-switches) |
| `Definitions`, `ToJSON`, `FromJSON`, `Encode`, `Decode` | [Binary codec](#binary-codec-definitions) |
| `FromMnemonic`, `Sign`, `Multisign`, `AuthorizeChannel` | [Wallets and signing](#wallet-constructors-and-signing-signatures) |
| `RawTransaction`, `LastLedgerSequence`, `SignMultiBatch` | [Batch](#batch-rawtransactions) |
| `Validate`, `errors.Is`, `errors.As`, `CounterpartySignature` | [Validation](#transaction-validation-errors) |
| `XChain`, `Bridge`, archived blobs | [Removed features](#xchainbridge-removal) |
| `go build`, `go vet`, `go test` and fixture checks | [Verify the migration](#verify-the-migration) |

<details>
<summary>Quick prompt for a coding assistant</summary>

Open the Go module you want to update in your coding assistant and paste the prompt below. Keep real keys, seeds, mnemonics and production payloads out of the conversation.

```text
Migrate this Go module from xrpl-go v0.3.1 to v0.4.0.
Follow the official migration guide:
https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0

First run the offline tests and inventory affected imports, symbols, wrappers,
mocks and saved JSON. Apply the Before/After pairs only at matching call sites.
Keep unrelated changes and nested modules intact. Preserve absent vs zero,
numeric precision, account identity and the meaning of signed fields.
Check reused JSON targets with a full object, a partial object, {} and null.
Distinguish snapshots from patches. Test two save/read cycles and keep
application fields out of transaction maps.
Stop and ask on ambiguous conversions, unsupported features or address
mismatches. Never read credentials, sign with real keys or send transactions.
Build, run the offline tests again and compare old and new fixtures.
Report the changed files, behavior differences, checks and unresolved cases.
```

</details>

**Decisions to leave to the application owner.** Does zero clear a field or leave it unchanged? Does a group of hops represent one route or several? Does a stored response need a compatibility reader? Is a time filter intended? Which funded address and signer roles must stay the same? Stop if code and fixtures do not answer these questions.

## Update the module path

If you already use core `v0.4.x`, skip the core migration steps. To [add confidential helpers](/docs/confidential/installation), keep your core imports and update any confidential imports that still use the Peersyst path.

1. Record a clean baseline for your offline tests and representative JSON fixtures. Work on one `go.mod` at a time. Check local `replace` directives, `go.work`, build tags, test files, generators, mocks and CI.
2. Upgrade Go from **1.25.13** to **1.26.12 or later**. Update the application's `go` directive and any older toolchain pins. The new examples use Go 1.26's `new(expression)` syntax.
3. Change the exact prefix in Go **import declarations** in this module. Keep subpackage paths and local aliases. Skip vendor, nested modules, backups and strings used as data. Regenerate generated files from their sources. Replace [removed client helpers](#replace-examplesclients) before running `go mod tidy`.
4. Fetch the modules your application uses.

```diff
-go 1.25.13
+go 1.26.12
```

```diff
-import "github.com/Peersyst/xrpl-go/xrpl/wallet"
+import "github.com/XRPLF/xrpl-go/xrpl/wallet"
```

```bash
go version
go get github.com/XRPLF/xrpl-go@v0.4.0 &&
  go mod tidy &&
  go list -m github.com/XRPLF/xrpl-go github.com/bsv-blockchain/go-sdk
```

For optional confidential helpers, change `github.com/Peersyst/xrpl-go/confidential` to `github.com/XRPLF/xrpl-go/confidential`. Include `github.com/XRPLF/xrpl-go/confidential@v0.2.0` as a second argument to the same `go get`. Follow the [native build instructions](/docs/confidential/installation).

Go treats the paths as separate modules. `go get -u` cannot move you between them. Check `go mod why -m github.com/Peersyst/xrpl-go` if both remain.

Go treats named SDK types from the two module paths as distinct, even when their definitions are identical. If a dependency exposes those types in its public API, upgrade it alongside your application or defer the migration at that boundary.

Go selects a single version of `github.com/bsv-blockchain/go-sdk` for the build. Core requires at least v1.7.12. **An old import in the same binary is not an independent check of legacy mnemonic derivation.**

### Migration from the combined module

Starting with core `v0.3.1`, the helpers are a separate module, initially versioned `v0.1.0`. Their versions and releases are independent. Core's Go module archive no longer includes native headers and libraries. A repository clone or GitHub source archive still contains both modules.

If you use `v0.3.1-mpt.0`, follow the [module path instructions](#update-the-module-path) for both modules to switch to XRPLF.

Do not use a local `replace` directive to force an older combined core release. Both modules would then contain the same helper package paths, which can cause ambiguous-import errors.

### Reading the examples

Compare the **Before** examples with your existing code. Copy the relevant function or expression from the **After** examples and only the imports it needs. A `v1` path denotes the server API version, independent of the Go release.

<details>
<summary>Imports for the v0.4.0 examples</summary>

```go title="v0.4.0"
import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strconv"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	codec "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	ledgerentry "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/amm"
	"github.com/XRPLF/xrpl-go/xrpl/queries/clio"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	ledgertypes "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/types"
	ledgerv1types "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/v1/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/oracle"
	oracletypes "github.com/XRPLF/xrpl-go/xrpl/queries/oracle/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/path"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server"
	servertypes "github.com/XRPLF/xrpl-go/xrpl/queries/server/types"
	subscription "github.com/XRPLF/xrpl-go/xrpl/queries/subscription"
	streams "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	txv1 "github.com/XRPLF/xrpl-go/xrpl/queries/transactions/v1"
	"github.com/XRPLF/xrpl-go/xrpl/rpc"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
)
```

</details>

### Replace examples/clients

Replace `GetTestnetRPCClient`, `GetDevnetRPCClient`, `GetTestnetWebsocketClient` and `GetDevnetWebsocketClient` with explicit configuration for the same network. Preserve the original faucet provider if needed. These examples only construct clients.

```go title="Before (v0.3.1)"
func testClients() (*rpc.Client, *websocket.Client) {
	return clients.GetTestnetRPCClient(), clients.GetTestnetWebsocketClient()
}
```

```go title="After (v0.4.0)"
func testClients() (*rpc.Client, *websocket.Client, error) {
	provider := faucet.NewTestnetFaucetProvider()
	cfg, err := rpc.NewClientConfig("https://s.altnet.rippletest.net:51234",
		rpc.WithFaucetProvider(provider))
	if err != nil {
		return nil, nil, err
	}
	ws := websocket.NewClientConfig().WithHost("wss://s.altnet.rippletest.net:51233").
		WithFaucetProvider(provider)
	return rpc.NewClient(cfg), websocket.NewClient(ws), nil
}
```

The example interfaces `clients.TransactionClient` and `clients.SubmittableTransaction` also disappeared. Use the actual client or a local interface and `transaction.FlattenableTx`. The next pair illustrates the old submission helper and its replacement for a single-signed payment. **Calling either function submits a transaction.** Use a mock for migration tests. Check the validated result in the [submission guide](/docs/xrpl/submission).

```go title="Before (v0.3.1)"
func submitPayment(c *rpc.Client, p *transaction.Payment, w wallet.Wallet) *transactions.TxResponse {
	return clients.SubmitTxBlobAndWait(c, p, w)
}
```

```go title="After (v0.4.0)"
func submitPayment(c *rpc.Client, p *transaction.Payment, w wallet.Wallet) (*transactions.TxResponse, error) {
	tx := p.Flatten()
	if err := c.Autofill(&tx); err != nil {
		return nil, err
	}
	blob, _, err := w.Sign(tx)
	if err != nil {
		return nil, err
	}
	return c.SubmitTxBlobAndWait(blob, false)
}
```

## Update source code

### Amounts and transaction fields

Rename `IsZero` only on `types.CurrencyAmount`, its implementations and matching mocks. This covers `IssuedCurrencyAmount`, `XRPCurrencyAmount`, `MPTPlainAmount` and `MPTCurrencyAmount`. Go's `omitzero` uses `IsZero() bool` for structural omission. Keeping that method for an amount's numeric test can drop an explicit zero.

```go title="Before (v0.3.1)"
type appDrops uint64

func (d appDrops) IsZero() bool        { return d == 0 }
func zero(a types.CurrencyAmount) bool { return a.IsZero() }
```

```go title="After (v0.4.0)"
type appDrops uint64

func (d appDrops) IsZeroAmount() bool  { return d == 0 }
func zero(a types.CurrencyAmount) bool { return a.IsZeroAmount() }
```

Keep the other methods of a custom amount. Check both an unset `AMMWithdraw.LPTokenIn` and an issued amount with value `"0"`. Only the unset value should disappear from JSON.

`TrustSet.QualityIn` and `QualityOut` now take `*uint32`. A mechanical replacement of `q` with `&q` changes what zero does.

```go title="Before (v0.3.1)"
func quality(q uint32) transaction.TrustSet {
	return transaction.TrustSet{QualityIn: q, QualityOut: q}
}
```

```go title="After (v0.4.0)"
func quality(q uint32) transaction.TrustSet {
	if q == 0 {
		return transaction.TrustSet{}
	} // Preserve omission.
	return transaction.TrustSet{QualityIn: new(q), QualityOut: new(q)}
}

var clearIncoming = transaction.TrustSet{QualityIn: new(uint32(0))}
```

Use `clearIncoming` only for an intentional reset. Compare `Flatten()` with the old output for inputs zero and 10.

`AMMClawback.Asset2` now identifies the other asset in the pool. Drop the amount and keep its currency and issuer. `Asset` remains `types.IssuedCurrency`. For native XRP use only `Currency: "XRP"`.

```go title="Before (v0.3.1)"
func otherAsset(issuer types.Address) transaction.AMMClawback {
	return transaction.AMMClawback{
		Asset2: types.IssuedCurrencyAmount{Currency: "USD", Issuer: issuer, Value: "1"},
	}
}
```

```go title="After (v0.4.0)"
func otherAsset(issuer types.Address) transaction.AMMClawback {
	return transaction.AMMClawback{
		Asset2: ledgerentry.Asset{Currency: "USD", Issuer: issuer},
	}
}
```

### Positional literals

Use the old declaration to identify each field before adding names. Empty typed literals still work. In particular, `ClientResponse` now contains a private field. Leave it to the SDK.

```go title="Before (v0.3.1)"
var preauth = ledgerentry.DepositPreauthObj{"", 0, "", "rOwner", "rPeer", "", "", 0, ""}
var hop = transaction.PathStep{"", "USD", "rIssuer"}
var broker = transaction.LoanBrokerSet{transaction.BaseTx{}, "vaultID", nil, nil, nil, nil, nil, nil}
var entry = transactions.EntryRequest{"", common.Validated, "txHash"}
var frame = websocket.ClientResponse{1, "success", "response", "", nil, nil, "", nil, false}
var failure = websocket.ErrorWebsocketClientXrplResponse{"slowDown", nil}
```

```go title="After (v0.4.0)"
var preauth = ledgerentry.DepositPreauthObj{Account: "rOwner", Authorize: "rPeer"}
var hop = transaction.PathStep{Currency: "USD", Issuer: "rIssuer"}
var broker = transaction.LoanBrokerSet{VaultID: "vaultID"}
var entry = transactions.EntryRequest{LedgerIndex: common.Validated, TxHash: "txHash"}
var frame = websocket.ClientResponse{ID: 1, Status: "success", Type: "response"}
var failure = websocket.ErrorWebsocketClientXrplResponse{Type: "slowDown"}
```

These are layout examples. Replace the placeholder IDs and issuer with valid inputs before validation. `PathStep.MPTIssuanceID` is optional. `LoanBrokerSet.DomainID` is a `*string`. Setting it on creation requires a nonzero domain ID and `TfLoanBrokerPrivate`. Leave the private flag unset on updates. A 64-zero ID clears the domain of an existing private broker. Use `nil` to leave it alone.

Check positional literals throughout `xrpl/queries`, including `transactions.EntryRequest` in both API versions, and [Definitions](#binary-codec-definitions). Ledger types that gained fields include `AMM`, `Delegate`, `DepositPreauthObj`, `DirectoryNode`, `Escrow`, `FeeSettings`, `LoanBroker`, `MPToken`, `MPTokenIssuance`, `Oracle`, `PayChannel` and `SignerList`. Run `go vet ./...` in the consumer to find remaining positional literals of imported types.

<details>
<summary>Query types with a different field list</summary>

| Under `xrpl/queries/` | Check nonempty positional literals of |
| --- | --- |
| `account` | `ChannelsResponse`, `CurrenciesRequest`, `CurrenciesResponse`, `GatewayBalancesResponse`, `InfoResponse`, `LinesResponse`, `NoRippleCheckRequest`, `NoRippleCheckResponse`, `OffersResponse`, `Transaction`, `TransactionsRequest` |
| `account/types` | `QueueData`, `QueueTransaction`, `TrustLine` |
| `account/v1` | `ChannelsResponse`, `CurrenciesRequest`, `CurrenciesResponse`, `InfoResponse`, `LinesResponse`, `NoRippleCheckRequest`, `NoRippleCheckResponse`, `ObjectsRequest`, `OffersResponse`, `Transaction`, `TransactionsRequest` |
| `clio` | `NFTHistoryRequest`, `NFTHistoryTransactions`, `NFTInfoResponse`, `NFTsByIssuerRequest`, `NFTsByIssuerResponse` |
| `clio/v1` | `NFTHistoryRequest`, `NFTHistoryTransactions`, `NFTInfoResponse` |
| `ledger` | `DataResponse`, `EntryRequest`, `Response` |
| `ledger/types` | `BaseLedger`, `QueueData` |
| `ledger/v1` | `DataResponse`, `Response` |
| `ledger/v1/types` | `BaseLedger`, `QueueData` |
| `nft` | `NFTokenBuyOffersResponse`, `NFTokenSellOffersResponse` |
| `nft/v1` | `NFTokenBuyOffersResponse`, `NFTokenSellOffersResponse` |
| `oracle` | `GetAggregatePriceRequest`, `GetAggregatePriceResponse` |
| `path` | `DepositAuthorizedRequest`, `DepositAuthorizedResponse`, `FindResponse`, `RipplePathFindResponse` |
| `path/types` | `BookOffer`, `RippleAlternative` |
| `path/v1` | `BookOffersRequest`, `DepositAuthorizedRequest`, `DepositAuthorizedResponse`, `FindCreateRequest`, `FindResponse`, `RipplePathFindRequest`, `RipplePathFindResponse` |
| `server` | `FeatureAllResponse` |
| `server/types` | `ClosedLedgerState`, `FeatureStatus`, `Info`, `State` |
| `subscription` | `Response`, `UnsubscribeOrderBook` |
| `subscription/types` | `LedgerStream`, `OrderBookStream`, `TransactionStream`, `ValidationStream` |
| `subscription/v1` | `Response`, `UnsubscribeOrderBook` |
| `subscription/v1/types` | `OrderBook` |
| `transactions` | `EntryRequest`, `EntryResponse`, `SubmitMultisignedResponse`, `TxRequest`, `TxResponse` |
| `transactions/v1` | `EntryRequest`, `EntryResponse`, `TxRequest`, `TxResponse` |

</details>

### Ledger entry types

Remove references to `ledger.ErrUnsupportedLedgerObjectType`. No function returned this error. For an unknown ledger entry type, match `ledger.ErrUnrecognizedLedgerObjectType` with `errors.As`.

`NFToken` moved from `xrpl/transaction/types` to `xrpl/ledger-entry-types`. Preserve the wrapper for each token, including when reading saved pages. Check the slice length before indexing a page returned by a server.

```go title="Before (v0.3.1)"
func tokenID(id types.NFTokenID, uri types.NFTokenURI) types.NFTokenID {
	page := ledgerentry.NFTokenPage{NFTokens: []types.NFToken{
		{NFTokenID: id, NFTokenURI: uri},
	}}
	return page.NFTokens[0].NFTokenID
}
```

```go title="After (v0.4.0)"
func tokenID(id types.NFTokenID, uri types.NFTokenURI) types.NFTokenID {
	page := ledgerentry.NFTokenPage{NFTokens: []ledgerentry.NFTokenWrapper{
		{NFToken: ledgerentry.NFToken{NFTokenID: id, NFTokenURI: uri}},
	}}
	return page.NFTokens[0].NFToken.NFTokenID
}
```

If your application stores NFT data as JSON, check which format it uses before decoding. The new format wraps each token in an `NFToken` object. Decoding the old format without accounting for that wrapper can produce an empty token.

For example, `{"NFTokenID":"id","URI":""}` becomes `{"NFToken":{"NFTokenID":"id"}}`.

For a page in the old format, decode the array into `[]ledgerentry.NFToken` and append `ledgerentry.NFTokenWrapper{NFToken: token}` for each element. Reject a missing token ID.

`FeeSettings` separates absent legacy fields from explicit zero. `Loan.OverpaymentFee` uses a JSON integer. `AMM.LedgerEntryType` now has the named type `ledgerentry.EntryType`. Read a fee from the corresponding transaction if you need it. `PermissionedDomain` no longer has a `Fee` field.

```go title="Before (v0.3.1)"
var fees = ledgerentry.FeeSettings{ReferenceFeeUnits: 10, ReserveBase: 20000000, ReserveIncrement: 5000000}

func loanFee(raw string) ledgerentry.Loan {
	fee := types.XRPLNumber(raw)
	return ledgerentry.Loan{OverpaymentFee: &fee}
}
func ammEntry(kind string) ledgerentry.AMM                               { return ledgerentry.AMM{LedgerEntryType: kind} }
func domainFee(d ledgerentry.PermissionedDomain) types.XRPCurrencyAmount { return d.Fee }
```

```go title="After (v0.4.0)"
var fees = ledgerentry.FeeSettings{ReferenceFeeUnits: new(uint32(10)), ReserveBase: new(uint32(20000000)), ReserveIncrement: new(uint32(5000000))}

func loanFee(raw string) (ledgerentry.Loan, error) {
	n, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return ledgerentry.Loan{}, err
	}
	return ledgerentry.Loan{OverpaymentFee: new(uint32(n))}, nil
}
func ammEntry(kind string) ledgerentry.AMM {
	return ledgerentry.AMM{LedgerEntryType: ledgerentry.EntryType(kind)}
}
func domainFee(tx transaction.PermissionedDomainSet) types.XRPCurrencyAmount { return tx.Fee }
```

- If your code expects a string for `AMM.LedgerEntryType`, use `string(a.LedgerEntryType)`.
- Convert `Loan.OverpaymentFee` to `uint32` only if the fee is present. Otherwise, leave it as `nil`. Reject fractional values, negative values and values that exceed the `uint32` range.
- For `FeeSettings` with `XRPFees`, use `BaseFeeDrops`, `ReserveBaseDrops` and `ReserveIncrementDrops` when supplied. Check `fees.ReserveBase != nil` before reading `*fees.ReserveBase`. For example, `ReserveBase: new(uint32(0))` emits `"ReserveBase":0`. The SDK omits `ReserveBase` from the JSON output when it is `nil`. It also omits `BaseFee` when it is empty.

### Decode ledger objects in integration tests

The `xrpl/testutil/integration` helper `DecodeLedgerObject[T]` now requires `*T` to implement `ledger.Object`. It calls `FlatLedgerObject.DecodeInto`, so each test fixture must include the matching `LedgerEntryType`.

Replace `integration.DecodeLedgerObject[*ledger.AccountRoot](t, node)` with `integration.DecodeLedgerObject[ledger.AccountRoot](t, node)`. If you store the result in `account`, pass `&account` to functions that expect a pointer.

### Equality and map keys

Slices make `ledgerentry.DepositPreauthObj` (new `AuthorizeCredentials` of type `types.AuthorizeCredentialList` and an omitted empty `Authorize`), `pathtypes.BookOffer` and both v1 and v2 `path.DepositAuthorizedRequest` and `path.DepositAuthorizedResponse` non-comparable. Direct `==` and use as map keys fail to compile. Comparing two interface values that hold the same non-comparable type can panic.

```go title="Before (v0.3.1)"
func same(a, b path.DepositAuthorizedResponse) bool { return a == b }

var seen = map[pathtypes.BookOffer]bool{}
```

```go title="After (v0.4.0)"
func same(a, b path.DepositAuthorizedResponse) bool { return reflect.DeepEqual(a, b) }

var seen = map[types.Hash256]bool{}
```

`reflect.DeepEqual` distinguishes a nil slice from an empty one. Use the new map only if identity means a known nonempty offer `Index` in a single snapshot. If the application compares whole values, compare the relevant fields instead. Include credentials in cache keys when they affect authorization.

## RPC queries

### Request interfaces and JSON

`rpc.APIVersionRequest` and `rpc.XRPLRequest` no longer require `SetAPIVersion(int)`. The client injects `api_version` during serialization without mutating the caller's request. Concrete requests embedding `common.BaseRequest` keep the setter. Do not rely on a changed `Version` after sending the request.

```go title="Before (v0.3.1)"
func versionOf(r rpc.APIVersionRequest) int {
	r.SetAPIVersion(2)
	return r.APIVersion()
}
func encodeEntry(r ledger.EntryRequest) ([]byte, error) { return r.MarshalJSON() }
```

```go title="After (v0.4.0)"
func versionOf(r rpc.APIVersionRequest) int             { return r.APIVersion() }
func encodeEntry(r ledger.EntryRequest) ([]byte, error) { return json.Marshal(r) }
```

Choose the request type from the correct API package. Use `json.Marshal` for `amm.InfoRequest`, `ledger.EntryRequest`, `server.DefinitionsRequest` and `transactions.SimulateRequest`. Remove constraints or assertions that require these four types to implement `json.Marshaler`.

### Query examples

The examples use the default v2 packages. For v1, keep the `/v1` imports and apply the same conversion where indicated. For example, the queue pointer change applies to both versions.

#### Queues and selected ledgers

In both API versions, check that `InfoResponse.QueueData` is non-nil before accessing its fields. A `txn_count` of `0` means the queue is empty. If the server omits `QueueData`, the queue status is unknown.

For `ledger.Response` and `path.BookOffersResponse`, `Validated` has three possible states.

| `Validated` | Meaning |
| --- | --- |
| `true` | The server reports that the ledger is validated. |
| `false` | The server reports that the ledger is unvalidated. |
| `nil` | The server omitted the validation status. |

For `selected` the second return value means the ledger is confirmed. Use `confirmed` to retain the separate unknown state on a book response.

```go title="Before (v0.3.1)"
func confirmed(r path.BookOffersResponse) bool { return r.Validated }
func queue(r account.InfoResponse) (bool, types.XRPCurrencyAmount) {
	return r.QueueData.AuthChangeQueued, r.QueueData.MaxSpendDropsTotal
}
func selected(r ledger.Response) (string, bool) {
	return r.Ledger.LedgerHash, r.Validated
}
```

```go title="After (v0.4.0)"
func confirmed(r path.BookOffersResponse) (value, known bool) {
	if r.Validated == nil {
		return false, false
	}
	return *r.Validated, true
}
func queue(r account.InfoResponse) (*bool, *types.XRPCurrencyAmount, bool) {
	if r.QueueData == nil {
		return nil, nil, false
	}
	return r.QueueData.AuthChangeQueued, r.QueueData.MaxSpendDropsTotal, true
}
func selected(r ledger.Response) (string, bool) {
	if r.Ledger == nil || r.Validated == nil || !*r.Validated {
		return "", false
	}
	return r.Ledger.LedgerHash, true
}
```

For the selected case, pass a selector such as `&ledger.Request{LedgerIndex: common.Validated}` to `client.GetLedger`. Without a selector, xrpld can supply `Closed` and `Open` instead. Check each pointer before using `r.Closed.Ledger` or `r.Open.Ledger`. An open ledger is not proof of finality.

### Ledger contents and queued transactions

For `ledger_data` v2, `DataResponse.LedgerIndex` changed from `string` to `common.LedgerIndex`. The v1 field stays `uint32`. To migrate saved v2 responses, convert `"ledger_index":"42"` to `"ledger_index":42`. Omit the field for an empty string. For other strings, use `strconv.ParseUint(s, 10, 32)` and check the error.

The new `pageIndex` treats zero as a missing index. If your application distinguishes an explicit zero from an absent field, read `ledger_index` separately with `json.RawMessage`.

For `ledger` in either API version, xrpld requires special permissions for `Accounts` and `Full`. With either option, `BaseLedger.AccountState` can contain string IDs or objects, depending on expansion and binary mode. Check each item before processing it.

```go title="Before (v0.3.1)"
func pageIndex(r ledger.DataResponse) string                           { return r.LedgerIndex }
func contents(l ledgertypes.BaseLedger) []ledgerentry.FlatLedgerObject { return l.AccountState }
func queuedV1(q ledgerv1types.QueueData) transaction.FlatTransaction   { return q.Tx }
func queued(q ledgertypes.QueueData) transaction.FlatTransaction       { return q.Tx }
```

```go title="After (v0.4.0)"
func pageIndex(r ledger.DataResponse) string {
	if r.LedgerIndex == 0 {
		return ""
	}
	return r.LedgerIndex.Ledger()
}
func inspectState(item any) (string, ledgerentry.FlatLedgerObject, error) {
	switch v := item.(type) {
	case string:
		return v, nil, nil
	case map[string]any:
		return "", ledgerentry.FlatLedgerObject(v), nil
	case ledgerentry.FlatLedgerObject:
		return "", v, nil
	default:
		return "", nil, fmt.Errorf("unexpected ledger item %T", item)
	}
}
func queuedV1(q ledgerv1types.QueueData) (string, transaction.FlatTransaction, error) {
	switch v := q.Tx.(type) {
	case string:
		return v, nil, nil
	case map[string]any:
		return "", transaction.FlatTransaction(v), nil
	case transaction.FlatTransaction:
		return "", v, nil
	default:
		return "", nil, fmt.Errorf("unexpected queued transaction %T", v)
	}
}
func queued(q ledgertypes.QueueData) (types.Hash256, transaction.FlatTransaction, string) {
	return q.Hash, q.TxJSON, q.TxBlob
}
```

Apply `inspectState` to each item of `l.AccountState`. For binary data check the object's `hash` and `tx_blob` keys. For v1 `QueueData.Tx` changed from `transaction.FlatTransaction` to `any`. Check for a string or an object before reading transaction fields. Use the requested mode to distinguish binary data from a hash. In v2 select the returned representation from `Hash`, `TxJSON` and `TxBlob`.

For `ledger_data` entries use `State.LedgerObject` for JSON and `State.Data` for binary. The new decoder rejects empty `"data":""` and invalid present values for `index`, `data` or `LedgerEntryType` with `ledgertypes.ErrInvalidStateField`. Keep its custom decoder when wrapping the type. See [ledger response shapes](/docs/xrpl/ledger-entry-types).

### Book offers and ledger selectors

In v1 and v2 `path.BookOffersRequest.LedgerIndex` changed from `common.LedgerIndex` to the interface `common.LedgerSpecifier`. **A direct call to `q.LedgerIndex.Uint32()` no longer compiles.** A title such as `common.Validated` has no numeric index. Use a checked assertion. This example accepts numeric values and non-nil numeric pointers.

```go title="Before (v0.3.1)"
func number(q path.BookOffersRequest) (uint32, bool) { return q.LedgerIndex.Uint32(), true }
func book(issuer string) path.BookOffersRequest {
	return path.BookOffersRequest{
		TakerGets: pathtypes.BookOfferCurrency{Currency: "XRP"},
		TakerPays: pathtypes.BookOfferCurrency{Currency: "USD", Issuer: issuer},
	}
}
```

```go title="After (v0.4.0)"
func number(q path.BookOffersRequest) (uint32, bool) {
	switch index := q.LedgerIndex.(type) {
	case common.LedgerIndex:
		return index.Uint32(), true
	case *common.LedgerIndex:
		if index != nil {
			return index.Uint32(), true
		}
	}
	return 0, false
}
func book(issuer string) path.BookOffersRequest {
	return path.BookOffersRequest{
		TakerGets: ledgerentry.Asset{Currency: "XRP"},
		TakerPays: ledgerentry.Asset{Currency: "USD", Issuer: types.Address(issuer)},
	}
}
```

A zero numeric field used to disappear from JSON. Now `LedgerIndex: common.LedgerIndex(0)` sends `0`. Use nil to omit it. To read saved requests, decode the selector separately. The standard JSON decoder cannot put a number in an empty `LedgerSpecifier` interface.

```go title="Before (v0.3.1)"
func readBook(raw []byte) (path.BookOffersRequest, error) {
	var q path.BookOffersRequest
	err := json.Unmarshal(raw, &q)
	return q, err
}
```

```go title="After (v0.4.0)"
func readBook(raw []byte) (path.BookOffersRequest, error) {
	var q struct {
		path.BookOffersRequest
		Index json.RawMessage `json:"ledger_index"`
	}
	if err := json.Unmarshal(raw, &q); err != nil {
		return path.BookOffersRequest{}, err
	}
	index, err := common.UnmarshalLedgerSpecifier(q.Index)
	if err != nil {
		return path.BookOffersRequest{}, err
	}
	q.LedgerIndex = index
	return q.BookOffersRequest, nil
}
```

Test `{"ledger_index":42,"limit":5}`, `"validated"`, absence, null and an invalid name. `UnmarshalLedgerSpecifier` accepts quoted decimal indices and now returns nil for null. A typed nil pointer inside an interface can still cause validation errors. Assign nil to the interface itself.

### Subscriptions and offer amounts

`pathtypes.BookOfferCurrency` was removed. Use `ledgerentry.Asset` for requests and subscriptions. Supply a currency and issuer for a trust line, only `Currency: "XRP"` for XRP, or `ledgerentry.Asset{MPTIssuanceID:id}` alone for an MPT. Apply this to `OrderBook` and `UnsubscribeOrderBook` in v1 and v2. The two sides of each book must be different and valid.

```go title="Before (v0.3.1)"
func watch(issuer types.Address) (streams.OrderBook, subscription.UnsubscribeOrderBook) {
	gets := types.IssuedCurrencyAmount{Currency: "XRP"}
	pays := types.IssuedCurrencyAmount{Currency: "USD", Issuer: issuer}
	return streams.OrderBook{TakerGets: gets, TakerPays: pays},
		subscription.UnsubscribeOrderBook{TakerGets: gets, TakerPays: pays}
}
func offers(r subscription.Response) []ledgerentry.Offer { return r.Offers }
func funded(o pathtypes.BookOffer) any                   { return o.TakerGetsFunded }
```

```go title="After (v0.4.0)"
func watch(issuer types.Address) (streams.OrderBook, subscription.UnsubscribeOrderBook) {
	gets := ledgerentry.Asset{Currency: "XRP"}
	pays := ledgerentry.Asset{Currency: "USD", Issuer: issuer}
	return streams.OrderBook{TakerGets: gets, TakerPays: pays},
		subscription.UnsubscribeOrderBook{TakerGets: gets, TakerPays: pays}
}
func offers(r subscription.Response) []pathtypes.BookOffer { return r.Offers }
func funded(o pathtypes.BookOffer) (types.CurrencyAmount, bool) {
	return o.TakerGetsFunded, o.TakerGetsFunded != nil
}
```

- **Response types.** Both API versions return `[]pathtypes.BookOffer` for `subscription.Response.Offers`. `AdditionalBooks` now stores other directories in `[]ledgerentry.Book`. `OwnerFunds` remains a string.
- **Optional fields.** In a fresh response, `Offers` stays `nil` if the server omits `offers`. An empty array (`[]`) represents an empty snapshot. Check `TakerPays`, `TakerGets`, `TakerPaysFunded` and `TakerGetsFunded` for `nil` before using `Kind()` or a type switch.
- **Serialization.** The SDK omits `OrderBook.Taker` when it is empty. It always includes both `taker_gets` and `taker_pays` for each book in an unsubscribe request.
- **Subscription validation.** Validate subscribe and unsubscribe requests before sending them. Check for `common.ErrConflictingBookAsset`, `common.ErrInvalidBookAsset` and `common.ErrIdenticalBookAssets`. Errors include the book index.

### Paths and deposit authorization

In API v1 and v2, `FindCreateRequest.Paths` now has one slice per path and `FindResponse.Status` changed from `bool` to `string`. These examples assume `q` already contains the source account, destination account and destination amount.

```go title="Before (v0.3.1)"
func search(c *websocket.Client, q path.FindCreateRequest, a, b transaction.PathStep) (bool, error) {
	q.Subcommand = path.Create
	q.Paths = []transaction.PathStep{a, b}
	r, err := c.FindPathCreate(&q)
	if err != nil {
		return false, err
	}
	return r.Status, nil
}
```

```go title="After (v0.4.0)"
func search(c *websocket.Client, q path.FindCreateRequest, a, b transaction.PathStep) error {
	q.Subcommand = path.Create
	q.Paths = [][]transaction.PathStep{{a, b}}
	_, err := c.FindPathCreate(&q)
	return err
}
```

Check the error returned by `FindPathCreate`, `FindPathStatus` or `FindPathClose`. A successful response can omit `result.status`, leaving `FindResponse.Status` empty. To read the WebSocket envelope status, use `Client.Request` and inspect `ClientResponse.Status`.

`{{a,b}}` means one path with two steps. `{{a},{b}}` means two alternatives. Preserve the intended grouping even though xrpld ignores `Paths` when starting a search. For payments, `IsPath` checks every step. Separate account hops from currency/issuer hops. An [MPT hop](/docs/xrpl/mpt#use-an-mpt-in-a-payment-path) can carry a matching issuer. A bare account or issuer cannot immediately follow it.

In v1 and v2, both `DepositAuthorizedRequest` and `DepositAuthorizedResponse` gained `Credentials`. Preserve the omitted list when no credentials are supplied. A non-nil list must contain 1–8 distinct nonzero 64-hex IDs. Hex case does not distinguish IDs. Check for `pathtypes.ErrInvalidCredentials`.

```go title="Before (v0.3.1)"
func depositRequest(from, to types.Address) path.DepositAuthorizedRequest {
	return path.DepositAuthorizedRequest{SourceAccount: from, DestinationAccount: to}
}
```

```go title="After (v0.4.0)"
func depositRequest(from, to types.Address, ids types.CredentialIDs) (path.DepositAuthorizedRequest, error) {
	q := path.DepositAuthorizedRequest{SourceAccount: from, DestinationAccount: to, Credentials: ids}
	return q, q.Validate()
}
```

Use [the comparison example](#equality-and-map-keys) for response equality.

### History and metadata

Expanded `account_tx`, `nft_history`, `transaction_entry` and transaction streams now use `transaction.TxMetadataBuilder`. Preserve the builder when you need `NFTokenID`, `NFTokenIDs`, `OfferID` or `MPTIssuanceID`. Convert only at a boundary that still expects `TxObjMeta` or `TxMeta`.

```go title="Before (v0.3.1)"
func accountMeta(t account.Transaction) transaction.TxMeta { return t.Meta }
func history(t clio.NFTHistoryTransactions) (transaction.FlatTransaction, transaction.TxObjMeta) {
	return t.Tx, t.Meta
}
func metadata(a txv1.EntryResponse, b transactions.EntryResponse) (transaction.TxObjMeta, transaction.TxObjMeta) {
	return a.Metadata, b.Metadata
}
func streamMeta(s streams.TransactionStream) transaction.TxObjMeta { return s.Meta }
```

```go title="After (v0.4.0)"
func accountMeta(t account.Transaction) transaction.TxMeta { return t.Meta.AsTxObjMeta() }
func history(t clio.NFTHistoryTransactions) (transaction.FlatTransaction, transaction.TxObjMeta) {
	return t.TxJSON, t.Meta.AsTxObjMeta()
}
func metadata(a txv1.EntryResponse, b transactions.EntryResponse) (transaction.TxObjMeta, transaction.TxObjMeta) {
	return a.Metadata.AsTxObjMeta(), b.Meta.AsTxObjMeta()
}
func streamMeta(s streams.TransactionStream) transaction.TxObjMeta { return s.Meta.AsTxObjMeta() }
```

| Response | Before | After |
| --- | --- | --- |
| Clio `NFTHistoryTransactions` v2 | `Tx`, key `tx` | `TxJSON`, key `tx_json`. v1 keeps `Tx` |
| `EntryResponse` | `Metadata`, key `metadata` | v2 `Meta`, key `meta`. v1 keeps `Metadata` |
| `TransactionStream` and `OrderBookStream` | `Meta` as `TxObjMeta` | `Meta` as builder in both API versions |
| v1 `tx` response | `{"ct_id":"…","Tx":{"Sequence":42}}` | `{"ctid":"…","Sequence":42}`. Read `r.CtID` and `r.Tx["Sequence"]` |
| v1 binary `tx` | String payloads could fail decoding | `{"tx":"AB","meta":"CD"}` populates `TxBlob` and `MetaBlob` |
| Clio `NFTInfoResponse` v1/v2 and `clio/types.NFToken` | `{"nft_sequence":7}` | `{"nft_serial":7}`. The Go field stays `NFTokenSequence` |

Decode old persisted data using its original wire keys before writing the new shape. Distinguish binary history (`TxBlob` and `MetaBlob`) from expanded JSON. See [Clio taxons and empty URIs](#clio-ranges-and-taxons) and [stored NFT records](#stored-clio-nft-records-and-balances).

### Clio ranges and taxons

Replace unsigned bounds with `int` in `NFTHistoryRequest` v1/v2. Use `-1` for an open bound. Zero is omitted. Before converting a `uint` variable `n`, reject `n > ^uint(0)>>1` to prevent overflow.

```go title="Before (v0.3.1)"
func nftRange(id string, lo, hi uint) clio.NFTHistoryRequest {
	return clio.NFTHistoryRequest{NFTokenID: id, LedgerIndexMin: lo, LedgerIndexMax: hi}
}
func issuerQuery(issuer types.Address, n uint32) clio.NFTsByIssuerRequest {
	return clio.NFTsByIssuerRequest{Issuer: issuer, NftTaxon: n}
}
```

```go title="After (v0.4.0)"
func nftRange(id string, lo, hi int) (clio.NFTHistoryRequest, error) {
	q := clio.NFTHistoryRequest{NFTokenID: id, LedgerIndexMin: lo, LedgerIndexMax: hi}
	return q, q.Validate()
}
func issuerQuery(issuer types.Address, n *uint32) clio.NFTsByIssuerRequest {
	return clio.NFTsByIssuerRequest{Issuer: issuer, NftTaxon: n}
}
```

`issuerQuery(issuer, 0)` used to omit the filter. Use `issuerQuery(issuer, nil)` for all taxons and `issuerQuery(issuer, new(uint32(0)))` for taxon zero.

On read, distinguish an absent response taxon from taxon zero. A serialized Clio `NFToken` now includes `"uri":""` when empty. If your application needs a nonempty URI, check the value.

```go title="Before (v0.3.1)"
func issuerTaxon(r clio.NFTsByIssuerResponse) uint32 { return r.NFTokenTaxon }
func hasURI(record map[string]any) bool {
	_, present := record["uri"]
	return present
}
```

```go title="After (v0.4.0)"
func issuerTaxon(r clio.NFTsByIssuerResponse) (uint32, bool) {
	if r.NFTokenTaxon == nil {
		return 0, false
	}
	return *r.NFTokenTaxon, true
}
func hasURI(record map[string]any) bool {
	uri, ok := record["uri"].(string)
	return ok && uri != ""
}
```

Clio rejects `current`, `closed` and typed nil ledger pointers for these queries with `common.ErrUnsupportedClioLedgerSpecifier`. NFT history rejects bounds below `-1`, reversed positive bounds and a point selector with a concrete range. Match `common.ErrInvalidLedgerRange` or `common.ErrLedgerSelectorAndRange`. For example, use `nftRange(id, 50, 90)` without `LedgerIndex: common.Validated`.

### Oracle prices

`TrimThreshold` sent `trim_threshold`. `TimeThreshold` (`*uint32`) sends `time_threshold` in seconds. Confirm that filtering old prices is intended. `Trim` is a separate percentage.

```go title="Before (v0.3.1)"
func price(address string) oracle.GetAggregatePriceRequest {
	return oracle.GetAggregatePriceRequest{
		BaseAsset: "XRP", QuoteAsset: "USD", TrimThreshold: 60,
		Oracles: []oracletypes.Oracle{{Account: address, OracleDocumentID: uint32(1)}},
	}
}
```

```go title="After (v0.4.0)"
func price(address string) (oracle.GetAggregatePriceRequest, error) {
	q := oracle.GetAggregatePriceRequest{
		BaseAsset: "XRP", QuoteAsset: "USD", TimeThreshold: new(uint32(60)),
		Oracles: []oracletypes.Oracle{{Account: address, OracleDocumentID: uint32(1)}},
	}
	return q, q.Validate()
}
```

Use nil to omit the time filter. An explicit zero disables filtering on xrpld and selects only prices at the latest timestamp on Clio. Supply both assets, 1–200 oracles, a nonempty account per oracle and a document ID that fits a uint32 as an integer or decimal string. Keep `Trim` at or below 25. For the new validation failures match `oracle.ErrMissingBaseAsset`, `ErrMissingQuoteAsset`, `ErrInvalidOracleCount`, `ErrInvalidOracle` or `ErrInvalidTrim`.

### Server features and expiry

`FeatureResponse` wraps its map in `Features`. The top-level `Majority` is a new `*uint32`. Individual `FeatureStatus.Majority` values are `uint32`. Replace `server.FeatureResponse{id:status}` with `server.FeatureResponse{Features:map[string]servertypes.FeatureStatus{id:status}}`. Initialize the map before writing. Use 64-hex amendment IDs. Unknown non-amendment keys are ignored on read. Encoding invalid keys or decoding malformed values can return `server.ErrInvalidFeatureResponse`.

```go title="Before (v0.3.1)"
func feature(r server.FeatureResponse, id string) (servertypes.FeatureStatus, bool) {
	status, ok := r[id]
	return status, ok
}
func expirations(pages [][]byte) ([]string, error) {
	var s servertypes.State
	var out []string
	for _, page := range pages {
		if err := s.UnmarshalJSON(page); err != nil {
			return nil, err
		}
		out = append(out, s.ValidatorListExpires)
	}
	return out, nil
}
```

```go title="After (v0.4.0)"
func feature(r server.FeatureResponse, id string) (servertypes.FeatureStatus, bool) {
	status, ok := r.Features[id]
	return status, ok
}
func expirations(pages [][]byte) ([]string, error) {
	var out []string
	for _, page := range pages {
		var s servertypes.State
		if err := json.Unmarshal(page, &s); err != nil {
			return nil, err
		}
		value := ""
		if s.ValidatorListExpires != nil {
			value = strconv.FormatUint(uint64(*s.ValidatorListExpires), 10)
		}
		out = append(out, value)
	}
	return out, nil
}
```

`server/types.State.UnmarshalJSON` was removed. Remove any `json.Unmarshaler` assertion for this type. `ValidatorListExpires` changed from `string` to `*uint32`. Leave `server/types.Info` alone.

**Declare the state inside the loop.** In v0.3.1 the decoder replaced it on each read. In v0.4.0 an omitted field keeps its previous value. For `{"validator_list_expires":42}` followed by `{}`, expect `["42",""]`. Reusing the state would give `["42","42"]`. Numeric zero must still give `"0"`.

For stored responses, the next reader checks only the expiry field. It accepts both quoted decimals and numbers. It preserves `"00042"`, which fails to decode directly into `json.Number`. It rejects fractions, negatives, empty strings and overflow.

Here a missing or null field means no expiry. The old reader returned the text `"null"` for explicit null. If your application relies on that distinction, check for the key in a `map[string]json.RawMessage` first. To write the new wire format, parse nonempty decimal text with `strconv.ParseUint(text, 10, 32)` and emit the result as a number. For example, `"00042"` becomes `42`.

```go title="Before (v0.3.1)"
func savedExpiration(raw []byte) (string, error) {
	var s servertypes.State
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	return s.ValidatorListExpires, nil
}
```

```go title="After (v0.4.0)"
func savedExpiration(raw []byte) (string, error) {
	var record struct {
		Expires *json.RawMessage `json:"validator_list_expires"`
	}
	if err := json.Unmarshal(raw, &record); err != nil {
		return "", err
	}
	if record.Expires == nil {
		return "", nil
	}
	value := *record.Expires
	text := string(value)
	if value[0] == '"' {
		if err := json.Unmarshal(value, &text); err != nil {
			return "", err
		}
	}
	if _, err := strconv.ParseUint(text, 10, 32); err != nil {
		return "", err
	}
	return text, nil
}
```

### Query validation

`Validate()` can now fail before a request reaches the server. For account history choose either a range or a point according to intent. In v2 even `-1` counts as a supplied bound. v1 still permits a point with a range. Both versions require `Account` and check positive range order, `Delegate.DelegateFilter` (`"actor"` or `"authorizer"`) and any nonempty `Delegate.CounterParty` address.

```go title="Before (v0.3.1)"
func accountHistory(a types.Address) account.TransactionsRequest {
	return account.TransactionsRequest{Account: a, LedgerIndex: common.Validated, LedgerIndexMin: -1}
}
func lookup(hash string) transactions.TxRequest { return transactions.TxRequest{Transaction: hash} }
```

```go title="After (v0.4.0)"
func accountHistory(a types.Address) (account.TransactionsRequest, error) {
	q := account.TransactionsRequest{Account: a, LedgerIndex: common.Validated} // One ledger.
	return q, q.Validate()
}
func lookup(hash string) (transactions.TxRequest, error) {
	q := transactions.TxRequest{Transaction: hash}
	return q, q.Validate()
}
```

If you wanted history across ledgers, remove the point and keep the range instead. Match `common.ErrLedgerSelectorAndRange` or `common.ErrInvalidLedgerRange` with `errors.Is`.

For `transactions.TxRequest` in v1/v2 use a non-nil request and exactly one of `Transaction` (`"0"` or a 64-hex hash) and `CTID` (16 hex characters starting with C or c). For example, use `transactions.TxRequest{CTID:"C000000100000000"}` alone. An empty `Transaction` is omitted. When both bounds are positive require `0 <= MaxLedger - MinLedger <= 1000`. Check order before unsigned subtraction. Match `ErrInvalidTxRequest` in the request package and the specific `common.ErrInvalidTxHash`, `ErrInvalidCTID`, `ErrInvalidLedgerRange` or `ErrExcessiveTxLedgerRange`.

## JSON responses and type switches

### Numbers in dynamic maps

In both API versions of `account_tx`, `nft_history` and `tx`, dynamic transaction and metadata maps can hold `json.Number`. WebSocket transaction streams still decode numbers as `float64`. Handle a missing field or invalid number without a panic.

```go title="Before (v0.3.1)"
func sequence(tx transaction.FlatTransaction) uint32 { return uint32(tx["Sequence"].(float64)) }
```

```go title="After (v0.4.0)"
func sequence(tx transaction.FlatTransaction) (uint32, error) {
	n, ok := typecheck.ToUint32(tx["Sequence"])
	if !ok {
		return 0, errors.New("missing or invalid Sequence")
	}
	return n, nil
}
```

`typecheck.ToString(json.Number("21"))` used to return `"21", true`. It now returns `"", false`. Use `n.String()` for a known `json.Number` or parse the value according to its field. `ToUint32` now rejects invalid JSON numbers such as `+21`, `021`, `0x15` and `21/1`. Preserve large values as decimal text until you know the target range.

### Embedded JSON methods

A method promoted from an anonymous field can consume the whole object. For example, `{"Label":"trade","tx_json":{"Sequence":42}}` can lose `Label` without an error. For flat JSON, decode the SDK type and application fields separately. Commit both to the receiver only after both reads succeed.

```go title="Before (v0.3.1)"
type Item struct {
	account.Transaction
	Label string
}
```

```go title="After (v0.4.0)"
type Item struct {
	account.Transaction
	Label string
}

func (x *Item) UnmarshalJSON(raw []byte) error {
	var tx account.Transaction
	if err := json.Unmarshal(raw, &tx); err != nil {
		return err
	}
	var extra struct{ Label string }
	if err := json.Unmarshal(raw, &extra); err != nil {
		return err
	}
	*x = Item{Transaction: tx, Label: extra.Label}
	return nil
}
```

Assert that `item.Label == "trade"` and `sequence(item.Tx)` returns 42. For nested JSON, use a named field with the correct JSON tag. A defined type removes the SDK methods. Use that approach only if ordinary field decoding is sufficient, for example to read just the standard fields of a WebSocket response. A type alias with `=` retains the methods.

```go title="Before (v0.3.1)"
type Envelope struct {
	websocket.ClientResponse
	Label string
}
```

```go title="After (v0.4.0)"
type ResponseFields websocket.ClientResponse
type Envelope struct {
	ResponseFields
	Label string
}
```

Check these anonymous fields, including embedded pointers. Some nil embedded pointers now produce `*json.InvalidUnmarshalError`. Keep SDK decoding for typed amounts, `ledger_data`, large numbers and binary responses.

| Types with new JSON methods | Check |
| --- | --- |
| `account.Transaction`, `clio.NFTHistoryTransactions` and `transactions.TxResponse` in v1/v2, `account/v1/types.AccountData` | Test sibling fields on read. The three v1 transaction/history types also implement `MarshalJSON` |
| `ledger/types.State` and its v1 alias, `server.FeatureResponse` | Test both reads and writes. Their methods translate between different Go and JSON shapes |
| `pathtypes.BookOffer`, v2 `streams.TransactionStream` and `OrderBookStream`, `websocket.ClientResponse` | Test reads with actual response shapes |
| `ledgerentry.AMM`, `AuctionSlot` and transactions below | Test a concrete amount and a missing field on a reused receiver |

#### Flat v1 transaction records

A v1 `tx` response stores expanded transaction fields at the root. **Remove application keys before SDK decoding.** Applying the `account.Transaction` pattern above to this flat response puts `Label` into `tx.Tx`. The next save fails with `Label already present` and the binary codec rejects the extra key.

This application reserves one required string key, `Label`. Its old records can include `ct_id` and a nested `Tx`. The v0.4.0 reader accepts a nested object under `tx` as well as root fields. Its writer emits `ctid` and root fields for expanded transactions, or `tx` and `meta` strings for binary data. Reject conflicting old and new keys. For this storage format, allow only the known response fields alongside a nested or binary transaction. Otherwise a record such as `{"Label":"trade","Tx":{"Sequence":42},"Fee":"12"}` would silently lose `Fee`.

```go title="Before (v0.3.1)"
func loadItem(raw []byte) (txv1.TxResponse, string, error) {
	var item struct {
		txv1.TxResponse
		Label string
	}
	err := json.Unmarshal(raw, &item)
	return item.TxResponse, item.Label, err
}

func saveItem(tx txv1.TxResponse, label string) ([]byte, error) {
	return json.Marshal(struct {
		txv1.TxResponse
		Label string
	}{tx, label})
}
```

```go title="After (v0.4.0)"
func loadItem(raw []byte) (txv1.TxResponse, string, error) {
	var fields map[string]json.RawMessage
	var tx txv1.TxResponse
	if err := json.Unmarshal(raw, &fields); err != nil {
		return tx, "", err
	}
	var label *string
	if err := json.Unmarshal(fields["Label"], &label); err != nil {
		return tx, "", err
	}
	if label == nil {
		return tx, "", errors.New("null Label")
	}
	delete(fields, "Label")
	for old, current := range map[string]string{"ct_id": "ctid", "Tx": "tx"} {
		if value, ok := fields[old]; ok {
			if _, conflict := fields[current]; conflict {
				return tx, "", fmt.Errorf("both %s and %s present", old, current)
			}
			fields[current] = value
			delete(fields, old)
		}
	}
	if _, nested := fields["tx"]; nested {
		for key := range fields {
			switch key {
			case "date", "ctid", "hash", "inLedger", "ledger_index", "meta", "validated", "tx":
			default:
				return tx, "", fmt.Errorf("unexpected root field %q alongside tx", key)
			}
		}
	}
	body, err := json.Marshal(fields)
	if err != nil {
		return tx, "", err
	}
	if err := json.Unmarshal(body, &tx); err != nil {
		return txv1.TxResponse{}, "", err
	}
	if _, conflict := tx.Tx["Label"]; conflict {
		return txv1.TxResponse{}, "", errors.New("Label inside transaction")
	}
	return tx, *label, nil
}

func saveItem(tx txv1.TxResponse, label string) ([]byte, error) {
	raw, err := json.Marshal(tx)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return nil, errors.New("expected a transaction object")
	}
	if _, exists := fields["Label"]; exists {
		return nil, errors.New("Label already present")
	}
	fields["Label"], err = json.Marshal(label)
	if err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}
```

Start with `{"Label":"trade","ct_id":"C000000100000000","Tx":{"Sequence":42}}`. Run `loadItem` and `saveItem` twice. Check the label, `CtID` and sequence after each read. Check that `tx.Tx` has no `Label`. Repeat with `{"Label":"trade","tx":"AB","meta":"CD"}` and check `TxBlob` and `MetaBlob`. If you have other application keys, extract each one before decoding.

### Reused JSON targets

Use a fresh destination for each independent response. A cache that applies partial updates needs its own merge rule. These differences affect direct calls to `json.Unmarshal(raw, &value)` on an existing concrete value. Client [`GetResult`](#rpc-and-websocket-errors) has its own replacement policy.

| Target and next input | v0.3.1 | v0.4.0 |
| --- | --- | --- |
| `transaction.Clawback`, `transaction.EscrowCreate`, `ledgerentry.Escrow`, `ledgerentry.NFTokenOffer` or `ledgerentry.Offer`, then `null` | Cleared the value | Keeps the previous value, including amounts |
| `amm.Info`, then `{}` | Kept previous fields | Clears all fields. A partial object also clears omitted fields |
| [`servertypes.State`](#server-features-and-expiry), then `{}` | Cleared the value | Keeps previous fields |

#### Clear a record on null

If a top-level `null` means "clear the record", decode through a pointer variable. With `{"Amount":"31"}` followed by `null`, this function must return a nil amount. An object replaces the record. In v0.4.0, `{"Amount":null}` sets the amount to nil and resets omitted fields. `ledgerentry.Check` already ignored top-level `null` in v0.3.1.

```go title="Before (v0.3.1)"
func lastAmount(messages [][]byte) (types.CurrencyAmount, error) {
	var tx transaction.EscrowCreate
	for _, raw := range messages {
		if err := json.Unmarshal(raw, &tx); err != nil {
			return nil, err
		}
	}
	return tx.Amount, nil
}
```

```go title="After (v0.4.0)"
func lastAmount(messages [][]byte) (types.CurrencyAmount, error) {
	var tx *transaction.EscrowCreate
	for _, raw := range messages {
		if err := json.Unmarshal(raw, &tx); err != nil {
			return nil, err
		}
	}
	if tx == nil {
		return nil, nil
	}
	return tx.Amount, nil
}
```

#### Apply partial AMM updates

The example updates only `account`, `amount` and `amount2`. It preserves existing values for omitted fields. Setting `amount` or `amount2` to `null` clears that amount. Setting `account` to `null` leaves the account unchanged.

The SDK still decodes concrete amounts. For complete `amm_info` snapshots, decode into a fresh `amm.Info` and skip the merge.

```go title="Before (v0.3.1)"
func updatePool(pool *amm.Info, raw []byte) error {
	return json.Unmarshal(raw, pool)
}
```

```go title="After (v0.4.0)"
func updatePool(pool *amm.Info, raw []byte) error {
	var patch struct {
		Account *types.Address  `json:"account"`
		Amount  json.RawMessage `json:"amount"`
		Amount2 json.RawMessage `json:"amount2"`
	}
	if err := json.Unmarshal(raw, &patch); err != nil {
		return err
	}
	next := *pool
	if patch.Account != nil {
		next.Account = *patch.Account
	}
	var err error
	if patch.Amount != nil {
		next.Amount, err = types.UnmarshalCurrencyAmount(patch.Amount)
		if err != nil {
			return err
		}
	}
	if patch.Amount2 != nil {
		next.Amount2, err = types.UnmarshalCurrencyAmount(patch.Amount2)
		if err != nil {
			return err
		}
	}
	*pool = next
	return nil
}
```

Start with `{"account":"a","amount":"10","amount2":"20"}`. Apply `{"amount":"30"}`, then `{}`. The cache must still contain `a`, `30` and `20`. Reject an invalid amount without changing the pool. Define a rule for every additional field your cache supports.

#### Other amount decoders

Transaction types with new amount decoders include `AMMBid`, `AMMCreate`, `AMMDeposit`, `AMMWithdraw`, `CheckCash`, `CheckCreate`, `LoanBrokerCoverClawback`, `LoanBrokerCoverDeposit`, `LoanBrokerCoverWithdraw`, `LoanPay`, `NFTokenAcceptOffer`, `NFTokenCreateOffer`, `NFTokenMint`, `OfferCreate`, `Payment`, `TrustSet`, `VaultClawback`, `VaultDeposit` and `VaultWithdraw`. A successful object decode replaces the whole transaction. An outer `Decoder.DisallowUnknownFields` does not apply inside the custom decoder. Validate raw keys separately if your application requires that policy.

### Aliases

A type switch can have only one case for each type. Keep a separate API version, transport or subscription ID if the application needs to distinguish the sources.

```go title="Before (v0.3.1)"
func category(v any) string {
	switch v.(type) {
	case pathtypes.Alternative, pathtypes.RippleAlternative:
		return "path"
	case ledgertypes.State, ledgerv1types.State:
		return "state"
	case streams.TransactionStream, streams.OrderBookStream:
		return "transaction"
	case rpc.XRPLResponseWarning, websocket.ResponseWarning:
		return "warning"
	}
	return "other"
}
```

```go title="After (v0.4.0)"
func category(v any) string {
	switch v.(type) {
	case pathtypes.Alternative:
		return "path"
	case ledgertypes.State:
		return "state"
	case streams.TransactionStream:
		return "transaction"
	case common.ResponseWarning:
		return "warning"
	}
	return "other"
}
```

`RippleAlternative` aliases `Alternative` and can carry `DestinationAmount`. `ledger/v1/types.State` aliases `ledger/types.State`. Only v2 `OrderBookStream` aliases `TransactionStream`. Existing `websocket.Client.OnOrderBook` callbacks can keep the alias in their signature. Both clients' warning names and `streams.ResponseWarning` alias `common.ResponseWarning`.

## Review runtime behavior

### Balance changes JSON output

The Go field stays `transaction.Balance.Value`. Change the key in consumers of `GetBalanceChanges` output, fixtures and storage adapters. These are JSON fragments from a balance.

```json title="Before (v0.3.1)"
{"amount":"100","currency":"USD","issuer":"r..."}
```

```json title="After (v0.4.0)"
{"value":"100","currency":"USD","issuer":"r..."}
```

The new decoder silently ignores the old key. Keep a compatibility reader for stored records if you need both versions. Use decimal strings for exact deltas. Check the error from `GetBalanceChanges` before consuming any results. Invalid balances, fractional native drops, out-of-range values and values longer than 1024 characters can now fail. Issued deltas below `1e-6` in magnitude or from `1e21` can use exponential notation.

#### Stored Clio NFT records and balances

The two readers below share `renameKey`. Apply it only to unsigned objects with a known schema. It rejects conflicting keys and preserves unrelated fields as raw JSON. For `clio.NFTInfoResponse` in v1 and v2, the Go field stays `NFTokenSequence`. A saved `{"nft_sequence":7}` would silently read as zero without conversion. For `NFTsByIssuerResponse`, convert each object inside `nfts` separately. Never rewrite a signed payload.

```go title="Before (v0.3.1)"
func readBalance(raw []byte) (transaction.Balance, error) {
	var b transaction.Balance
	err := json.Unmarshal(raw, &b)
	return b, err
}

func readNFTInfo(raw []byte) (clio.NFTInfoResponse, error) {
	var info clio.NFTInfoResponse
	err := json.Unmarshal(raw, &info)
	return info, err
}
```

```go title="After (v0.4.0)"
func renameKey(raw []byte, oldKey, newKey string) ([]byte, error) {
	var record map[string]json.RawMessage
	if err := json.Unmarshal(raw, &record); err != nil {
		return nil, err
	}
	if record == nil {
		return nil, errors.New("expected an object")
	}
	if old, ok := record[oldKey]; ok {
		if _, found := record[newKey]; found {
			return nil, fmt.Errorf("both %s and %s present", oldKey, newKey)
		}
		record[newKey] = old
		delete(record, oldKey)
	}
	return json.Marshal(record)
}

func readBalance(raw []byte) (transaction.Balance, error) {
	var b transaction.Balance
	normalized, err := renameKey(raw, "amount", "value")
	if err != nil {
		return b, err
	}
	if err := json.Unmarshal(normalized, &b); err != nil {
		return b, err
	}
	if b.Value == "" {
		return b, errors.New("missing balance value")
	}
	return b, nil
}

func readNFTInfo(raw []byte) (clio.NFTInfoResponse, error) {
	var info clio.NFTInfoResponse
	normalized, err := renameKey(raw, "nft_sequence", "nft_serial")
	if err != nil {
		return info, err
	}
	err = json.Unmarshal(normalized, &info)
	return info, err
}
```

### JSON keys and empty collections

Check JSON consumers that require keys to exist. For example, an unrequested `transactions` list used to be `null`. A requested empty list must stay `[]`.

```go title="Before (v0.3.1)"
func requested(raw []byte) (bool, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return false, err
	}
	_, present := fields["transactions"]
	return present, nil // Could also mean null.
}
```

```go title="After (v0.4.0)"
func requested(raw []byte) (bool, error) {
	var page account.NoRippleCheckResponse
	if err := json.Unmarshal(raw, &page); err != nil {
		return false, err
	}
	return page.Transactions != nil, nil
}
```

| Where to check | Before | After |
| --- | --- | --- |
| `NoRippleCheckResponse.Transactions` | `null` or `[]` | Absent or `[]` |
| `BaseLedger.AccountState` and `Transactions`, v1 `AccountData.SignerLists`, v2 `InfoResponse.SignerLists`, subscription `Offers` | Empty slice omitted | `[]` when requested and empty. Nil omitted |
| `account.Transaction` (v1/v2), `NFTHistoryTransactions` and `TxResponse` | Zero `meta` object and optional keys present | Empty `meta` omitted. Check binary fields before reading JSON. See [history](#history-and-metadata) |
| Account `ChannelsResponse` and `ObjectsResponse`, AMM info, Clio sponsoring and history, deposit authorization and vault responses | False `validated` omitted | `"validated":false` |
| `QueueData.AuthChange` and `TxMetadataBuilder.TransactionIndex` | Zero omitted | `"auth_change":false` and `"TransactionIndex":0`. `TxObjMeta` already kept zero |
| `AMM.TradingFee`, `AuctionSlot.DiscountedFee`, `VoteEntry.TradingFee`, `Credential.SubjectNode`, `RippleState.LowNode` and `HighNode` | Zero or empty key present | Omitted |
| `Loan.TotalValueOutstanding`, `PrincipalOutstanding`, `GracePeriod`, `NextPaymentDueDate`, `PaymentRemaining` and `LoanBroker.DebtMaximum` | Zero or empty key present | Omit numeric zero or empty text. An explicit `"0"` in a string-backed number stays |
| `AccountRoot.Balance`, `AMM.LedgerEntryType`, `Check.DestinationNode`, `NFTokenOffer.OwnerNode` and `NFTokenOfferNode`, `NFTokenPage.PreviousTxnID` and `PreviousTxnLgrSeq` | Zero or empty key omitted | Required keys present, for example `"Balance":"0"` |

For saved responses also check omitted zero ledger hashes and indices, limits, dates, markers, queue fields, `CloseTimeHuman`, `ClosedLedgerState.Age` and `FeatureStatus.Name`. Check these pairs in both API versions unless marked otherwise.

| Field group | Before, zero value | After |
| --- | --- | --- |
| `account.CurrenciesResponse.LedgerIndex`, `NoRippleCheckResponse.LedgerCurrentIndex`, `TransactionsResponse.Limit`, `oracle.GetAggregatePriceResponse.LedgerCurrentIndex` | `ledger_index:0`, `ledger_current_index:0` or `limit:0` | Omitted |
| `account.Transaction` | Empty `tx_blob`, `tx` (v1), `tx_json` (v2), v1 `ledger_index` and v2 `close_time_iso`, `hash`, `ledger_hash` | Omitted |
| `ledger.Response` and `DataResponse` | Empty `ledger_hash`, zero `ledger_index` (empty string for [v2 `DataResponse`](#ledger-contents-and-queued-transactions)) and null `DataResponse.Marker` | Omitted |
| `transactions.TxResponse` and v1 `clio.NFTHistoryTransactions` | Zero `ledger_index`, plus zero `date` and empty v1 `hash` on `TxResponse` | Omitted |

Avoid filling a missing key with a zero unless your schema defines that default.

### RPC and WebSocket errors

`GetResult` now replaces the whole target on success. Never use a prior page to fill missing fields on the next one. Both clients reject nil and typed nil requests with `ErrInvalidRequestPayload`. Their request encoders honor standard `encoding/json` tags. Update mocks that expected `BaseRequest` or unrequested slices on the wire.

```go title="Before (v0.3.1)"
func missingWallet(err error) bool {
	return err == rpc.ErrMissingWallet || err == websocket.ErrMissingWallet
}
```

```go title="After (v0.4.0)"
func missingWallet(err error) bool { return errors.Is(err, rpc.ErrMissingWallet) }
func serverRejected(err error) bool {
	var httpErr *rpc.ClientError
	var wsErr *websocket.ErrorWebsocketClientXrplResponse
	return errors.As(err, &httpErr) || errors.As(err, &wsErr)
}
```

Several client errors now share values across transports. Track the transport separately. RPC can return `*rpc.ClientError` even on HTTP 200 with a top-level `error`. A non-string error can produce `rpc.ErrResponseErrorFieldIsNotAString`. JSON-RPC 1.0 `error:null` with a result still works. WebSocket error frames can fail a pending request or `Connect` immediately. Handle unmatched errors in `OnError`. Match the error type even when `Type` is empty.

Cancellation can return `ctx.Err()` while a WebSocket connection attempt or write continues. A canceled wait does not establish whether a transaction was submitted. Check its status before a retry.

## Binary codec definitions

Custom definitions should come from a complete definitions JSON document. The `Fields` member is now `map[string]*definitions.FieldInstance`. Its address lost `CodecDecodeSelf` and `CodecEncodeSelf` and no longer implements `ugorji.Selfer`. `Definitions` gained `LedgerEntryFormats`, `LedgerEntryFlags`, `TransactionFlags` and private indexes. Replace non-empty positional literals with keyed literals or load the document.

```go title="Before (v0.3.1)"
var custom = definitions.Definitions{nil, nil, nil, nil, nil, nil, nil, nil}

func fieldsSelfer(d *definitions.Definitions) ugorji.Selfer { return &d.Fields }

var _ codec.UInt8 = struct{}{}
var _ codec.UInt16 = struct{}{}
var _ codec.PermissionValue = struct{}{}
var _ codec.STArray = struct{}{}
```

```go title="After (v0.4.0)"
func loadDefs(raw []byte) (*binarycodec.Codec, error) {
	defs, err := definitions.LoadDefinitions(raw)
	if err != nil {
		return nil, err
	}
	return binarycodec.NewCodec(defs), nil
}

var _ = codec.UInt8{}
var _ = codec.UInt16{}
var _ = codec.PermissionValue{}
var _ = codec.STArray{}
```

The four types above gained private fields. Remove `~struct{}` constraints for them. Typed literals still work. Treat loaded definitions as immutable. Reverse transaction and ledger entry type lookups use indexes built at load time. Mutating `TransactionTypes` or `LedgerEntryTypes` in place leaves those indexes stale. A copied `Definitions` value falls back to scanning. Load a separate complete document and use `binarycodec.NewCodec` for custom definitions. Other lookups still read their maps directly.

### Decoder signatures

```go title="Before (v0.3.1)"
type vector struct{ codec.Vector256 }

func (v *vector) ToJSON(p interfaces.BinaryParser, opts ...int) (any, error) {
	return v.Vector256.ToJSON(p, opts...)
}

var _ codec.SerializedType = (*vector)(nil)

func decodeBlob(b *codec.Blob, p interfaces.BinaryParser, n int) (any, error) {
	return b.ToJSON(p, n)
}
func paymentCode() ([]byte, error) { return (&codec.UInt16{}).FromJSON("Payment") }
```

```go title="After (v0.4.0)"
type vector struct{ codec.Vector256 }

func (v *vector) ToJSON(p interfaces.BinaryParser, ctx codec.DecodeContext) (any, error) {
	return v.Vector256.ToJSON(p, ctx)
}

var _ codec.SerializedType = (*vector)(nil)

func decodeBlob(b *codec.Blob, p interfaces.BinaryParser, n int) (any, error) {
	return b.ToJSON(p, codec.DecodeContext{Length: &n})
}
func paymentCode() ([]byte, error) {
	_, code, err := definitions.Get().ResolveTransactionType("Payment")
	if err != nil {
		return nil, err
	}
	return (&codec.UInt16{}).FromJSON(code)
}
```

Change custom `SerializedType.ToJSON` implementations and method values to accept `codec.DecodeContext` instead of `...int`. This includes the promoted methods on `Hash160`, `Hash192` and `Hash256`. Use an empty context for a root object or fixed-width value. For `UInt64`, replace `u.ToJSON(p, 10)` with `u.ToJSON(p, codec.DecodeContext{FieldName: "MPTAmount"})` when the field requires decimal text. Omitting `FieldName` gives hexadecimal for that type. `Currency.ToJSON` reads 20 bytes and ignores `Length`. `Vector256.ToJSON` returns `codec.ErrNoLengthPrefix` when length is nil. A pointer to zero means the prefix was present with length zero. Replace `currency.ToJSON(p, 20)` with `currency.ToJSON(p, codec.DecodeContext{})`. Retire checks for `codec.ErrMissingCurrencyLengthOption`.

### Strict binary codec encoding and decoding

`Encode`, `EncodeBytes`, `EncodeForSigning`, `EncodeForSigningBytes`, `EncodeForSigningCounterparty`, `EncodeForSigningSponsor`, `EncodeForMultisigning`, `EncodeForMultisigningCounterparty` and `EncodeForMultisigningSponsor` reject unknown fields at the top level and in nested `STObject` and `STArray` values. In v0.3.1, top-level unknown fields were silently dropped. `STObject.FromJSON` already rejected them. Signing helpers also check skipped non-signing containers supplied as maps or slices. Remove known RPC envelope fields such as `date`, `ledger_index`, `inLedger`, `validated`, `meta`, `metaData`, `ctid` and `owner_funds` and keep application metadata separate. Do not remove an unknown field until you know its meaning. Hash helpers such as `hash.TxSigning` strip known RPC response fields on a private copy.

```go title="Before (v0.3.1)"
func encodeTransaction(tx map[string]any) (string, error) {
	return binarycodec.Encode(tx) // An unknown top-level field was dropped.
}
```

```go title="After (v0.4.0)"
func encodeTransaction(tx map[string]any) (string, error) {
	clean := maps.Clone(tx)
	delete(clean, "validated") // Known RPC envelope field, not transaction data.
	return binarycodec.Encode(clean)
}
```

The copy above is shallow. Check nested objects separately. See the [binary codec guide](/docs/binary-codec). `Decode`, `DecodeBytes` and `STObject.ToJSON` reject duplicate fields, top-level object or array end markers, an object end marker used as an array element, and a nested object or array that ends before its end marker. Direct calls to `STArray.ToJSON` always require `ArrayEndMarker`. This is deliberately stricter than `xrpld`, which requires it only for nested arrays. Match `codec.ErrDuplicateField`, `codec.ErrUnexpectedEndMarker` and `codec.ErrMissingEndMarker` with `errors.Is`. Encoding and decoding reject nesting beyond 10 levels. Keep the original archived blobs. Never edit signed bytes to make a decoder accept them.

A decoder for stored data can separate structural errors from other failures and stop before using the result.

```go title="Before (v0.3.1)"
func readBlob(blob string) (map[string]any, error) { return binarycodec.Decode(blob) }
```

```go title="After (v0.4.0)"
func readBlob(blob string) (map[string]any, error) {
	obj, err := binarycodec.Decode(blob)
	if errors.Is(err, codec.ErrDuplicateField) || errors.Is(err, codec.ErrUnexpectedEndMarker) || errors.Is(err, codec.ErrMissingEndMarker) {
		return nil, fmt.Errorf("invalid stored object: %w", err)
	}
	return obj, err
}
```

### UInt8 string encoding

Only `TransactionResult` supports string enum names for `UInt8`. Other fields return `codec.ErrInvalidUInt8Type`. For `UInt16` enums choose `ResolveTransactionType` or `ResolveLedgerEntryType`. A negative sentinel such as `"Invalid"` used to resolve to `-1`. Now check for `*definitions.NotFoundError` or `*definitions.NotFoundErrorInt` in the forward and reverse lookups.

| Input | v0.3.1 | v0.4.0 action |
| --- | --- | --- |
| `"TransactionType": "Invalid"` or an unknown numeric code | Sentinel or unknown values could pass lookup | Use a known name or code in the transaction table. Ledger entry types use their own table. |
| `"TickSize": "tesSUCCESS"` | A result name could reach UInt8 enum handling | Supply the intended numeric tick size, for example `"TickSize":5`. |
| `UInt16.FromJSON("Payment")` | Accepted enum names | Resolve with `definitions.Get().ResolveTransactionType("Payment")`, or pass the name to `Encode`. Direct `UInt16` accepts numbers from 0 to 65535. |
| Issued currency `0x` plus 40 hex digits | Accepted legacy prefix | Remove the prefix only after confirming the intended 160-bit currency. |
| Issued currency `0000000000000000000000000000000000000000` | Could be encoded as issued currency | Use native XRP where intended. This value is not an issued currency. |
| `Hash128.ToJSON` for a cleared `EmailHash` (16 zero bytes) | Decoded as 32 zero hex digits | Decodes as `""`. Both `""` and 32 zeros encode as 16 zero bytes. |

`codec.EncodeIssuedCurrencyCode`, `Currency.FromJSON` and `PathSet` require three permitted ASCII characters or 40 hex digits. A 42-character prefixed code now produces `*codec.InvalidCodeError` wrapping `codec.ErrInvalidCurrency`. Never strip `0x` from a three-character code or the first byte of a 40-character string. `Currency.FromJSON` also rejects the reserved ISO-encoded XRP value `0000000000000000000000005852500000000000`. Currency decoding preserves case and nonstandard 160-bit values. Compare actual currency IDs when reconciling old fixtures. `PathSet` now rejects malformed paths and invalid MPT combinations. Decoding also rejects missing terminators and invalid hop bits.

#### Currency paths and cleared hashes

Only the old issued amount and path encoders accepted the legacy `0x` prefix. Direct `Currency.FromJSON` already rejected it. Here the application has confirmed the USD currency ID and expects identical path bytes. Check that `EmailHash` is present before testing for a cleared value.

```go title="Before (v0.3.1)"
func currencyPath() ([]byte, error) {
	currency := "0x0000000000000000000000005553440000000000"
	return (codec.PathSet{}).FromJSON([]any{[]any{map[string]any{"currency": currency}}})
}
func clearedEmailHash(tx transaction.FlatTransaction) bool {
	return tx["EmailHash"] == "00000000000000000000000000000000"
}
```

```go title="After (v0.4.0)"
func currencyPath() ([]byte, error) {
	currency := "0000000000000000000000005553440000000000"
	return (codec.PathSet{}).FromJSON([]any{[]any{map[string]any{"currency": currency}}})
}
func clearedEmailHash(tx transaction.FlatTransaction) bool {
	value, ok := tx["EmailHash"].(string)
	return ok && (value == "" || value == "00000000000000000000000000000000")
}
```

The new hash check accepts both versions of saved decoded JSON. A missing `EmailHash` still returns false.

Use hex strings for blobs. Use exact decimal strings for amounts. An empty `Vector256` now decodes to an array that can be encoded again. `codec.Number` rejects malformed decimal grammar and values that cannot be represented without rounding. For example, replace `".5"` with `"0.5"` and `"01"` with `"1"` only when those meanings are intended. `Number` enforces exponent bounds and detects underflow.

### Payment channel claims

`EncodeForSigningClaim` accepts `Amount` as a base-10 ASCII string from `"0"` through `"18446744073709551615"`. It now encodes the full unsigned 64-bit value. Non-strings, negative values and overflow return `binarycodec.ErrInvalidSigningClaimAmount`. Compare old stored claim payloads at and above `72057594037927936` before reuse because their old bytes were incorrect.

For `"72057594037927936"` the last eight bytes changed from `4100000000000000` to `0100000000000000`. `wallet.AuthorizeChannel` has the lower native cap of `100000000000000000` drops. Match `wallet.ErrInvalidPaymentChannelClaimAmount` for amounts outside that range. XChain data requires the separate [removal guidance](#xchainbridge-removal).

## Wallet constructors and signing signatures

`FromMnemonic` now takes options and returns a value. Pass `nil` for the default path `m/44'/144'/0'/0/0`. Take the address of the result where an API requires `*wallet.Wallet`, such as `FundWallet` or `SubmitOptions.Wallet`.

```go title="Before (v0.3.1)"
func mnemonicWallet(words string) (*wallet.Wallet, error) {
	return wallet.FromMnemonic(words)
}
```

```go title="After (v0.4.0)"
func mnemonicWallet(words string, expected types.Address) (*wallet.Wallet, error) {
	w, err := wallet.FromMnemonic(words, nil)
	if err != nil {
		return nil, err
	}
	if w.ClassicAddress != expected {
		return nil, errors.New("wallet address mismatch")
	}
	return &w, nil
}
```

`FromSeed`, `FromEntropy`, `FromMnemonic`, `FromSecretNumbers` and `FromSecretNumberBlocks` validate a `MasterAddress` override. Invalid addresses return `wallet.ErrInvalidMasterAddress` and wrap `addresscodec.ErrInvalidAddressFormat`. Tagged X-addresses wrap `wallet.ErrAddressHasTag`. The zero account returns `wallet.ErrMasterAddressZero`, which also matches `wallet.ErrInvalidMasterAddress` and `transaction.ErrZeroAccountID`. Use `errors.Is` to match these errors. Never remove an override on failure. That can select another account.

```go title="Before (v0.3.1)"
func forMaster(seed, master string) (wallet.Wallet, error) { return wallet.FromSeed(seed, master) }
```

```go title="After (v0.4.0)"
func forMaster(seed, master string) (wallet.Wallet, error) {
	w, err := wallet.FromSeed(seed, master)
	if errors.Is(err, wallet.ErrInvalidMasterAddress) {
		return wallet.Wallet{}, fmt.Errorf("check the configured master account: %w", err)
	}
	return w, err
}
```

`Wallet.Sign` and `Wallet.Multisign` now accept `transaction.FlatTransaction`. Update interfaces, function types and mocks that name the old parameter type. An ordinary `map[string]any` remains assignable. Convert a different named map type explicitly.

```go title="Before (v0.3.1)"
type signer interface {
	Sign(map[string]any) (string, string, error)
	Multisign(map[string]any) (string, string, error)
}
type testSigner struct{}

func (testSigner) Sign(map[string]any) (string, string, error)      { return "", "", nil }
func (testSigner) Multisign(map[string]any) (string, string, error) { return "", "", nil }

type appTransaction map[string]any

func signApp(s signer, tx appTransaction) (string, string, error) {
	return s.Sign(map[string]any(tx))
}

var _ signer = (*wallet.Wallet)(nil)
var _ signer = testSigner{}
```

```go title="After (v0.4.0)"
type signer interface {
	Sign(transaction.FlatTransaction) (string, string, error)
	Multisign(transaction.FlatTransaction) (string, string, error)
}
type testSigner struct{}

func (testSigner) Sign(transaction.FlatTransaction) (string, string, error)      { return "", "", nil }
func (testSigner) Multisign(transaction.FlatTransaction) (string, string, error) { return "", "", nil }

type appTransaction map[string]any

func signApp(s signer, tx appTransaction) (string, string, error) {
	return s.Sign(transaction.FlatTransaction(tx))
}

var _ signer = (*wallet.Wallet)(nil)
var _ signer = testSigner{}
```

For `Payment` (including numeric type `0`), `{"DeliverMax":"10"}` now signs as `{"Amount":"10"}` on a private copy. If both fields are present and disagree, resolve the conflict at the source. Check `ErrAmountAndDeliverMaxMustBeIdentical`. A non-Payment transaction with `DeliverMax` fails.

Signing rejects unknown fields instead of silently dropping them. Remove RPC response fields and correct unknown transaction fields before signing. See [strict binary codec encoding and decoding](#strict-binary-codec-encoding-and-decoding). Key handling also rejects malformed or unsupported keys, invalid secp256k1 private scalars and invalid curve points. Verification rejects high-S secp256k1 signatures and weak Ed25519 public keys. Review error handling for stored keys and signatures.

For **all** multisigned transactions, check top-level `Signers` before hashing or submitting. Supply 1–32 unique, nonzero classic accounts in strictly increasing decoded AccountID byte order. Do not sort the address strings. Each signer needs the expected fields only. An invalid list can return `hash.ErrInvalidSignedTransaction` from `hash.SignTx` or `hash.SignTxBlob`. Apply the same order to standalone `LoanSet.CounterpartySignature.Signers`. The client check does not cover nested sponsor or Batch signer lists.

### Wallet mnemonics

Compare the derived address with a trusted record of the funded address before signing. Keep the exact original mnemonic bytes private. `FromMnemonic` now normalizes Unicode with NFKD before validation and derivation. Compatibility spaces such as non-breaking spaces become ASCII spaces. Tabs, newlines, repeated spaces and surrounding spaces return `wallet.ErrNonCanonicalMnemonic`, which wraps `bip39.ErrInvalidMnemonic`.

The BIP32 dependency now pads intermediate hardened private keys to 32 bytes. Versions v0.1.13 through v0.3.1 could omit a leading zero byte before another hardened derivation. On the default path the affected steps are `m/44'` and `m/44'/144'`. This affects about 0.78% of mnemonics. These two changes can select a different address even when the words look identical.

For normal use, call the [checked constructor](#wallet-constructors-and-signing-signatures) with the original input and a trusted expected address. Stop on a mismatch or a whitespace error. Never trim or rejoin the original words to recover an existing account.

If the address differs or the original whitespace is rejected, use the separate recovery path below only for an account created with v0.1.13 through v0.3.1. Supply the funded classic address from an independent record. Never derive the expected value from the input under test.

```go title="Before (v0.3.1)"
func recoverWallet(original string) (*wallet.Wallet, error) {
	return wallet.FromMnemonic(original)
}
```

```go title="After (v0.4.0)"
func recoverWallet(original string, expected types.Address) (*wallet.Wallet, error) {
	w, err := wallet.FromMnemonicLegacy(original)
	if err != nil {
		return nil, err
	}
	if w.ClassicAddress != expected {
		return nil, errors.New("recovered wallet address mismatch")
	}
	return &w, nil
}
```

`FromMnemonicLegacy` uses the original bytes for PBKDF2 and reproduces the old BIP32 derivation. Test a doubled space and a trailing newline with public fixtures. The normal constructor must reject those inputs. Recovery must match the corresponding old address or fail. Only use `strings.Join(strings.Fields(original), " ")` to derive a deliberately new address. Keep the original unchanged.

After testing with non-production funds, use the recovered wallet to transfer funds to the new address, or use `AccountDelete` if its ledger requirements permit. Alternatively, use `SetRegularKey` signed by the recovered wallet to authorize the new wallet on the old account. Check the validated result before discarding recovery material. `FromMnemonicLegacy` is deprecated. It remains through v0.4.x and may be removed in v0.5.0 or later.

#### Wallets created with v0.1.0 through v0.1.12

For these wallets, `FromMnemonicLegacy` may not reproduce the address. If it does not match, use a separate program pinned to `github.com/Peersyst/xrpl-go/xrpl/wallet@v0.1.12`. Call its `FromMnemonic` with the exact original bytes and confirm the funded address before signing. Use a separate module so the newer BIP32 dependency cannot change the old derivation.

```bash
mkdir mnemonic-recovery &&
  cd mnemonic-recovery &&
  go mod init mnemonic-recovery &&
  go get github.com/Peersyst/xrpl-go/xrpl/wallet@v0.1.12
```

### Offline re-signing

`Sign` and `Multisign` return `wallet.ErrTransactionAlreadySigned` for a non-empty `TxnSignature` or non-nil `Signers`, including an empty non-nil slice. Empty or nil `TxnSignature` and nil `Signers`, including typed nil slices, are removed from the signing copy. Start from the unsigned transaction when possible. If the previous transaction might have been submitted, check its status before creating a replacement.

The following example changes the fee on an ordinary payment decoded from a locally signed blob. The fee is a decimal string in drops. RPC response maps can contain envelope fields that the codec rejects.

```go title="Before (v0.3.1)"
func resignPayment(w *wallet.Wallet, previousBlob, fee string) (string, string, error) {
	tx, err := binarycodec.Decode(previousBlob)
	if err != nil {
		return "", "", err
	}
	tx["Fee"] = fee
	return w.Sign(tx)
}
```

```go title="After (v0.4.0)"
func resignPayment(w *wallet.Wallet, previousBlob, fee string) (string, string, error) {
	tx, err := binarycodec.Decode(previousBlob)
	if err != nil {
		return "", "", err
	}
	if tx["TransactionType"] != "Payment" || tx["Signers"] != nil || tx["SponsorSignature"] != nil {
		return "", "", errors.New("expected an ordinary single-signed Payment")
	}
	delete(tx, "TxnSignature")
	tx["Fee"] = fee
	return w.Sign(tx)
}
```

For a multisigned payment, start again with the unsigned payment and collect all required signatures. Regenerate every other signature that depends on the changed fields. Review the signing order for the transaction type before you submit it.

### Signing wallet check

`Wallet.Sign` now requires `Account` even when you set `Delegate`. A missing `Account` returns `transaction.ErrInvalidAccount`. If both addresses identify the same account, including a classic address and its X-address, signing returns `transaction.ErrDelegateAccountConflict`.

`Wallet.Sign` requires `Account`. Omit `Delegate` when signing for `Account`. A null, empty or non-string `Delegate` returns `transaction.ErrInvalidDelegate`.

If you construct a wallet manually, set `ClassicAddress` as well as `PublicKey` and `PrivateKey`. A missing or malformed address fails to decode. As a client-side safeguard, `ClassicAddress` must match `Delegate` when present or `Account` otherwise. A mismatch now returns `wallet.ErrSignerAccountMismatch` before signing. This check is local. `xrpld` can authorize either the master key or a regular key. `Wallet.Multisign` is unchanged.

If you sign with a regular key, create the wallet with the account's address as `masterAddress`:

```go
regularKey, err := wallet.FromSeed(regularKeySeed, accountAddress)
```

## Batch RawTransactions

Move `RawTransaction` from `xrpl/transaction/types` to `xrpl/transaction`. Change the slice and each element. The inner value now implements `transaction.FlattenableTx`. For modeled transactions, keep the concrete pointer so `Batch.Validate` can call its own validator.

```go title="Before (v0.3.1)"
func payments(sender, receiver types.Address) *transaction.Batch {
	p := transaction.Payment{
		BaseTx: transaction.BaseTx{Account: sender, TransactionType: transaction.PaymentTx, Flags: types.TfInnerBatchTxn},
		Amount: types.XRPCurrencyAmount(1_000_000), Destination: receiver,
	}
	q := p
	q.Amount = types.XRPCurrencyAmount(2_000_000)
	return &transaction.Batch{
		BaseTx:          transaction.BaseTx{Account: sender, TransactionType: transaction.BatchTx, Flags: transaction.TfAllOrNothing},
		RawTransactions: []types.RawTransaction{{RawTransaction: p.Flatten()}, {RawTransaction: q.Flatten()}},
	}
}
func wrap(m map[string]any) types.RawTransaction { return types.RawTransaction{RawTransaction: m} }
```

```go title="After (v0.4.0)"
func payments(sender, receiver types.Address) *transaction.Batch {
	p := transaction.Payment{
		BaseTx: transaction.BaseTx{Account: sender, TransactionType: transaction.PaymentTx, Flags: types.TfInnerBatchTxn},
		Amount: types.XRPCurrencyAmount(1_000_000), Destination: receiver,
	}
	q := p
	q.Amount = types.XRPCurrencyAmount(2_000_000)
	return &transaction.Batch{
		BaseTx:          transaction.BaseTx{Account: sender, TransactionType: transaction.BatchTx, Flags: transaction.TfAllOrNothing},
		RawTransactions: []transaction.RawTransaction{{RawTransaction: &p}, {RawTransaction: &q}},
	}
}
func wrap(m map[string]any) transaction.RawTransaction {
	return transaction.RawTransaction{RawTransaction: transaction.FlatTransaction(m)}
}
```

Set `BaseTx.TransactionType` to match each concrete type or expect `transaction.ErrInvalidTransactionType`. Use `wrap` only for existing flat or unmodeled data. Flat transactions check the recognized type (name or numeric code), nonzero account, Batch envelope and sponsorship. They skip type-specific checks. A JSON round trip restores a `FlatTransaction` even when the original was concrete. Validate concrete transactions before serialization.

### Batch transactions

Run `batch.Validate()` before signing. RPC and WebSocket `Autofill` and unsigned `SubmitTx` now check the envelope before network requests.

- Supply 2 to 8 inner transactions with a recognized non-Batch type, `TfInnerBatchTxn`, an absent or `"0"` fee and an explicit `"SigningPubKey":""`. `BaseTx.Flatten` now emits `"Fee":"0"` for a zero-fee inner transaction. `DeliverMax` normalizes to `Amount` on payments.
- Leave out `TxnSignature`, `Signers` and inner counterparty signatures. An inner `LoanSet` needs `Counterparty`. For a co-signed inner transaction use the supported `SponsorSignature` placeholder. Do not insert completed nested sponsor signatures. Calling `Wallet.Sign` or `Multisign` on an inner transaction alone returns `wallet.ErrInvalidSignedTransaction`.
- An inner `LastLedgerSequence` may be absent or a whole number in the uint32 range. Autofill preserves it and leaves an absent one unset. An invalid value wraps `types.ErrBatchInnerTransactionInvalid` with the inner index. The same error covers other invalid fields.

The outer account signs the completed Batch. The next pair assumes all other required Batch signers have been collected on the exact autofilled payload.

```go title="Before (v0.3.1)"
func innerError(err error) bool {
	return errors.Is(err, rpc.ErrLastLedgerSequenceFieldMustBeAbsent) ||
		errors.Is(err, websocket.ErrLastLedgerSequenceFieldMustBeAbsent)
}
func finishBatch(outer wallet.Wallet, tx transaction.FlatTransaction) (string, string, error) {
	if err := wallet.SignMultiBatch(outer, &tx, nil); err != nil {
		return "", "", err
	}
	return outer.Sign(tx)
}
```

```go title="After (v0.4.0)"
func innerError(err error) bool { return errors.Is(err, types.ErrBatchInnerTransactionInvalid) }
func finishBatch(outer wallet.Wallet, tx transaction.FlatTransaction) (string, string, error) {
	return outer.Sign(tx)
}
```

`SignMultiBatch` now returns `transaction.ErrInvalidDelegate` for a null, empty or non-string `Delegate` in an inner transaction. Earlier versions fell back to `Account` for non-string values. Omit `Delegate` to use `Account`.

`SignMultiBatch` rejects the submitter as a Batch signer for any inner `Account`, `Delegate`, `Counterparty` or `Sponsor` role. Match `wallet.ErrBatchOuterAccountSigner` before the broader `wallet.ErrBatchAccountNotFound`. Other accounts still sign with `SignMultiBatch`. Check for nil transactions, missing flags, invalid sponsorship and tagged or zero signer accounts.

`Batch.Flatten` builds a new outer map but can share inner maps. `Autofill` deep-copies inner maps. Build every `CombineBatchSigners` fragment from the same **autofilled** values, including sequences. A ticket on the outer account no longer consumes its normal sequence. Recheck fee estimates with existing Batch signers. The combiner compares decoded account IDs, filters the submitter and duplicates, and verifies other signatures. Handle `ErrInvalidBatchSignature`, `ErrBatchMultisignSelf` and `ErrIncompatibleBatchSigners` (mixed single and multisigned fragments for one account). See [Build a Batch](/docs/xrpl/transaction#build-a-batch).

### Pseudo-transaction submission guard

`EnableAmendment`, `SetFee` and `UNLModify` (codes `100`, `101` and `102`) come from consensus. Continue decoding and hashing historical entries. Exclude them from submission and autofill queues, including inside a Batch. Previously an unsponsored inner entry could pass validation. For a sponsored one, the old error depended on how the type was encoded.

```go title="Before (v0.3.1)"
func invalidInnerType(err error) bool {
	return errors.Is(err, transaction.ErrPseudoTransactionSponsorship)
}
```

```go title="After (v0.4.0)"
func invalidInnerType(err error) bool { return errors.Is(err, types.ErrBatchPseudoTransaction) }
func cannotSubmit(err error) bool {
	return errors.Is(err, rpc.ErrPseudoTransactionNotSubmittable) ||
		errors.Is(err, websocket.ErrPseudoTransactionNotSubmittable)
}
```

`Batch.Validate` and `RawTransaction.Validate` return an error matching both `types.ErrBatchPseudoTransaction` and `types.ErrBatchInnerTransactionInvalid`. The client guard applies to `SubmitTx`, `SubmitTxAndWait`, `SubmitTxBlob`, `SubmitTxBlobAndWait`, `SubmitMultisigned`, `Autofill` and `AutofillMultisigned`.

## Transaction validation errors

Match wrapped errors with `errors.Is` and typed errors with `errors.As`. Text and prefixes can change. Run the concrete transaction's `Validate` before flattening and handle both return values. An accepted transaction still needs ledger validation.

```go title="Before (v0.3.1)"
func badProvider(err error) bool {
	var length transaction.ErrOracleProviderLength
	return errors.As(err, &length)
}
func badHolder(err error) bool            { return errors.Is(err, transaction.ErrInvalidAccount) }
func badCounterparty(err error) bool      { return errors.Is(err, transaction.ErrInvalidAccount) }
func badAuthAccount(err error) bool       { return errors.Is(err, transaction.ErrInvalidAccount) }
func badSigner(err error) bool            { return errors.Is(err, transaction.ErrInvalidAccount) }
func oracleUpdate() transaction.OracleSet { return transaction.OracleSet{Provider: "ACME"} }
```

```go title="After (v0.4.0)"
func badProvider(err error) bool { return errors.Is(err, transaction.ErrOracleProviderInvalid) }
func badHolder(err error) bool   { return errors.Is(err, transaction.ErrInvalidHolder) }
func badCounterparty(err error) bool {
	return errors.Is(err, transaction.ErrLoanSetCounterpartyInvalid)
}
func badAuthAccount(err error) bool { return errors.Is(err, transaction.ErrAMMInvalidAuthAccount) }
func badSigner(err error) bool      { return errors.Is(err, transaction.ErrInvalidSignerAccount) }
func oracleUpdate(unixSeconds uint32) transaction.OracleSet {
	return transaction.OracleSet{Provider: "41434D45", LastUpdateTime: unixSeconds}
}
```

The examples show only the affected fields. If the application displayed `ErrOracleProviderLength.Length` or `Limit`, validate hex first and compute its decoded byte length separately. Use the actual observation time in Unix seconds, at least `946684800`. For an offline fixture, `oracleUpdate(1700000000)` sets the timestamp and provider. Zero now returns `ErrOracleLastUpdateTimeInvalid`. Supply whole-byte hex. The limits in **decoded bytes** are 256 for `Provider` and `URI`, and 16 for `AssetClass`. Handle `ErrOracleURIInvalid` and `ErrOracleAssetClassInvalid` separately.

Keep `transaction.ErrInvalidAccount` for `BaseTx.Account`. Replace checks for it on these other fields.

| Field | Before | After, in `transaction` |
| --- | --- | --- |
| `LoanSet.Counterparty` | `ErrInvalidAccount` | `ErrLoanSetCounterpartyInvalid` |
| `MPTokenAuthorize.Holder`, `MPTokenIssuanceSet.Holder` | `ErrInvalidAccount` | `ErrInvalidHolder` |
| `AMMBid.AuthAccounts[i].AuthAccount.Account` | `ErrInvalidAccount` | `ErrAMMInvalidAuthAccount` |
| `SignerListSet.SignerEntries[i].SignerEntry.Account` | `ErrInvalidAccount` | `ErrInvalidSignerAccount` |

### Inputs that now fail validation

These are field fragments. For example, an application that stores a domain and a DID payload as raw bytes must encode them once. Do not encode hex strings twice.

```go title="Before (v0.3.1)"
func accountDomain(raw []byte) transaction.AccountSet {
	if raw == nil {
		return transaction.AccountSet{}
	}
	value := string(raw)
	return transaction.AccountSet{Domain: &value}
}
func didPayload(raw []byte) transaction.DIDSet { return transaction.DIDSet{Data: string(raw)} }
```

```go title="After (v0.4.0)"
func accountDomain(raw []byte) transaction.AccountSet {
	if raw == nil {
		return transaction.AccountSet{}
	}
	return transaction.AccountSet{Domain: new(hex.EncodeToString(raw))}
}
func didPayload(raw []byte) transaction.DIDSet {
	return transaction.DIDSet{Data: hex.EncodeToString(raw)}
}
```

In this example nil means the domain was not supplied. Pass a non-nil empty slice only to clear the domain. Use the real values from the application. Do not repair a malformed ID by padding, truncating or generating a substitute. Keep rejecting invalid data at the application boundary.

| Field | Before, input to review | After |
| --- | --- | --- |
| `AccountSet.Domain`, `DIDSet.Data`, `DIDDocument` and `URI` | Text such as `"abc"` | For the three ASCII bytes use `"616263"`. Require even hex and at most 256 bytes |
| `AccountSet.EmailHash` | Short nonempty hex such as `"AB"` | Use a 32-hex hash. Empty can mean clear |
| `AccountSet.MessageKey` | Uncompressed public key | Use a 33-byte public key starting with `02`, `03` or `ED`. Empty can mean clear |
| `Payment.InvoiceID`, `CheckCreate.InvoiceID` | `"order-17"` | A real 64-hex invoice ID, or omit if absent |
| `CredentialType` in `CredentialCreate`, `CredentialAccept`, `CredentialDelete`, `DepositPreauth` and `PermissionedDomainSet` | Odd hex `"ABC"` | Encode the original bytes. For bytes `AB 0C` use `"AB0C"`. Require 1–64 bytes |
| `DepositPreauth` and `PermissionedDomainSet` lists | Same issuer with `"AB"` and `"ab"` | One entry per decoded account and credential byte pair. Use nonzero, untagged issuers. Maximum 8 and 10 entries respectively |
| `PermissionedDomainSet.DomainID` and `PermissionedDomainDelete.DomainID` | `strings.Repeat("0",64)` | Omit for creation. For update or deletion supply the existing nonzero 64-hex ID |
| `AMMDeposit.LPTokenOut` and `AMMWithdraw.LPTokenIn` | Incomplete issued amount or `Value:"0"` | A positive issued amount with currency and issuer. Omit unused amounts. Withdrawal flags `TfLPToken` and `TfOneAssetLPToken` require `LPTokenIn` |
| `AMMDeposit.TradingFee` | `1001` or a nonzero fee without `TfTwoAssetIfEmpty` | Require at most `1000`. Set a nonzero fee only for that mode |
| `IsMPTCurrency` | `MPTIssuanceID:"1234"` | Require 48 hex characters. Values and non-nil pointers work. A typed nil fails |
| Native asset and AMM pairs | `Currency:"xrp"`, or `Currency:"XRP", Issuer:" "` | For native use `Currency:"XRP"` alone or 40 zero hex digits. Case variants are issued. The two sides must differ |
| `DelegateSet` | `PermissionValue:"Invalid"` or a retired name | Resolve a supported delegatable permission. Remove unsupported choices from the UI. Do not substitute broader permissions |

`DelegateSet.Validate` returns `ErrDelegateSetNonDelegatableTransaction` for `ConfidentialMPTHolderKeyUpdate`, `TransactionProposalCancel` and `TransactionProposalCreate`. For unknown or retired names such as `XChainCommit`, use `errors.Is(err, transaction.ErrDelegateSetInvalidPermissionValue)`. Duplicate permissions and invalid path steps can now include an index in the error.

```go title="Before (v0.3.1)"
func recognized(tx transaction.FlatTransaction) bool { return tx.TxType() != "" }
```

```go title="After (v0.4.0)"
func recognized(tx transaction.FlatTransaction) bool { return tx.RequireTransactionType() == nil }
```

For example, `transaction.FlatTransaction{"TransactionType":0}.TxType()` now yields `transaction.PaymentTx`. `"Invalid"` or an unknown type now yields `""`. `RequireTransactionType` and autofill return `ErrTransactionTypeMissing`. Sponsor parsing returns `ErrInvalidTransactionType`. Check the original selector when diagnosing an error.

For an MPT, keep the full issuance ID from the source record. Here `id` must be 48 hex characters. Test the validator with a short ID, a valid ID and a typed nil pointer. Use the same nil check before calling methods on any pointer held in an amount interface.

```go title="Before (v0.3.1)"
func mpt(id string) types.MPTCurrencyAmount {
	return types.MPTCurrencyAmount{MPTIssuanceID: id, Value: "1"}
}
```

```go title="After (v0.4.0)"
func mpt(id string) (types.MPTCurrencyAmount, error) {
	amount := types.MPTCurrencyAmount{MPTIssuanceID: id, Value: "1"}
	if ok, err := transaction.IsMPTCurrency(&amount); !ok {
		return types.MPTCurrencyAmount{}, err
	}
	return amount, nil
}
```

#### Permissioned domains and credentials

These examples assume a new domain and raw credential bytes. Omit the old zero placeholder **only for creation**. For updates and deletions, reject a missing or invalid ID. Keep the existing credentials and check the whole list before flattening. Do not silently drop duplicates or truncate a list.

```go title="Before (v0.3.1)"
func createDomain(account types.Address, list types.AuthorizeCredentialList) transaction.PermissionedDomainSet {
	return transaction.PermissionedDomainSet{
		BaseTx:              transaction.BaseTx{Account: account, TransactionType: transaction.PermissionedDomainSetTx},
		DomainID:            "0000000000000000000000000000000000000000000000000000000000000000",
		AcceptedCredentials: list,
	}
}
func deleteDomain(account types.Address, id string) transaction.PermissionedDomainDelete {
	return transaction.PermissionedDomainDelete{
		BaseTx:   transaction.BaseTx{Account: account, TransactionType: transaction.PermissionedDomainDeleteTx},
		DomainID: id,
	}
}
func credentialType(raw []byte) types.CredentialType { return types.CredentialType(raw) }
func authorizeList(tx *transaction.DepositPreauth) transaction.FlatTransaction {
	return tx.Flatten()
}
```

```go title="After (v0.4.0)"
func createDomain(account types.Address, list types.AuthorizeCredentialList) (transaction.PermissionedDomainSet, error) {
	tx := transaction.PermissionedDomainSet{
		BaseTx:              transaction.BaseTx{Account: account, TransactionType: transaction.PermissionedDomainSetTx},
		AcceptedCredentials: list,
	}
	if ok, err := tx.Validate(); !ok {
		return tx, err
	}
	return tx, nil
}
func deleteDomain(account types.Address, id string) (transaction.PermissionedDomainDelete, error) {
	tx := transaction.PermissionedDomainDelete{
		BaseTx:   transaction.BaseTx{Account: account, TransactionType: transaction.PermissionedDomainDeleteTx},
		DomainID: id,
	}
	if ok, err := tx.Validate(); !ok {
		return tx, err
	}
	return tx, nil
}
func credentialType(raw []byte) (types.CredentialType, error) {
	value := types.CredentialType(hex.EncodeToString(raw))
	if !value.IsValid() {
		return "", types.ErrInvalidCredentialType
	}
	return value, nil
}
func authorizeList(tx *transaction.DepositPreauth) (transaction.FlatTransaction, error) {
	if ok, err := tx.Validate(); !ok {
		return nil, err
	}
	return tx.Flatten(), nil
}
```

For the three original ASCII bytes `ABC`, expect `414243`. If the application stores hex already, call `IsValid` on that value directly. Reject odd hex. Pass the original issuer and all entries to the list validator. Supply the other transaction fields before calling `Validate`.

#### AMM deposits and withdrawals

These fragments assume a deposit for a specific LP token amount and a separate withdrawal of the account's entire position. Use the actual pool's LP currency and issuer and the intended positive quantity. A configured fee for an empty pool does not apply to this deposit mode. If a nonzero fee is intentional, check the mode with the caller.

```go title="Before (v0.3.1)"
func depositLP(value string, fee uint16) transaction.AMMDeposit {
	return transaction.AMMDeposit{
		BaseTx:     transaction.BaseTx{TransactionType: transaction.AMMDepositTx, Flags: transaction.TfLPToken},
		LPTokenOut: types.IssuedCurrencyAmount{Value: value},
		TradingFee: fee,
	}
}
func withdrawAll(currency string, issuer types.Address) transaction.AMMWithdraw {
	return transaction.AMMWithdraw{
		BaseTx:    transaction.BaseTx{TransactionType: transaction.AMMWithdrawTx, Flags: transaction.TfWithdrawAll},
		LPTokenIn: types.IssuedCurrencyAmount{Currency: currency, Issuer: issuer, Value: "0"},
	}
}
```

```go title="After (v0.4.0)"
func depositLP(lp types.IssuedCurrencyAmount) transaction.AMMDeposit {
	return transaction.AMMDeposit{
		BaseTx:     transaction.BaseTx{TransactionType: transaction.AMMDepositTx, Flags: transaction.TfLPToken},
		LPTokenOut: lp,
	}
}
func withdrawAll() transaction.AMMWithdraw {
	return transaction.AMMWithdraw{BaseTx: transaction.BaseTx{TransactionType: transaction.AMMWithdrawTx, Flags: transaction.TfWithdrawAll}}
}
```

Set `Account`, `Asset` and `Asset2` before calling `Validate`. A withdrawal for a specific LP amount still needs `LPTokenIn`. Never change a partial withdrawal to a full withdrawal to bypass validation.

### Native amounts and payment channels

- Check `Fee`, channel amounts and balances against `100000000000000000` drops. For channel creation or funding, `Amount:0` must become a positive amount chosen by the caller. A channel creator cannot also be its destination. Use a 33-byte Ed25519 or compressed secp256k1 public key.
- For `PaymentChannelFund` and `PaymentChannelClaim` use a nonzero 64-hex `Channel`. Fund validation no longer checks `Expiration` against the local clock. Retire checks for `ErrInvalidExpiration`.
- For a claim replace conflicting `TfClose | TfRenew` with the one intended action. Reject unsupported flags. For a signed claim supply `Balance` and `PublicKey` with `Signature`. If `Amount` is supplied, require `Balance <= Amount`. Recheck [claim payloads](#payment-channel-claims).

### Lending, Vault, and `STNumber` runtime behavior

In `LoanSet`, `LoanBrokerSet`, `VaultCreate` and `VaultSet`, `nil` omits a field. Non-nil pointers, even to `""` or `0`, are emitted and validated. This can change the bytes you sign. The example preserves the old default for an omitted payment interval and leaves an unused data field out of a vault update.

```go title="Before (v0.3.1)"
func schedule() transaction.LoanSet {
	var interval types.PaymentInterval
	var grace types.GracePeriod
	return transaction.LoanSet{PaymentInterval: &interval, GracePeriod: &grace}
}
func vaultLimit(id types.Hash256, n types.XRPLNumber) transaction.VaultSet {
	var data types.Data
	return transaction.VaultSet{VaultID: id, Data: &data, AssetsMaximum: &n}
}
```

```go title="After (v0.4.0)"
func schedule() transaction.LoanSet { return transaction.LoanSet{} }
func vaultLimit(id types.Hash256, n types.XRPLNumber) transaction.VaultSet {
	return transaction.VaultSet{VaultID: id, AssetsMaximum: &n}
}
```

| Field | Before, input to review | After |
| --- | --- | --- |
| `LoanSet.PrincipalRequested` and `LoanOriginationFee` | `PrincipalRequested:"0"` or a fee greater than the principal | Require a positive principal and `0 <= LoanOriginationFee <= PrincipalRequested`. Handle `ErrLoanSetPrincipalRequestedNotPositive` and `ErrLoanSetLoanOriginationFeeOutOfRange` |
| `PaymentInterval`, `GracePeriod` and `PaymentTotal` | Pointer to zero for a default | Use nil for defaults. Both time defaults are 60 seconds. Require `60 <= GracePeriod <= PaymentInterval` and a positive supplied total |
| `LoanSet` interest rates and `OverpaymentFee`, broker rates | Pointer to zero previously omitted | Use nil to omit and a pointer only for an intentional value. Under `fixCleanup3_5_0` with `TfLoanOverpayment` require `OverpaymentInterestRate + OverpaymentFee < 100000` |
| `LoanSet` fees, `DebtMaximum`, `AssetsMaximum` | `""`, `".5"`, `"01"`, negative values | Omit unused fields. Use exact nonnegative `"0.5"` or `"1"` where intended. `DebtMaximum` cannot exceed `9223372036854775807` |
| Broker updates | Empty `LoanBrokerID` or resending creation rates | For creation use nil. For updates supply a valid ID and omit `ManagementFeeRate`, `CoverRateMinimum` and `CoverRateLiquidation`. Explicit empty `Data` clears broker metadata |
| `VaultCreate` and `VaultSet` | Empty `DomainID`, empty or odd-length `Data`, empty update | Supply actual changes and a nonzero vault ID on updates. To remove an existing domain use a 64-zero ID. Use whole-byte hex for `Data` and `MPTokenMetadata` |
| `VaultCreate` | Unsupported `WithdrawalPolicy` or an unrepresentable maximum | Use nil or `types.VaultStrategyFirstComeFirstServe` (`1`). Under `fixCleanup3_5_0` require a maximum representable in the vault asset |
| Broker cover and loan operations | Zero IDs, amounts or destinations | Check IDs and destination, require positive deposits, withdrawals and payments, and verify issuer, asset and broker on clawbacks. For an MPT clawback include `LoanBrokerID`. For an issued clawback without one, require a valid nonzero issuer distinct from `Account` |
| `LoanManage` and `LoanPay` | Combined action flags | Choose one action. Check `ErrLoanManageFlagsConflict` or `ErrLoanPayMutuallyExclusiveFlags`. Both wrap `ErrInvalidFlags` |

Explicit `""` fails for loan fee strings, `DebtMaximum`, broker IDs, vault limits, domain IDs, `VaultCreate.MPTokenMetadata` and vault data. `LoanSet.Data` still permits `""`. A `VaultSet` with no changes returns `ErrVaultSetEmptyUpdate`. The overpayment sum check returns `ErrLoanSetOverpaymentRateSumTooHigh`. These validators use `codec.ParseNumber` for `STNumber` fields. Check wrapped parse errors, exponent limits and exact representation. Trailing zeroes in a value such as `"9900000000000000000000"` can normalize losslessly in the Go codec even if a server refuses that raw JSON input. Do not round silently.

### LoanSet signing order

Previously a first-party signature alone could reach submission. Complete **both** signatures on the same standalone loan before submission. This example starts with an unsigned, validated and autofilled loan with no simulation placeholders. It returns a blob without submitting it.

```go title="Before (v0.3.1)"
func loanBlob(first wallet.Wallet, tx transaction.FlatTransaction) (string, error) {
	blob, _, err := first.Sign(tx)
	return blob, err
}
```

```go title="After (v0.4.0)"
func loanBlob(first, other wallet.Wallet, tx transaction.FlatTransaction) (string, error) {
	blob, _, err := first.Sign(tx)
	if err != nil {
		return "", err
	}
	_, complete, _, err := wallet.SignLoanSetByCounterpartyBlob(other, blob, nil)
	return complete, err
}
```

1. Remove a known simulation placeholder with `delete(tx,"CounterpartySignature")` before signing. Never strip a real signature to bypass an error. For a single signature provide a supported `SigningPubKey` and whole-byte hex `TxnSignature`. A malformed object can cause `transaction.ErrInvalidCounterpartySignature`.
2. Finish the first party's single signature or multisignature first. Changing its `SigningPubKey` later invalidates the counterparty signature. `CombineLoanSetCounterpartySigners` and `CombineLoanSetCounterpartySignersBlob` now return `wallet.ErrBrokerMustSignFirst` without a structurally complete first signature.
3. For counterparty multisigning, sign copies of the same first-signed transaction using `SignLoanSetByCounterparty` with `Multisign:true`, then combine the fragments. In `CounterpartySignature` replace `{"SigningPubKey":"","Signers":[…]}` with `{"Signers":[…]}`. Omit `TxnSignature` and extra fields. Keep the top-level empty signing key for a multisigned transaction.
4. Check the [multisigner order and limits](#wallet-constructors-and-signing-signatures) on both lists before submission.

Both clients can return `ErrLoanSetMissingCounterpartySignature` locally from `SubmitTx`, `SubmitTxBlob`, their `AndWait` variants and `SubmitMultisigned`. Inner Batch loans follow [different rules](#batch-transactions). See [Sign a loan agreement](/docs/xrpl/transaction#sign-a-loan-agreement) for the complete flow.

## XChainBridge removal

There is no v0.4.0 replacement for XChainBridge. Remove the feature from the application or stop the upgrade of the dependent module. If a private network still depends on it, keep that integration on `github.com/Peersyst/xrpl-go@v0.3.1` until it can migrate. Preserve archived blobs with their original decoder. Do not drop bridge fields and submit a different transaction.

```go title="Before (v0.3.1)"
func bridgeQuery(selector ledger.BridgeSelector) (ledger.EntryRequest, error) {
	return ledger.EntryRequest{Bridge: selector}, nil
}
```

```go title="After (v0.4.0)"
func bridgeQuery() (ledger.EntryRequest, error) {
	return ledger.EntryRequest{}, errors.New("XChainBridge is unavailable in xrpl-go v0.4.0")
}
```

Return the error to the caller before any request. Reject saved requests with these selectors before decoding into the new struct. Otherwise the JSON decoder can ignore the removed keys. Remove imports, constructors, handlers, fixtures and type switches for these names.

| Package | Removed identifiers and uses |
| --- | --- |
| `transaction` | `XChainCreateBridge`, `XChainModifyBridge`, `XChainCreateClaimID`, `XChainCommit`, `XChainClaim`, `XChainAccountCreateCommit`, `XChainAddClaimAttestation`, `XChainAddAccountCreateAttestation`, and `TfClearAccountCreateAmount` |
| `transaction` constants | `XChainCreateBridgeTx`, `XChainModifyBridgeTx`, `XChainCreateClaimIDTx`, `XChainCommitTx`, `XChainClaimTx`, `XChainAccountCreateCommitTx`, `XChainAddClaimAttestationTx`, `XChainAddAccountCreateAttestationTx` |
| `transaction/types` | `XChainBridge` and `FlatXChainBridge` |
| `ledger-entry-types` | `Bridge`, `XChainOwnedClaimID`, `XChainOwnedCreateAccountClaimID`, `BridgeEntry`, `XChainOwnedClaimIDEntry`, `XChainOwnedCreateAccountClaimIDEntry`, `EmptyLedgerObject` cases, `XChainClaimProofSig`, `XChainClaimAttestation`, `XChainCreateAccountProofSig` and `XChainCreateAccountAttestation` |
| `queries/ledger` | `EntryRequest.Bridge`, `BridgeAccount`, `XChainOwnedClaimID` and `XChainOwnedCreateAccountClaimID`, `BridgeSelector`, `XChainOwnedClaimIDSelector`, `XChainOwnedClaimIDSelectorFields`, `XChainOwnedCreateAccountClaimIDSelector`, `XChainOwnedCreateAccountClaimIDSelectorFields` and `ErrInvalidBridgeSelector` |
| `binary-codec` | `codec.XChainBridge`, XChain definitions, encoding and decoding by name or number, including historical `tx_blob` and `meta_blob` data. The `tecXCHAIN_*` and `temXCHAIN_*` result codes remain |

Remove matches on XChain-only errors, including `ErrMissingXChainClaimID`, `ErrInvalidXChainClaimID`, `ErrInvalidAttestationRewardAccount`, `ErrInvalidAttestationSignerAccount`, `ErrInvalidOtherChainSource`, `ErrInvalidPublicKey`, `ErrInvalidWasLockingChainSend` and `ErrInvalidXChainAccountCreateCount` in `transaction`. In `transaction/types` remove `ErrInvalidIssuingChainDoorAddress`, `ErrInvalidIssuingChainIssueAddress`, `ErrInvalidLockingChainDoorAddress` and `ErrInvalidLockingChainIssueAddress`. Keep `transaction.ErrInvalidDestinationAddress` for `AccountDelete`.

## Verify the migration

Run these commands in each application module after you have reviewed its tests and disabled live integrations. Use your normal build tags and repeat the checks for each supported configuration. Restore your usual workspace settings for the final application build.

```bash
go mod tidy &&
  go list -m github.com/XRPLF/xrpl-go github.com/bsv-blockchain/go-sdk &&
  go build ./... &&
  go vet ./... &&
  go test ./... &&
  git diff --check
```

- Review `go.mod`, `go.sum` and the complete diff. Check that the selected SDK version is the intended one. Resolve any remaining old imports, generated clients and mocks. Keep independent nested modules separate.
- For each reused JSON target, decode a full record, a partial record, `{}` and `null` in sequence. Check which fields must survive. Save and read flat wrappers twice. Verify that application fields never enter transaction data.
- Compare before and after fixtures for each affected API version. Test omitted, null, empty, zero and nonzero data. Check application fields on embedded structs, the original ledger selector, numeric precision, metadata IDs and binary responses.
- Compare flattened fields, encoded bytes, hashes and error matches on offline fixtures. Investigate unexpected changes before signing. Confirm the expected wallet address separately. Never test a migration by resubmitting a saved transaction.
- Stop on unsupported features, address mismatches or unexplained differences. Keep the previous application build, module files and raw fixtures available until the migration passes. A successful build alone cannot detect a change in account, amount or omitted fields.
