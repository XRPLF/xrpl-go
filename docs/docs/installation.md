# Installation

Install the core SDK for queries, transactions, wallets, and codecs. Add confidential helpers only if you need to generate encrypted fields or proofs.

## Requirements

Install [Go 1.26.12 or later](https://go.dev/doc/install). Core is pure Go and does not require cgo or a C/C++ toolchain.

## Add the SDK

Upgrading from an earlier version? See the [migration guide](/docs/upgrading-from-v0.3.x-to-v0.4.0).

Run these commands in your application directory. Skip `go mod init` if you already have a Go module.

```bash
go mod init example.com/my-xrpl-app
go get github.com/XRPLF/xrpl-go@latest
```

Go records the version selected by `@latest` in `go.mod`. To update an existing installation, run the same `go get` command. Minor releases of a `v0` module can include breaking changes. Review the [core changelog](https://github.com/XRPLF/xrpl-go/blob/main/CHANGELOG.md) before upgrading.

Import the packages your application uses, then run:

```bash
go mod tidy
go build ./...
```

To check the selected version:

```bash
go list -m github.com/XRPLF/xrpl-go
```

For a local checkout, run `GOWORK=off go run ./examples/wallet` from the repository root. This offline demo prints example credentials, signs two transactions and verifies both signatures. Never fund those addresses or print real credentials.

## Optional confidential helpers

The confidential module provides builders, encryption, balance decryption, commitments, and proofs. Core alone can encode, sign, and submit confidential transactions if your application supplies the encrypted fields and proofs.

Follow [Install confidential helpers](/docs/confidential/installation) for the module version, supported platforms, and native toolchain requirements. Native cryptographic operations have no pure-Go fallback.

## Next steps

- **Read ledger data:** use the [JSON-RPC client](/docs/xrpl/rpc). No wallet is needed.
- **Receive live updates:** use the [WebSocket client](/docs/xrpl/websocket).
- **Send transactions:** start with [wallets and signing](/docs/xrpl/wallet), then [Transactions](/docs/xrpl/transaction).
- **Build confidential transfers:** continue to the [builder guide](/docs/confidential/builders).
