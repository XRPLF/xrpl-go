# XRPL clients, wallets, and transactions

Use these packages to query the XRP Ledger, subscribe to ledger events, and build, sign, and submit transactions.

[Installation and quick start](../README.md#quick-start) · [API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl) · [Examples](../examples)

## Choose a client

Both clients support ledger queries, transaction autofill, and submission. Choose based on how your application uses the network:

| Client | Use it when |
| --- | --- |
| [`rpc`](rpc) | You need HTTP requests for queries or transaction submission. |
| [`websocket`](websocket) | You also need a persistent connection and event subscriptions. |

Start with the [JSON-RPC example](../README.md#quick-start) for a single request. For live ledger updates, use the WebSocket example below.

## Read and write paths

**Ledger entries describe stored state. Transactions request changes to that state.** Use either client for both paths.

```text
READ: typed account query
  client.GetAccountInfo() -> ledger -> response.AccountData (AccountRoot)

READ: generic ledger entry query
  queries/ledger.EntryRequest -> client.GetLedgerEntry() -> ledger
    response -> EntryResponse
      Node (JSON fields) -----------------------> map
      NodeBinary (hex) -> binarycodec.Decode() --> map
    map -> JSON marshal/unmarshal -> ledger-entry-types struct

WRITE: submit a transaction
  transaction struct -> Validate() -> Flatten() -> client.Autofill()
    -> w.Sign(flat) [signing payload -> signature -> encoded blob]
    -> client.SubmitTxBlobAndWait() -> validated result + metadata
    -> query the ledger again to read the resulting state
```

**Typed queries decode for you.** For example, `GetAccountInfo()` returns `AccountData` as a [`ledger.AccountRoot`](ledger-entry-types/account_root.go). No manual conversion is needed.

**`GetLedgerEntry()` is generic.** Its `EntryResponse.Node` is a `FlatLedgerObject` map, even when you request an AccountRoot. You can use the map directly or select the matching [`ledger-entry-types`](ledger-entry-types) struct from `LedgerEntryType`, then marshal the map and unmarshal into it. With `Binary: true`, decode `NodeBinary` with `binarycodec.Decode()` first to obtain the map.

Set the request's `LedgerIndex` to `common.Validated` when you need validated state.

For paginated requests, use `RequestAll` with a context and a page limit. See [queries and pagination](https://xrplf.github.io/xrpl-go/docs/xrpl/queries) for examples and the rules for keeping pages on the same ledger.

For writes, `w.Sign(flat)` returns the signed blob and transaction hash. Check `response.Meta.TransactionResult` after submission. A validated transaction can have failed. See [submission and finality](https://xrplf.github.io/xrpl-go/docs/xrpl/submission) for context deadlines and recovery by hash.

## Subscribe to ledger updates

This example connects to Testnet and prints closed ledger indexes for 30 seconds, then disconnects. It needs network access, but no wallet or funds.

After [installing the SDK](../README.md#quick-start), save this as `main.go` in your application and run `go run .`:

```go
package main

import (
	"fmt"
	"log"
	"time"

	subscribe "github.com/XRPLF/xrpl-go/xrpl/queries/subscription"
	streamtypes "github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
	"github.com/XRPLF/xrpl-go/xrpl/websocket"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	client := websocket.NewClient(
		websocket.NewClientConfig().
			WithHost("wss://s.altnet.rippletest.net:51233"),
	)
	if err := client.Connect(); err != nil {
		return err
	}
	defer func() {
		if err := client.Disconnect(); err != nil {
			log.Printf("disconnect: %v", err)
		}
	}()

	client.OnError(func(err error) {
		log.Printf("stream: %v", err)
	})
	client.OnLedgerClosed(func(ledger *streamtypes.LedgerStream) {
		fmt.Printf("Ledger closed: %d\n", ledger.LedgerIndex)
	})

	if _, err := client.Subscribe(&subscribe.Request{
		Streams: []string{"ledger"},
	}); err != nil {
		return err
	}

	time.Sleep(30 * time.Second)
	return nil
}
```

Register handlers before subscribing so they are ready for incoming events. Keep handlers short: a slow handler can delay other messages on the connection.

For more subscription options, see the [WebSocket guide](https://xrplf.github.io/xrpl-go/docs/xrpl/websocket) and [subscription example](../examples/subscription/ws).

## Build and send transactions

Use [`transaction`](transaction) for typed transaction models and [`wallet`](wallet) for local signing, following the [write path above](#read-and-write-paths). Autofill sets network fields such as the fee and sequence. Signing returns the signed blob and transaction hash.

Both clients also provide `SubmitTxAndWait()` to prepare and submit in one call. Supply `SubmitOptions.Wallet` for client-side signing and set `Autofill: true` explicitly to fill missing fields. For offline signing, prepare the network fields first. Signing itself does not need a network connection.

Start with a complete payment example for [JSON-RPC](../examples/send-xrp/rpc) or [WebSocket](../examples/send-xrp/ws). See the [transaction guide](https://xrplf.github.io/xrpl-go/docs/xrpl/transaction) for more transaction types.

## Wallets and multisigning

The [`wallet`](wallet) package creates wallets and derives them from seeds, entropy, XLS-12 secret numbers or BIP39 mnemonics. The [offline wallet example](../examples/wallet) prints demonstration keys and seeds so you can compare the constructors, then signs and verifies two payments. Never fund those addresses or log real credentials. See the [wallet guide](https://xrplf.github.io/xrpl-go/docs/xrpl/wallet) for derivation options and regular keys.

For multisigning, each wallet produces a signed blob with `Multisign()`. The top-level `xrpl.Multisign()` function combines those blobs. See the complete [multisigning example](../examples/multisigning/rpc).

[Multi-account Batches](../examples/batch/rpc), [sponsor signing](../examples/sponsor-signing/rpc) and [LoanSet counterparty signatures](https://xrplf.github.io/xrpl-go/docs/xrpl/transaction#sign-a-loan-agreement) have separate signing steps. Prepare the fee for the planned signatures before collecting them.

**Protect wallet secrets.** Never print, log, or commit real seeds, private keys, or mnemonics. Test with non-production funds and read the [security and audit notice](../README.md#security-and-audits) before production use.

## Find a package

| Package | Purpose |
| --- | --- |
| [`queries` subpackages](queries) | Request and response types for ledger APIs, such as [`account`](queries/account) |
| [`ledger-entry-types`](ledger-entry-types) | Typed ledger objects |
| [`transaction/types`](transaction/types) | Amounts, addresses, and other transaction field types |
| [`currency`](currency) | Convert XRP and drops, calculate fees and handle decimal quantities |
| [`flag`](flag) | Inspect transaction and ledger flags |
| [`hash`](hash) | Compute XRPL hashes |
| [`time`](time) | Convert XRPL timestamps |

For low-level encoding and key operations, see the [address codec](../address-codec), [binary codec](../binary-codec), and [keypairs](../keypairs) packages.
