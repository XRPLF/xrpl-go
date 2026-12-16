---
title: Confidential (unreleased)
---

### BREAKING CHANGES

#### module path

- The module path changed from `github.com/Peersyst/xrpl-go/confidential` to `github.com/XRPLF/xrpl-go/confidential`. The module now requires core `github.com/XRPLF/xrpl-go v0.4.0`. Once `confidential/v0.2.0` is published, update the imports for both modules and run `go get github.com/XRPLF/xrpl-go/confidential@v0.2.0` followed by `go mod tidy`. See the [core migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#update-the-module-path).

#### builder

- The `*transaction.Batch` returned by `BuildBatch` now uses `[]transaction.RawTransaction` for `RawTransactions`. For each wrapper, call `inner, err := wrapper.Inner()` to read the flattened transaction. See the [Batch migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#batch-rawtransactions).

#### dependencies

- Raised the minimum Go version from 1.25.13 to 1.26.12 to fix standard-library vulnerabilities in `net/http`, `net/textproto`, and `crypto/tls` (GO-2026-6603, GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6610, GO-2026-6611, GO-2026-6612, GO-2026-6613, GO-2026-6617, GO-2026-6859). Go 1.25 no longer receives security fixes, and `golang.org/x/crypto` v0.60.0 requires Go 1.26. Modules that build with Go 1.25 must upgrade Go before they use this release.

### Added

#### elgamal

- Added `DeriveKeypair(seed)` to recover a secp256k1 ElGamal keypair from any XRPL family seed, including Ed25519 seeds, without cgo. Use `errors.Is` to match `ErrInvalidSeed` for an invalid seed or `ErrInvalidKey` for a key derivation failure. Use different seeds for encryption and account signing.

#### docs

- Added guides for [confidential batches](https://xrplf.github.io/xrpl-go/docs/confidential/batch) and [cryptographic helpers](https://xrplf.github.io/xrpl-go/docs/confidential/primitives), plus a [native API reference](https://xrplf.github.io/xrpl-go/docs/confidential/mptcrypto).

### Changed

#### dependencies

- Updated `github.com/gorilla/websocket` from v1.5.3 to `v1.5.4-0.20240701034025-d67f41855da4`. The Go team withdrew [GO-2026-6278](https://pkg.go.dev/vuln/GO-2026-6278) on 2026-12-09.

#### examples

- Updated the standalone offline, RPC and WebSocket examples. Error paths now print the error and return normally instead of calling `log.Fatal`, so an example can exit with status 0 when a step fails.

#### development

- `deps/update.sh` now requires the `xrplf` Conan remote to use `https://conan.xrplf.org/repository/conan/` instead of `https://conan.ripplex.io`, and reports per-remote `conan list` errors.

### Fixed

#### builder

- `BuildBatch` now preserves an optional `LastLedgerSequence` on inner transactions supplied through `TransactionOp`. Fractional or out-of-range values return an error wrapping `ErrInvalidTransaction`. `TxnSignature` and `Signers` remain forbidden.
- `BuildBatch` now validates the flattened inner transaction before the first ledger query. For custom `BatchInnerTransaction` implementations, the flattened payload must contain a recognized transaction type other than a pseudo-transaction and a valid non-zero `Account`. Validation failures wrap `ErrInvalidTransaction`. The builder still returns `ErrBatchInnerNotSupported` for an unsupported `TxType()` and `ErrMissingAccount` for a missing `Account`.

#### dependencies

- Upgraded `golang.org/x/crypto` from v0.54.0 to v0.60.0, selected through the core v0.4.0 dependency, to include upstream security fixes (GO-2026-6303, GO-2026-6354, GO-2026-6355).
