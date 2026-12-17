# XRPL-GO

A Go SDK for building applications on the [XRP Ledger](https://xrpl.org/). Query the ledger, manage wallets, and sign and submit transactions with typed Go models.

[![Go Reference](https://pkg.go.dev/badge/github.com/XRPLF/xrpl-go.svg)](https://pkg.go.dev/github.com/XRPLF/xrpl-go)
[![Core CI](https://github.com/XRPLF/xrpl-go/actions/workflows/ci-core.yml/badge.svg?branch=main&event=push)](https://github.com/XRPLF/xrpl-go/actions/workflows/ci-core.yml?query=branch%3Amain+event%3Apush)
[![Core release](https://img.shields.io/github/v/release/XRPLF/xrpl-go?filter=v*&label=core)](https://github.com/XRPLF/xrpl-go/releases/latest)
[![Confidential release](https://img.shields.io/github/v/release/XRPLF/xrpl-go?filter=confidential%2Fv*&label=release)](https://github.com/XRPLF/xrpl-go/releases?q=confidential%2F)

[Documentation](https://xrplf.github.io/xrpl-go/docs/installation) · [API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go) · [Examples](examples) · [Contributing](CONTRIBUTING.md)

## Quick start

Requires **Go 1.26.12 or later**. The core SDK is pure Go and does not require a C/C++ toolchain.

Upgrading from an earlier version? See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0).

From your application's Go module, install the latest SDK release.

```bash
go get github.com/XRPLF/xrpl-go@latest
```

For a new application, run `go mod init example.com/my-xrpl-app` first.

Save this as `main.go` to query a Testnet server. No wallet or funds are needed.

```go
package main

import (
	"fmt"
	"log"

	"github.com/XRPLF/xrpl-go/xrpl/queries/server"
	"github.com/XRPLF/xrpl-go/xrpl/rpc"
)

func main() {
	cfg, err := rpc.NewClientConfig("https://s.altnet.rippletest.net:51234/")
	if err != nil {
		log.Fatal(err)
	}
	client := rpc.NewClient(cfg)

	info, err := client.GetServerInfo(&server.InfoRequest{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Connected to Testnet. Server version: %s\n", info.Info.ServerVersion())
}
```

Resolve its dependencies and run it:

```bash
go mod tidy
go run .
```

With network access, it prints the server's software version. To send your first payment, follow the [Testnet payment example](examples/send-xrp/rpc).

## What you can build

- **Query ledger data** with [JSON-RPC](https://xrplf.github.io/xrpl-go/docs/xrpl/rpc), or subscribe to updates with [WebSocket](https://xrplf.github.io/xrpl-go/docs/xrpl/websocket).
- **Create and submit transactions** using [typed transaction models](https://xrplf.github.io/xrpl-go/docs/xrpl/transaction), autofill, and submission helpers that wait for validation.
- **Manage wallets and sign locally**, including multisigning and derivation from seeds or mnemonics. See the [wallet guide](https://xrplf.github.io/xrpl-go/docs/xrpl/wallet).
- **Work with XRPL encodings** through the [address codec](address-codec), [binary codec](binary-codec), and [keypair utilities](keypairs).

### Sending transactions

The usual transaction flow is:

1. Set the account and transaction type on the typed transaction. Call `Validate()` to check its fields, then `flat := tx.Flatten()`.
2. Call `client.Autofill(&flat)` to fill missing network fields such as the fee and sequence.
3. Sign locally with `w.Sign(flat)` and keep the returned hash.
4. Submit the signed blob with `client.SubmitTxBlobAndWait(blob, false)`.
5. Check the error and `response.Meta.TransactionResult`. A validated transaction can still fail.

For the combined flow, use `client.SubmitTxAndWait()` with `SubmitOptions.Wallet` and explicit `Autofill: true` to autofill, sign, submit, and wait in one call. Autofill is disabled by default. For offline signing, keep autofill and signing separate: autofill needs network access, signing does not.

See [submission and finality](https://xrplf.github.io/xrpl-go/docs/xrpl/submission) for context deadlines and transaction lookup by hash. The examples cover [XRP payments](examples/send-xrp/rpc), [multi-account Batches](examples/batch/rpc), [sponsor signing](examples/sponsor-signing/rpc), and [partial payments](examples/partial-payment/rpc).

## Optional confidential helpers

Most applications only need the core SDK. For confidential MPT encryption, balance decryption, commitments, proofs, and transaction builders, use the separate [`github.com/XRPLF/xrpl-go/confidential`](confidential/README.md) module.

Core already includes the transaction models and ledger fields. It can encode, sign, and submit confidential transactions when your application supplies the ciphertexts and proofs. The optional module generates these fields and decrypts balances.

Native encryption and proof operations require cgo and a C/C++ toolchain on Linux or macOS with amd64 or arm64. Both modules require Go 1.26.12 or later. They are versioned independently, and core does not depend on the optional module.

See the [confidential README](confidential/README.md) for installation and platform requirements, or start with the [confidential examples](confidential/examples).

## Documentation and support

- [Guides](https://xrplf.github.io/xrpl-go/docs/installation) for setup, clients, wallets, and transactions.
- [Go API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go) for package types and methods.
- [Core changelog](CHANGELOG.md) and [confidential changelog](confidential/CHANGELOG.md) for release changes.
- [XRPL documentation](https://xrpl.org/docs) for ledger concepts and protocol rules.

Found a bug or a documentation gap? [Open an issue](https://github.com/XRPLF/xrpl-go/issues).

## Security and audits

The signing functionality in this repository has **not been independently audited**. Test on Testnet or Devnet first, and review signing behavior before using it to control production funds.

Never print, log, commit, or send real seeds, private keys, or mnemonics to telemetry. Anyone with those values can control the account.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, tests, and pull request guidance. To work on both modules, follow the [confidential development setup](CONTRIBUTING.md#work-on-confidential-helpers). Root `go test ./...` only tests core.

## License

[MIT](LICENSE).
