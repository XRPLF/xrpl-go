# Changelog

This file records changes to the optional `github.com/XRPLF/xrpl-go/confidential` module, which used the `github.com/Peersyst/xrpl-go/confidential` path before `v0.2.0`.
Core transaction models, codecs, clients, and wallet signing are covered in the [core changelog](../CHANGELOG.md).

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this module follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

## [v0.1.0]

First independent release of the confidential module, tagged `confidential/v0.1.0`. Requires core `github.com/Peersyst/xrpl-go v0.3.1` or later. Existing package import paths are unchanged.

### Added

#### module

- Added a separate Go module for confidential builders and cryptography. Core does not depend on it, and core module downloads exclude its native bundles. Installing this module also selects its required core dependency.
- Added confidential examples in `confidential/examples/` and integration tests in `confidential/integration/`. See the [installation and migration guide](https://xrplf.github.io/xrpl-go/docs/confidential/installation) for application and checkout setup.

#### mptcrypto

- Added CGo bindings and vendored XRPLF `mpt-crypto` 1.0.5 libraries for Linux and macOS on amd64 and arm64. Native operations require a C/C++ toolchain and, on Linux, the zlib development library. Unsupported targets and builds with cgo disabled compile but return `ErrCgoRequired` for native operations.
- Added byte-array APIs for ElGamal encryption, ciphertext arithmetic, canonical encrypted zero, Pedersen commitments, context hashes, and zero-knowledge proof generation and verification.

#### elgamal

- Added hex-string APIs for key and blinding-factor generation, encryption, and decryption with caller-supplied search bounds.
- Added `Add()` and `Subtract()` for homomorphic ciphertext arithmetic. Subtracting a ciphertext from itself reports `ErrCiphertextArithmetic` because the result cannot be represented as a ciphertext.
- Added `EncryptCanonicalZero()` to reproduce the deterministic encrypted zero used when confidential MPT transactions initialize or reset balances.

#### commitment, proof

- Added hex-string APIs for Pedersen commitments, proof context hashes, and proof generation and verification. Context hashes bind the decoded AccountID, so equivalent classic and X-addresses produce the same context.
- Proof helpers validate participant inputs and proof sizes. Each `Generate*Proof` helper verifies its output before returning it to detect mismatched amounts or key pairs.

#### builder

- Added online `Build*` and offline `Prepare*` helpers for confidential MPT send, convert, convert-back, clawback, and inbox-merge transactions. Inputs are validated before ledger queries or proof generation, and prepared transactions are validated before return.
- Online builders check issuance capabilities and holder state using one validated ledger snapshot. `BuildSend` and `BuildConvertBack` detect open-ledger balance-version changes with `ErrStaleBalanceVersion`.
- Added `TxOptions` for sequences, Tickets, and delegation, with proofs bound to the transaction's nonce. Builders normalize classic and X-addresses and reject invalid holder roles. Send parameters support destination tags and credential IDs.
- Added `BuildClawback()` to derive the clawback amount from the holder's issuer-encrypted balance. The decryption search is bounded by `BalanceRange` and the issuance's confidential outstanding amount. Offline `PrepareClawback()` accepts a caller-supplied amount.
- Added `BuildBatch()` to assemble two to eight ordered operations using predicted balances and versions from one validated ledger snapshot. It resolves inner nonces before generating proofs and supports only `tfAllOrNothing`. Outer fee autofill and signing remain with the caller.
- Added `ConvertOp`, `ConvertBackOp`, `SendOp`, `MergeInboxOp`, `ClawbackOp`, and `TransactionOp` for Batch assembly. `IsSupportedInnerTransactionType()` identifies supported ordinary inner transactions. See the [builders guide](https://xrplf.github.io/xrpl-go/docs/confidential/builders) for nonce rules and restrictions.
- Added `GetSpendingBalance()` to read and decrypt a holder's spendable confidential balance through either client. It excludes the inbox, returns zero when no spending ciphertext is present, and bounds decryption by `BalanceRange` and the issuance's confidential outstanding amount.

#### development

- Added workspace support, separate confidential test and lint targets, and no-cgo fallback checks. Root `./...` commands do not include this module.
- Added confidential CI checks, localnet integration coverage, and native tests on Linux and macOS for amd64 and arm64. Native dependency updates use a separate `mpt-crypto` workflow.
- Added independent releases using `confidential/vX.Y.Z` tags and this changelog. Release checks use published core dependencies with `GOWORK=off`.

#### docs

- Added confidential installation and API guides, plus offline, RPC, and WebSocket examples. The builders guide covers standalone operations, Batch assembly, balance reading, autofill, and signing.
