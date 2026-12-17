# Flags

Use `flag.Contains(value, mask)` to check that all bits in a flag mask are set. Use transaction setters to add flags where the transaction type provides them.

## Set and inspect a flag

This offline example demonstrates flag handling only. The offer omits amounts and is not ready for submission.

```go
package main

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)

func main() {
	var offer transaction.OfferCreate
	offer.SetSellFlag()

	fmt.Println("Sell:", flag.Contains(offer.Flags, transaction.TfSell))
	fmt.Println("Fill or kill:", flag.Contains(offer.Flags, transaction.TfFillOrKill))
	names := transaction.ParseTransactionFlags(offer.TxType(), offer.Flags)
	fmt.Println("tfSell:", names["tfSell"])
}
```

It prints `Sell: true`, `Fill or kill: false` and `tfSell: true`.

## Match the context

`Contains` checks `(value & mask) == mask`, but returns false for a zero mask. A combined mask matches only when **all** its bits are present. Use `flag.ContainsAny(value, mask)` to match when any bit of the mask is set, and `flag.ContainsOnly(value, allowed)` to check that no bit outside the allowed mask is set.

The function cannot tell whether a numeric bit belongs to a transaction or a ledger entry. Different contexts can reuse the same numbers. Always pair the value with the constants for that exact transaction or ledger-entry type.

## Decode named flags

`transaction.ParseTransactionFlags` returns only enabled names. It includes active universal flags and the historical `tfTrustLine` on NFT mints, and omits the deprecated `tfFullyCanonicalSig`. Use numeric `Flags` in transaction maps. The name map is for reading.

For ledger entries, import `ledger` from `xrpl/ledger-entry-types`. Use `ledger.ParseLedgerEntryFlags(ledger.AccountRootEntry, flags)` for a name map or `ledger.ParseAccountRootFlags(flags).LsfRequireDestTag` for a specific field. For an MPT issuance, use `ParseMPTokenIssuanceFlags` on `Flags` and `ParseMPTokenIssuanceImmutableFlags` on `ImmutableFlags`.

See the [Go flag API](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/flag) for the helper and the [XRPL transaction reference](https://xrpl.org/docs/references/protocol/transactions/types) for each transaction's flag meanings.
