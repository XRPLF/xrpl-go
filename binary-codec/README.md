# Binary codec

Encode and decode XRP Ledger objects in the canonical binary format. Use this package for transaction serialization, signing payloads, and binary ledger data.

[Installation](../README.md#quick-start) · [API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/binary-codec) · [Serialization format](https://xrpl.org/serialization.html)

For normal transaction signing and submission, start with [`xrpl/wallet` and the clients](../xrpl/README.md#build-and-send-transactions). They call the codec for you.

## Encode and decode an object

This offline example encodes an object containing a sequence number, then decodes it. It demonstrates serialization, not a complete transaction.

Save it as `main.go` in your application after installing the SDK, then run `go run .`:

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

Use `EncodeBytes` and `DecodeBytes` to work with raw bytes. The codec rejects unknown `STObject` fields at every depth, including objects inside arrays. Specialized values such as `Amount` read only their known JSON keys. Remove RPC metadata before encoding a transaction. See the [v0.4 migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#strict-binary-codec-encoding-and-decoding) for the changes to field, currency and enum handling.

## Next steps

See the [binary codec guide](https://xrplf.github.io/xrpl-go/docs/binary-codec) for encoder selection, signing payloads versus submission blobs, and binary responses. Use the [API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/binary-codec) for complete signatures.

## How the codec is organized

Encoding sorts fields by their protocol-defined order, adds field headers and length prefixes where required, and serializes each value. Decoding reverses that process.

| Package | Responsibility |
| --- | --- |
| [`definitions`](definitions) | Field and type codes, canonical ordering, and serialization flags |
| [`serdes`](serdes) | Binary parsing, serialization, and field headers |
| [`types`](types) | Conversion between JSON values and individual XRPL binary types |

The definitions include transaction types, result codes, ledger entry types, and delegation permissions. Field metadata determines whether a field is serialized, used for signing, or length-prefixed. The serializer and parser use this metadata to select the appropriate type implementation.

For a separate snapshot, pass the full definitions JSON to `definitions.LoadDefinitions` and use `binarycodec.NewCodec(defs)`. Keep loaded maps read-only. This [local codec](https://xrplf.github.io/xrpl-go/docs/binary-codec#protocol-definitions) does not replace the package defaults.

## Update protocol definitions

For maintainers: the embedded [`definitions.json`](definitions/definitions.json) is a snapshot of a node's `server_definitions` response. Do not edit individual entries by hand.

From the repository root:

```bash
make update-definitions                                  # Mainnet
make update-definitions NODE_URL=http://127.0.0.1:5005/    # Localnet
```

The target fetches the response, removes the JSON-RPC envelope and request-scoped `status`, and writes sorted keys with two-space indentation. It reports the node version, and the response's `hash` identifies the snapshot. Fetching the same definitions again should produce no diff.

Definitions describe what the node's build can parse, not which amendments its network has activated. A field appearing here does not establish that it can be used on Mainnet.
