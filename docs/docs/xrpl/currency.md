# Currency amounts

Use `xrpl/currency` for exact XRP/drop conversions and calculations. **1 XRP is 1,000,000 drops.** Use decimal strings rather than floating-point values when converting user input.

## Convert XRP and drops

This example runs offline:

```go
package main

import (
	"fmt"
	"log"

	"github.com/XRPLF/xrpl-go/xrpl/currency"
)

func main() {
	drops, err := currency.XrpToDrops("1.25")
	if err != nil {
		log.Fatal(err)
	}
	xrp, err := currency.DropsToXrp(drops)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Drops:", drops)
	fmt.Println("XRP:", xrp)
}
```

It prints `1250000` drops and `1.25` XRP. Both conversion functions validate the native XRP supply limit. XRP inputs must convert to a whole number of drops. Both functions reject negative values. Use `currency.SignedDropsToXrp("-1250000")` for a balance change. It returns `"-1.25"` and a nil error.

## Calculate fees without losing precision

The immutable `Drops` type supports exact arithmetic. Its zero value is zero drops. Intermediate calculations can contain a fractional drop, but `WholeString` and `XRPString` require a whole number of drops.

For example, in a function returning an error:

```go
base, err := currency.DropsFromXRP("0.000012")
if err != nil {
	return err
}
adjusted, err := base.MulDecimal("1.2")
if err != nil {
	return err
}
feeDrops, err := adjusted.Ceil().WholeString()
if err != nil {
	return err
}
fmt.Println(feeDrops) // 15
```

Choose rounding deliberately. `Ceil` rounds upward, while `RoundHalfUp` rounds to the nearest whole drop with halves rounded up. `Drops` also supports addition, integer/decimal/rational multiplication, comparison, and minimum selection.

`Drops` constructors do not enforce the protocol supply limit. Check final values with `IsValid`, which reports whether a value is a whole number of drops no greater than `currency.MaxNativeDrops`, before protocol use. Do not confuse an intermediate calculation with an amount accepted by a transaction field.

## Transfer fees and trust line quality

An issuer's `TransferRate` encodes an extra fee. `QualityIn` and `QualityOut` encode a ratio. These helpers use exact decimal strings and return an error if the result does not fit in whole billionths.

| Input | Helper | Encoded value | Decimal on read |
| --- | --- | --- | --- |
| 1% fee | `PercentToTransferRate("1%")` | `1010000000` | `TransferRateToDecimal` returns `"0.01"` |
| No fee | `DecimalToTransferRate("0")` | `0` | `TransferRateToDecimal` returns `"0"` |
| 101% quality | `DecimalToQuality("1.01")` | `1010000000` | `QualityToDecimal` returns `"1.01"` |
| Face value | `PercentToQuality("100%")` | `0` | `QualityToDecimal` returns `"1"` |

For `transaction.TrustSet`, leave `QualityIn` or `QualityOut` nil to omit it. Set it to `new(uint32(0))` to clear it. To set a non-default ratio, assign the address of the returned value after checking the error.

## Transaction amounts

Import `types` from `xrpl/transaction/types`. For a `types.CurrencyAmount` field, use `types.XRPCurrencyAmount` for drops, `types.IssuedCurrencyAmount` for an issued currency or `types.MPTCurrencyAmount` for an issuance ID and value. `IsZeroAmount` tests the numeric value. `XRPCurrencyAmount.IsValid` checks the native supply limit and accepts zero.

For a standalone JSON amount, call `types.UnmarshalCurrencyAmount(data)`. It returns nil for JSON `null` and rejects an object that mixes `mpt_issuance_id` with `currency` or `issuer`. Transaction and ledger models such as `Payment` and `Offer` decode their amount fields through `json.Unmarshal`.

## Other currencies

`ConvertStringToHex` and `ConvertHexToString` handle non-standard currency-code strings. They do not convert balances or exchange rates. See [XRPL currency formats](https://xrpl.org/docs/references/protocol/data-types/currency-formats) for XRP, issued-currency, and MPT representations.

For transaction amount structs, use [transaction/types](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/transaction/types). For the complete arithmetic API, use [currency](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/currency).
