# Binary codec

Use `binarycodec` to convert XRP Ledger objects between field maps and the canonical binary format. The package also prepares signing payloads and decodes binary ledger data.

[Install the SDK](/docs/installation) · [Go API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/binary-codec)

For normal transaction signing, use the [wallet package](/docs/xrpl/wallet). It prepares the signing payload and encodes the signed transaction for you.

## Encode and decode an object

This offline example encodes an object containing a sequence number, then decodes it. It demonstrates serialization, not a complete transaction.

After installing the SDK, save this as `main.go` and run `go run .`:

```go
package main

import (
	"fmt"
	"log"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
)

func main() {
	object := map[string]any{"Sequence": uint32(1)}

	blob, err := binarycodec.Encode(object)
	if err != nil {
		log.Fatal(err)
	}
	decoded, err := binarycodec.Decode(blob)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded:", blob)
	fmt.Println("Sequence:", decoded["Sequence"])
}
```

Expected output:

```text
Encoded: 2400000001
Sequence: 1
```

`Encode` returns a hex string. `Decode` returns a `map[string]any`, not an automatically selected transaction or ledger-entry struct.

## Choose an encoding

| Task | Function |
| --- | --- |
| Serialize a full object or transaction | `Encode` (hex), `EncodeBytes` (raw bytes) |
| Decode a serialized object | `Decode` (hex), `DecodeBytes` (raw bytes) |
| Prepare a single-signing payload | `EncodeForSigning` (hex), `EncodeForSigningBytes` (raw bytes) |
| Prepare a multisigning payload | `EncodeForMultisigning` |
| Prepare a payment-channel claim payload | `EncodeForSigningClaim` |
| Convert offer-quality values | `EncodeQuality`, `DecodeQuality` |
| Decode a binary ledger header | `DecodeLedgerData` |

See the [API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/binary-codec) for all encoders, including sponsor, counterparty, and batch signing.

## Prepare the field map

Use the transaction's `Flatten()` result or a map containing only XRPL fields. Encoding and signing reject unknown `STObject` field names at every depth, including objects inside arrays. Specialized values such as `Amount` read only their known JSON keys. Remove response fields such as `validated` and `meta` before encoding. For API v2 Payments, use the wire field `Amount` in place of `DeliverMax`.

- Use a three-character standard currency code or 40 hexadecimal characters without `0x`. An issued amount cannot use the all-zero XRP code.
- Use defined names or numeric codes for `TransactionType` and `LedgerEntryType`. Ordinary `UInt16` fields require numbers.
- Object and array nesting is limited to 10 levels. Decoding also rejects duplicate fields, unexpected end markers, and nested objects or arrays that end before their end marker.

See the [migration guide](/docs/upgrading-from-v0.3.x-to-v0.4.0#strict-binary-codec-encoding-and-decoding) for the corresponding errors.

## Signing payloads and submission blobs

These are different representations:

```text
transaction fields -> signing encoder -> payload to sign
transaction fields + signature -> Encode() -> blob to submit
```

`EncodeForSigning` prepends the single-signing prefix and serializes only signing fields, so it leaves out `TxnSignature` and `Signers`. `EncodeForMultisigning` uses the multisigning prefix instead and appends the signer's account ID. For regular multisigning, set `SigningPubKey` to an empty string before calling it.

Do not use a full submission blob as the signing payload. Use the encoder for the signing mode, or let the wallet methods handle the complete process.

Successful encoding does not mean a transaction is valid for submission. The codec serializes fields. It does not establish that the transaction can succeed against the current ledger state.

## Binary responses

Normal JSON responses do not need binary decoding. If you request a binary ledger entry, decode its `node_binary` value with `Decode` to obtain a field map. `DecodeLedgerData` is for the fixed-layout ledger header in a binary `ledger` response, not for ledger entries. See [ledger data](/docs/xrpl/ledger-entry-types) for the typed objects those fields describe.

## Protocol definitions

The codec uses embedded definitions to order fields, select types, and decide which fields belong in a signing payload. Encoding adds field headers and length prefixes where needed. Decoding reverses that process.

To use a different snapshot, import `github.com/XRPLF/xrpl-go/binary-codec/definitions`. This fragment assumes a full definitions document in `data` (`[]byte`), a field map named `object` and a function that returns an error.

```go
defs, err := definitions.LoadDefinitions(data)
if err != nil {
	return err
}
codec := binarycodec.NewCodec(defs)
raw, err := codec.EncodeBytes(object)
if err != nil {
	return err
}
decoded, err := codec.DecodeBytes(raw)
if err != nil {
	return err
}
fmt.Println(decoded)
```

For an offline example, use `definitions.DefaultDefinitionsJSON()` as `data`. For [server definitions](/docs/xrpl/queries#cache-server-definitions), use the full JSON result without the RPC envelope. A hash-only result cannot replace the cached document.

Treat loaded maps as read-only. `NewCodec` keeps a reference to them, and reverse indexes are built at load time. Package functions and wallet signing still use the embedded definitions. The definitions alone do not tell you which amendments a network has enabled.

When implementing a field decoder directly, pass `types.DecodeContext{}` for a root object or fixed-width value, `Length: &n` for a length-prefixed field and `FieldName` for field-specific representations. A zero length differs from an absent length.

See the [serialization specification](https://xrpl.org/serialization.html) for format details. Maintainers can follow the [definition update instructions](https://github.com/XRPLF/xrpl-go/blob/main/binary-codec/README.md#update-protocol-definitions).
