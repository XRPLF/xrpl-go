# Ledger data

Ledger entries describe stored state. Transactions request changes to that state. The `xrpl/ledger-entry-types` package provides Go structs for ledger entries. Its Go package name is `ledger`, so use an import alias when also importing ledger query types.

[Go ledger types](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types) · [XRPL ledger-entry reference](https://xrpl.org/docs/references/protocol/ledger-data/ledger-entry-types)

## Typed and generic reads

| Query | Result | What you do |
| --- | --- | --- |
| `GetAccountInfo` | `AccountData` is a `ledger.AccountRoot` | Access typed fields directly |
| `GetLedgerEntry`, JSON | `Node` is a `FlatLedgerObject` map | Read the map or call `response.Node.DecodeInto(&entry)` |
| `GetLedgerEntry`, binary | `NodeBinary` is a hex string | Call `binarycodec.Decode`, then use the resulting map |

```text
specific query -> typed response
ledger_entry JSON -> map -> optional struct conversion
ledger_entry binary -> binarycodec.Decode -> map -> optional struct conversion
```

Do not manually convert a response that is already typed. See the [account query example](/docs/xrpl/rpc#read-an-account).

## Read a generic ledger entry

This complete Testnet example requests an AccountRoot and converts the generic response to the corresponding struct. Save it as `main.go` and run `go run .`. Use a funded Testnet address if the example account is unavailable after a network reset.

```go
package main

import (
	"fmt"
	"log"

	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	ledgerquery "github.com/XRPLF/xrpl-go/xrpl/queries/ledger"
	"github.com/XRPLF/xrpl-go/xrpl/rpc"
)

func main() {
	cfg, err := rpc.NewClientConfig("https://s.altnet.rippletest.net:51234/")
	if err != nil {
		log.Fatal(err)
	}
	client := rpc.NewClient(cfg)
	response, err := client.GetLedgerEntry(&ledgerquery.EntryRequest{
		AccountRoot: "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		LedgerIndex: common.Validated,
	})
	if err != nil {
		log.Fatal(err)
	}
	var account ledger.AccountRoot
	if err := response.Node.DecodeInto(&account); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Balance in drops:", account.Balance)
}
```

`DecodeInto` checks `LedgerEntryType` before decoding. It returns `ledger.ErrEntryTypeMismatch` for a missing or different type. A binary response has no `Node`, so it also returns this error.

For an arbitrary index, call `response.Node.Decode()` and switch on the type of its result, for example `*ledger.AccountRoot`. It returns `ledger.ErrUnrecognizedLedgerObjectType` for a type that has no struct. In that case, read the map.

Both methods work on every `FlatLedgerObject` that carries `LedgerEntryType`, for example the entries of `GetAccountObjects`. The `NewFields`, `FinalFields`, and `PreviousFields` maps of transaction metadata do not carry it.

## Read a ledger or a page of entries

`GetLedger` with a selector such as `common.Validated` returns a `*BaseLedger` in `response.Ledger`. Without a selector, xrpld can return `Closed` and `Open` snapshots instead. Check `response.Ledger != nil` before reading it. `response.Validated` is a `*bool`, so a missing field differs from `false`. An unexpanded `AccountState` can contain string IDs.

The [RPC](https://github.com/XRPLF/xrpl-go/tree/main/examples/ledger/rpc) and [WebSocket](https://github.com/XRPLF/xrpl-go/tree/main/examples/ledger/ws) examples query both forms and check the pointers before reading the ledger indexes.

For [paginated](/docs/xrpl/queries#read-multiple-pages) state, use `GetLedgerData`. Each `State` entry carries an `Index` and either `LedgerObject` for JSON or `Data` for binary. Decode the latter with `binarycodec.Decode`.

## Select an entry

`EntryRequest` requires exactly one top-level selector. Use `Index` for a known ledger-entry index or a supported typed selector such as `AccountRoot` or `MPToken`. Zero or multiple selectors and invalid object-selector forms fail validation.

See [ledger_entry](https://xrpl.org/docs/references/http-websocket-apis/public-api-methods/ledger-methods/ledger_entry) for protocol selectors and the [Go EntryRequest](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/queries/ledger#EntryRequest) for their SDK forms. [Hash helpers](/docs/xrpl/hash) can derive some indexes offline.

## Binary and deleted entries

With `Binary: true`, decode `response.NodeBinary` using `binarycodec.Decode`. Convert its returned map with `ledger.FlatLedgerObject(decoded)` to call `DecodeInto`. The binary codec writes `UInt64` fields such as `OwnerNode` as 16 hexadecimal digits (`0000000000000000`), where the server's JSON uses the short form (`0`). See [Binary codec](/docs/binary-codec).

Clio deleted-entry responses can also include `DeletedLedgerIndex` and `LedgerHash`. JSON and binary response forms remain separate. Do not treat the absence of `Node` alone as proof that an entry does not exist.

## Field representation

- `NFTokenPage.NFTokens` contains wrappers. Read `item.NFToken.NFTokenID` and `item.NFToken.NFTokenURI` for each item.
- `FeeSettings.ReferenceFeeUnits`, `ReserveBase` and `ReserveIncrement` are pointers. A missing legacy field differs from an explicit zero.
- MPT ledger amounts are quoted base-10 strings, and `OwnerNode` fields are hexadecimal strings. See [MPT ledger values](/docs/xrpl/mpt#ledger-values).
- `PriceData.AssetPrice` is a pointer so absent and explicit zero prices remain distinct. Use `ledger.AssetPrice(value)` to construct it. Oracle `Scale` supports `0` through `20`. `Flatten` omits `Scale` when the price is absent, and `Validate` rejects a nonzero scale without a price.
- `MPTokenIssuance` holds issuer/auditor encryption keys and `ConfidentialOutstandingAmount`. `MPToken` holds the holder key, spending/inbox ciphertexts, issuer/auditor mirror ciphertexts, and `ConfidentialBalanceVersion`. Use [confidential builders](/docs/confidential/builders) to work with this state.
- `LsfMPTCanHoldConfidentialBalance` describes the issuance capability. `LsifMPTCanHoldConfidentialBalance` on `ImmutableFlags` describes its immutability restriction.

Keep protocol field descriptions in the XRPL reference. The Go API reference documents available structs and their field types.
