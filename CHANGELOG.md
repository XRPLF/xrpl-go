# Changelog

All notable changes to the core library are documented in this file.
See the [confidential module changelog](confidential/CHANGELOG.md) for cryptography and builder changes.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v0.4.0]

**The same mnemonic can now produce a different wallet address.** If you use `wallet.FromMnemonic`, compare the derived address with the one you funded before signing. See the [mnemonic recovery guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#wallet-mnemonics).

### BREAKING CHANGES

#### module path

- The module path changed from `github.com/Peersyst/xrpl-go` to `github.com/XRPLF/xrpl-go`. Versions through `v0.3.1` remain available at the old path. To migrate to `v0.4.0`, update your imports and run `go get github.com/XRPLF/xrpl-go@v0.4.0` followed by `go mod tidy`. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#update-the-module-path).

#### binary-codec

- `types.UInt8`, `types.UInt16`, `types.PermissionValue` and `types.STArray` now hold private definitions. Assignments from `struct{}{}` and generic constraints on `~struct{}` no longer work for these types. Use typed literals such as `types.UInt8{}`. Existing typed literals still compile.
- Changed `definitions.Definitions.Fields` from the unexported `fieldInstanceMap` type to `map[string]*FieldInstance` and removed the `github.com/ugorji/go/codec` dependency; `&defs.Fields` no longer implements `codec.Selfer` (`CodecEncodeSelf`/`CodecDecodeSelf`). Decode full definitions JSON documents with `definitions.LoadDefinitions` instead.
- The layout of `definitions.Definitions` changed with new exported and unexported fields, so existing non-empty unkeyed struct literals no longer compile; use keyed literals or `definitions.LoadDefinitions`. Loaded definitions are read-only for type-code reverse lookups: `GetTransactionTypeNameByTransactionTypeCode` and `GetLedgerEntryTypeNameByLedgerEntryTypeCode` use indexes built at load time, so mutating `TransactionTypes` or `LedgerEntryTypes` in place leaves those two lookups stale instead of rescanning as v0.3.1 did; a copied `Definitions` value falls back to scanning. Other lookups, such as transaction results, delegatable permissions, and field headers, still read their maps directly.
- `types.SerializedType.ToJSON` and all concrete decoders now take a `types.DecodeContext` instead of `...int`. This also changes the promoted methods on `Hash160`, `Hash192` and `Hash256`. Pass `types.DecodeContext{}` for a root object or a fixed-width value, `types.DecodeContext{Length: &n}` for a length-prefixed value, or set `FieldName` for a field-specific UInt64 representation. Implementations of `SerializedType` must update their method signature. `Currency.ToJSON` now always reads 20 bytes and ignores `Length` (`types.ErrMissingCurrencyLengthOption` is deprecated), and `Vector256.ToJSON` returns `types.ErrNoLengthPrefix` instead of panicking when `Length` is nil.
- `Encode`, `EncodeBytes`, `EncodeForSigning`, `EncodeForSigningBytes`, `EncodeForSigningCounterparty`, `EncodeForSigningSponsor`, `EncodeForMultisigning`, `EncodeForMultisigningCounterparty`, `EncodeForMultisigningSponsor`, and `STObject.FromJSON` reject unknown fields at the top level and in nested `STObject` and `STArray` values, matching `xrpld`'s `STParsedJSON`. In v0.3.1, `Encode` and the signing helpers silently dropped unknown top-level fields. `STObject.FromJSON` already rejected them. Signing helpers now also check skipped non-signing containers supplied as `map[string]any`, `[]any`, or `[]map[string]any`. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#strict-binary-codec-encoding-and-decoding).
- `Decode`, `DecodeBytes`, and `STObject.ToJSON` now reject duplicate fields (`types.ErrDuplicateField`), top-level end markers and object end markers used as array elements (`types.ErrUnexpectedEndMarker`), and missing end markers in nested objects and arrays (`types.ErrMissingEndMarker`). Direct calls to `STArray.ToJSON` always require `ArrayEndMarker`. This is deliberately stricter than `xrpld`, which requires it only for nested arrays.
- Currency encoding across `types.EncodeIssuedCurrencyCode`, `types.Currency.FromJSON`, and `PathSet` now accepts only 3-character standard ASCII codes or 40-character hex strings (matching `xrpld` and `xrpl.js`), rejecting legacy 42-character `0x`-prefixed currency codes with `*types.InvalidCodeError` (wrapping `types.ErrInvalidCurrency`). Issued currency encoding (`types.EncodeIssuedCurrencyCode` and issued `Amount`) also rejects the all-zero 40-character XRP hex code (`0000000000000000000000000000000000000000`), and `Currency.FromJSON` rejects the reserved ISO-encoded XRP code (`0000000000000000000000005852500000000000`), matching `xrpld`.
- `types.Hash128.ToJSON` now returns `""` instead of `"00000000000000000000000000000000"` when decoding 16 zero bytes (such as a cleared `EmailHash`), matching `xrpl.js` and `xrpl-py`.
- Removed `types.XChainBridge` and all XChain protocol definitions (XChain ledger entry types, transaction types, fields, flags, and format entries) from `definitions.json` while keeping the `tecXCHAIN_*` and `temXCHAIN_*` result codes. Encoding or decoding XChain transactions or ledger entries (by name or numeric code) now returns an error. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#xchainbridge-removal).
- `Encode` now validates `TransactionType` and `LedgerEntryType` against their respective tables in `definitions.json`, rejecting unknown numeric codes (including codes absent from the embedded snapshot), negative sentinel entries such as `"Invalid"`, cross-table enum names, and string values in ordinary `UInt16` fields. `definitions.GetTransactionTypeCodeByTransactionTypeName`, `GetLedgerEntryTypeCodeByLedgerEntryTypeName`, and their reverse lookup methods now return `NotFoundError` / `NotFoundErrorInt` for negative sentinel entries such as `"Invalid"` (previously `-1, nil` / `"Invalid", nil`). `types.UInt16.FromJSON` now accepts numeric values in `[0, 65535]` only; use `definitions.Get().ResolveTransactionType` or `ResolveLedgerEntryType` (or `binarycodec.Encode`) for enum names.

#### dependencies

- Raised the minimum Go version from 1.25.13 to 1.26.12 to fix standard-library vulnerabilities in `net/http`, `net/textproto`, and `crypto/tls` (GO-2026-6603, GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6610, GO-2026-6611, GO-2026-6612, GO-2026-6613, GO-2026-6617, GO-2026-6859). Go 1.25 no longer receives security fixes, and `golang.org/x/crypto` v0.60.0 requires Go 1.26. Modules that build with Go 1.25 must upgrade Go before they use this release.

#### examples

- Removed the importable `examples/clients` package. Create clients with `rpc.NewClient` or `websocket.NewClient`. To replace `clients.SubmitTxBlobAndWait`, flatten the transaction, call `client.Autofill`, sign with `Wallet.Sign`, and pass the signed blob to `client.SubmitTxBlobAndWait`.

#### xrpl/ledger-entry-types

- `AMM` and `AuctionSlot` now implement `json.Unmarshaler` to decode `LPTokenBalance` and `Price`, respectively. If you embed either type anonymously, its promoted `UnmarshalJSON` method skips sibling fields. Use a named field such as `AMM ledger.AMM` for nested JSON, or implement `UnmarshalJSON` on the wrapper for flat JSON.
- Added fields to `AMM`, `Delegate`, `DepositPreauthObj`, `DirectoryNode`, `Escrow`, `FeeSettings`, `LoanBroker`, `MPToken`, `MPTokenIssuance`, `Oracle`, `PayChannel`, and `SignerList`. Existing non-empty unkeyed struct literals for these types no longer compile. Use keyed literals instead.
- Added `AuthorizeCredentials` (`types.AuthorizeCredentialList`, a slice) to `DepositPreauthObj` and marked `Authorize` with `omitempty`; the new slice field makes `DepositPreauthObj` non-comparable in Go (`a == b` no longer compiles and `any(a) == any(b)` panics at runtime). Use `reflect.DeepEqual` or field-by-field comparison instead.
- Changed `FeeSettings.ReferenceFeeUnits`, `FeeSettings.ReserveBase`, and `FeeSettings.ReserveIncrement` from `uint32` to `*uint32` with `omitempty` so absent post-`XRPFees` fields remain distinct from explicit `0`.
- Moved `NFToken` from `xrpl/transaction/types` to `xrpl/ledger-entry-types`, changed `NFTokenPage.NFTokens` from `[]types.NFToken` to `[]NFTokenWrapper` to match the xrpld wire format `[{"NFToken": {"NFTokenID": ..., "URI": ...}}]`, and marked `NFToken.NFTokenURI` with `omitempty`.
- Changed `Loan.OverpaymentFee` from `*types.XRPLNumber` to `*uint32` to match xrpld's `UInt32` JSON number encoding and `LoanSet.OverpaymentFee`.
- Removed `PermissionedDomain.Fee`, which is a transaction-only field not present on the ledger entry.
- Removed the unused `ErrUnsupportedLedgerObjectType` sentinel. No function returned it.
- Changed `AMM.LedgerEntryType` from `string` to `EntryType` to match all other ledger entry structs.
- Removed `Bridge`, `XChainOwnedClaimID`, `XChainOwnedCreateAccountClaimID`, their attestation and proof types (`XChainClaimProofSig`, `XChainClaimAttestation`, `XChainCreateAccountProofSig`, `XChainCreateAccountAttestation`), their `EntryType` constants (`BridgeEntry`, `XChainOwnedClaimIDEntry`, `XChainOwnedCreateAccountClaimIDEntry`), and their `EmptyLedgerObject` cases because `xrpld` removed `XChainBridge` (XRPLF/rippled#8255).

#### xrpl/queries

- Embedding `path/types.BookOffer`, `server.FeatureResponse`, or `transactions.TxResponse` (v1 and v2) anonymously now promotes `UnmarshalJSON`, which can silently skip sibling fields. A defined type removes the SDK methods. To preserve both SDK decoding and sibling fields, [decode the two parts separately](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#embedded-json-methods).
- When marshaling responses, `encoding/json` now omits some fields that previously appeared as zero, an empty string, an empty object, or `null`. Update consumers that require these keys to be present.
  - In v1 and v2, this affects `account.CurrenciesResponse.LedgerIndex`, `account.NoRippleCheckResponse.LedgerCurrentIndex` and `NoRippleCheckResponse.Transactions`, `account.TransactionsResponse.Limit`, `account.Transaction.Tx` and `TxBlob`, `Meta` on `account.Transaction`, `clio.NFTHistoryTransactions` and `transactions.TxResponse`, `LedgerHash` and `LedgerIndex` on both `ledger.Response` and `ledger.DataResponse`, `ledger.DataResponse.Marker`, `ledger/types.BaseLedger.CloseTimeHuman`, and `transactions.TxResponse.Date` and `LedgerIndex`.
  - In v1, this also affects `account.Transaction.LedgerIndex`, `clio.NFTHistoryTransactions.LedgerIndex`, `ledger/types.QueueData.Tx`, and `transactions.TxResponse.Hash`.
  - In v2, this also affects `CloseTimeISO`, `Hash` and `LedgerHash` on `account.Transaction`.
  - Other affected fields include `oracle.GetAggregatePriceResponse.LedgerCurrentIndex`, `server/types.ClosedLedgerState.Age`, and `server/types.FeatureStatus.Name`.
- Added request and response fields to existing structs across `xrpl/queries/account`, `clio`, `ledger`, `nft`, `oracle`, `path`, `server`, `subscription`, and `transactions` (including embedding `common.BaseRequest` in `transactions.EntryRequest`). Existing non-empty unkeyed positional struct literals for these types no longer compile. Use keyed literals instead.
- Removed redundant custom `MarshalJSON` methods from `amm.InfoRequest`, `ledger.EntryRequest`, `server.DefinitionsRequest`, and `transactions.SimulateRequest`, so these request types no longer implement `json.Marshaler`. Call `json.Marshal(req)` instead of `req.MarshalJSON()`.
- In v1 and v2, `account_tx`, `nft_history`, and `tx` now decode numbers in dynamic transaction and metadata maps as `json.Number`. Existing type assertions to `float64` can panic. For `Sequence`, use `seq, ok := typecheck.ToUint32(tx["Sequence"])` and check `ok`.

#### xrpl/queries/account

- Changed `InfoResponse.QueueData` (v1 & v2) from `types.QueueData` to `*types.QueueData`, `QueueData.AuthChangeQueued` from `bool` to `*bool`, and `QueueData.MaxSpendDropsTotal` from `types.XRPCurrencyAmount` to `*types.XRPCurrencyAmount`, so absent fields remain distinct from zero/false and an empty `queue_data: {"txn_count": 0}` is preserved.
- Changed `Transaction.Meta` (v1 & v2) from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder` so expanded `account_tx` responses preserve synthetic fields (`NFTokenID`, `NFTokenIDs`, `OfferID`, `MPTIssuanceID`). Call `tx.Meta.AsTxObjMeta()` where a `transaction.TxObjMeta` or `transaction.TxMeta` is required.
- `Transaction` (v2) and `v1/types.AccountData` now implement `json.Unmarshaler`, and `v1.Transaction` now implements `json.Unmarshaler` and `json.Marshaler`. Anonymously embedding them (or pointers to them) promotes these methods. Decode the SDK type and sibling fields separately to preserve custom decoding.
- `TransactionsRequest.Validate` (v1 & v2) now uses `types.ValidateTransactionsRequest` to reject empty `Account` (`ErrNoAccountID`, now aliased to `types.ErrNoAccountID`), reversed `LedgerIndexMin`/`LedgerIndexMax` bounds (`common.ErrInvalidLedgerRange`), conflicting point selector plus range (including `-1` bounds) on v2 (`common.ErrLedgerSelectorAndRange`), invalid `Delegate.DelegateFilter` values (`types.ErrInvalidDelegateFilter`), and malformed non-empty `Delegate.CounterParty` addresses (`types.ErrInvalidDelegateCounterParty`).

#### xrpl/queries/clio

- Renamed v2 `NFTHistoryTransactions.Tx` (`json:"tx,omitempty"`) to `TxJSON` (`json:"tx_json,omitempty"`) to match Clio's API v2 wire format, and changed `NFTHistoryTransactions.Meta` (v1 & v2) from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder`.
- Changed `NFTHistoryRequest.LedgerIndexMin` and `LedgerIndexMax` (v1 & v2) from `uint` to `int` so Clio's `-1` open-bound sentinel can be represented.
- Changed `NFTsByIssuerRequest.NftTaxon` and `NFTsByIssuerResponse.NFTokenTaxon` from `uint32` to `*uint32` so explicit taxon `0` is distinct from absent, and removed `omitempty` from `types.NFToken.URI`.
- Changed the JSON tag on `NFTInfoResponse.NFTokenSequence` (v1 & v2) and `types.NFToken.NFTokenSequence` from `nft_sequence` to `nft_serial`.
- `NFTHistoryTransactions` (v1 & v2) now implement `json.Unmarshaler` (and v1 `NFTHistoryTransactions` implements `json.Marshaler`). Anonymously embedding them promotes these methods. Decode the SDK type and sibling fields separately to preserve binary metadata.
- `NFTHistoryRequest.Validate` (v1 & v2) now rejects unsupported Clio ledger names `current`/`closed` and typed nil ledger pointers (`common.ErrUnsupportedClioLedgerSpecifier`), bounds below `-1` or reversed bounds (`common.ErrInvalidLedgerRange`), and combining any point ledger selector (including `common.Validated`) with a concrete range (`types.ErrNFTHistoryLedgerAndRange`, wrapping `common.ErrLedgerSelectorAndRange`). `NFTsByIssuerRequest.Validate` now rejects unsupported Clio ledger specifiers (`common.ErrUnsupportedClioLedgerSpecifier`).

#### xrpl/queries/ledger

- Removed the `Bridge`, `BridgeAccount`, `XChainOwnedClaimID`, and `XChainOwnedCreateAccountClaimID` selectors from `EntryRequest`, their selector types (`BridgeSelector`, `XChainOwnedClaimIDSelector`, `XChainOwnedClaimIDSelectorFields`, `XChainOwnedCreateAccountClaimIDSelector`, `XChainOwnedCreateAccountClaimIDSelectorFields`), and `ErrInvalidBridgeSelector`.
- Changed `Response.Ledger` (v1 & v2) from `BaseLedger` to `*BaseLedger` (omitted when the server returns a default `closed`/`open` pair instead of a selected ledger) and `Response.Validated` (v1 & v2) from `bool` to `*bool`.
- Changed v2 `DataResponse.LedgerIndex` from `string` to `common.LedgerIndex` to match xrpld's numeric `ledger_index`.
- Changed `BaseLedger.AccountState` (v1 & v2) from `[]ledger.FlatLedgerObject` to `[]any` and v1 `QueueData.Tx` from `transaction.FlatTransaction` to `any` so unexpanded string IDs and hashes decode without error, and removed v2 `QueueData.Tx` (API v2 emits item-level `hash`/`tx_json`/`tx_blob` instead).
- `v1/types.State` is now a type alias for `types.State` (`type State = ledgertypes.State`). Remove duplicate cases from type switches that distinguish them.
- `types.State` now implements `json.Unmarshaler` and `json.Marshaler` (rejecting empty string `"data": ""` with `types.ErrInvalidStateField`), using `json.Decoder.UseNumber` for dynamic ledger objects. Anonymously embedding `types.State` promotes these methods. For flat wrappers, decode the state and sibling fields separately to preserve `LedgerObject`.

#### xrpl/queries/oracle

- Renamed `GetAggregatePriceRequest.TrimThreshold` (`json:"trim_threshold,omitempty"`) to `TimeThreshold` (`json:"time_threshold,omitempty"`) and changed its type from `uint32` to `*uint32` to match `xrpld` and XLS-47 while allowing explicit `0` to be sent (on Clio, `0` filters to the latest timestamp; on `xrpld`, `0` disables time filtering).
- `GetAggregatePriceRequest.Validate` now checks required `BaseAsset`/`QuoteAsset`, 1 to 200 valid `Oracles` entries (validating `OracleDocumentID` as a `uint32` integer or decimal string), and `Trim <= 25`.

#### xrpl/queries/path

- Removed `types.BookOfferCurrency`; `BookOffersRequest.TakerGets` and `TakerPays` (v1 & v2) now use `ledger.Asset`.
- Changed `BookOffersResponse.Validated` (v1 & v2) from `bool` to `*bool` with `omitempty` so omitted Clio fields remain distinct from explicit `false`.
- Changed `types.BookOffer.TakerPays`, `TakerGets`, `TakerPaysFunded`, and `TakerGetsFunded` from `any` to `types.CurrencyAmount`, implemented `BookOffer.UnmarshalJSON`, and added `AdditionalBooks` (`[]ledger.Book`, making `BookOffer` non-comparable in Go).
- Changed `BookOffersRequest.LedgerIndex` (v1 & v2) from `common.LedgerIndex` to `common.LedgerSpecifier`. Omit the selector with `nil`. A numeric zero now sends `0`. For saved requests, [decode the selector explicitly](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#book-offers-and-ledger-selectors). Updated `BookOffersRequest.Validate` to reject conflicting MPT and currency/issuer selectors (`common.ErrConflictingBookAsset`), invalid book assets (`common.ErrInvalidBookAsset`), and identical book sides (`common.ErrIdenticalBookAssets`).
- Changed `FindResponse.Status` (v1 & v2) from `bool` to `string`. On success, xrpld can return `"success"` in `result.status` or omit the field.
- Changed `types.RippleAlternative` to a type alias for `types.Alternative` (`type RippleAlternative = Alternative`) so convert-all `ripple_path_find` responses expose per-alternative `DestinationAmount`. Remove duplicate cases from type switches that distinguish them.
- Changed `FindCreateRequest.Paths` (v1 & v2) from `[]transaction.PathStep` to `[][]transaction.PathStep` so each path can contain multiple steps.
- Added the `Credentials` slice (`txtypes.CredentialIDs`) to `DepositAuthorizedRequest` and `DepositAuthorizedResponse` (v1 & v2). These structs are no longer comparable.

#### xrpl/queries/server

- Changed `FeatureResponse` from `map[string]types.FeatureStatus` to a struct (`Features`, `Majority *uint32`, `LedgerHash`, `LedgerIndex`, `Validated *bool`) implementing `json.Unmarshaler` and `json.Marshaler`. Decoding places 64-hex amendment entries in `Features`, accepts known envelope fields, and ignores unknown non-amendment keys; malformed envelope fields and invalid amendment values return `ErrInvalidFeatureResponse`. Encoding rejects non-64-hex amendment keys with `ErrInvalidFeatureResponse`.
- Changed `types.State.ValidatorListExpires` from `string` to `*uint32` to match xrpld's machine-readable `server_state` response, and removed `types.State.UnmarshalJSON`. Use `json.Unmarshal` with a JSON number. Omitted fields now keep previous values on a reused state. [Decode each observation into a fresh state](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#server-features-and-expiry) and convert quoted numbers in saved responses.

#### xrpl/queries/subscription

- `types.OrderBookStream` is now a type alias for `types.TransactionStream` (`type OrderBookStream = TransactionStream`). Remove duplicate `OrderBookStream` cases from type switches that already handle `TransactionStream`.
- Changed `Meta` on `types.TransactionStream` (and its alias `types.OrderBookStream`), `v1/types.TransactionStream`, and `v1/types.OrderBookStream` from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder` so stream notifications preserve synthetic metadata IDs.
- `types.TransactionStream` (and its alias `types.OrderBookStream`) now implements `json.Unmarshaler`. Numbers in the transaction map decode as `float64` for both `tx_json` and `transaction` payloads. Anonymously embedding `TransactionStream` or `OrderBookStream` (or pointers to them) in a wrapper struct promotes `UnmarshalJSON`, which prevents sibling fields from decoding and returns `*json.InvalidUnmarshalError` when an embedded pointer is `nil`. Embed a defined type (not a type alias), such as `type Fields types.TransactionStream`, to keep standard struct decoding for sibling fields.
- Changed `types.OrderBook.TakerGets`/`TakerPays` (v1 & v2) and `UnsubscribeOrderBook.TakerGets`/`TakerPays` (v1 & v2) from `types.IssuedCurrencyAmount` to `ledger.Asset` to support MPT book selectors, marked `types.OrderBook.Taker` with `omitempty`, removed `omitzero` from `UnsubscribeOrderBook.TakerGets`/`TakerPays`, and updated `Request.Validate` and `UnsubscribeRequest.Validate` (v1 & v2) to validate every book pair (`common.ErrConflictingBookAsset`, `common.ErrInvalidBookAsset`, `common.ErrIdenticalBookAssets`) with `books[i]` and side context.
- Changed `Response.Offers` (v1 & v2) from `[]ledger.Offer` to `[]pathtypes.BookOffer` to preserve the funded and owner-funds snapshot fields; `TakerGets`, `TakerPays`, `TakerGetsFunded`, and `TakerPaysFunded` are `types.CurrencyAmount`, while `OwnerFunds` remains a `string`.

#### xrpl/queries/transactions

- Removed v2 `EntryResponse.Metadata` in favor of `Meta` (`transaction.TxMetadataBuilder`, `json:"meta,omitzero"`), matching xrpld and Clio API v2 responses and `TxResponse.Meta`, and changed v1 `EntryResponse.Metadata` from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder` (keeping `json:"metadata"`).
- Changed the JSON tag on v1 `TxResponse.CtID` from `ct_id` to `ctid`, implemented `UnmarshalJSON`/`MarshalJSON` on v1 `TxResponse` to place JSON transaction fields at the response root and binary payloads under string `"tx"`/`"meta"`, and implemented `UnmarshalJSON` on v2 `TxResponse`.
- `TxRequest.Validate` (v1 & v2) now rejects a nil receiver and requires exactly one of `Transaction` or `CTID` (`ErrInvalidTxRequest`). An empty `Transaction` is now omitted from JSON for CTID lookups. The hash must be `"0"` or 64 hexadecimal characters (`common.ErrInvalidTxHash`). A CTID must have 16 hexadecimal characters starting with `C` or `c` (`common.ErrInvalidCTID`). When both ledger bounds are positive, `max_ledger - min_ledger` must be between 0 and 1000 inclusive (`common.ErrInvalidLedgerRange`, `common.ErrExcessiveTxLedgerRange`).

#### xrpl/rpc, xrpl/websocket

- Removed `SetAPIVersion(int)` from `rpc.APIVersionRequest` (and therefore `rpc.XRPLRequest`) so it matches `websocket/interfaces.Request`, because `rpc.Client` now injects `api_version` into the serialized payload without mutating caller requests (`common.BaseRequest.SetAPIVersion` remains for concrete request types).
- Removed `ErrLastLedgerSequenceFieldMustBeAbsent` because inner `Batch` transactions may now include `LastLedgerSequence`, matching `xrpld`. Client `Autofill` and unsigned `SubmitTx` now enforce the same stateless `Batch` rules before issuing network requests (2 to 8 inner transactions, recognized non-`Batch` inner `TransactionType`, `TfInnerBatchTxn`, valid inner `Fee`/`SigningPubKey`/`LastLedgerSequence`, no `TxnSignature`/`Signers`, and inner `Payment` `DeliverMax` normalization), rejecting invalid batches before pricing or signing. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#batch-transactions).
- `rpc.XRPLResponseWarning` and `websocket.ResponseWarning` are now type aliases for `xrpl/queries/common.ResponseWarning` (shared with `xrpl/queries/subscription/types.ResponseWarning`). Remove duplicate cases from type switches that distinguish them.
- `SubmitTx`, `SubmitTxBlob`, `SubmitTxAndWait`, `SubmitTxBlobAndWait`, and `SubmitMultisigned` now reject a standalone `LoanSet` with a missing or structurally incomplete `CounterpartySignature` (`ErrLoanSetMissingCounterpartySignature`, including rejecting `SigningPubKey` alongside `Signers` under `fixCleanup3_5_0`) before network access, autofill, signing, or encoding, enforce canonical multisigner list rules (1..32 unique non-zero classic accounts in strict ascending `AccountID` order) on the transaction's top-level `Signers` and a standalone `LoanSet`'s `CounterpartySignature.Signers` (not `SponsorSignature.Signers` or `BatchSigners[].Signers`), and reject forbidden nested `CounterpartySignature`/`SponsorSignature` fields on inner `Batch` transactions.

#### xrpl/testutil/integration

- `DecodeLedgerObject[T]` now requires `*T` to implement `ledger.Object`. Use `DecodeLedgerObject[ledger.AccountRoot]` in place of `DecodeLedgerObject[*ledger.AccountRoot]`. The helper fails the test if `LedgerEntryType` is missing or does not match the model.

#### xrpl/transaction

- `AMMBid`, `AMMCreate`, `AMMDeposit`, `AMMWithdraw`, `CheckCash`, `CheckCreate`, `LoanBrokerCoverClawback`, `LoanBrokerCoverDeposit`, `LoanBrokerCoverWithdraw`, `LoanPay`, `NFTokenAcceptOffer`, `NFTokenCreateOffer`, `NFTokenMint`, `OfferCreate`, `Payment`, `TrustSet`, `VaultClawback`, `VaultDeposit`, and `VaultWithdraw` now implement `json.Unmarshaler` to decode `types.CurrencyAmount` fields. Decoding a JSON object replaces the whole transaction on success and ignores `json.Decoder.DisallowUnknownFields`. If you embed one of these types anonymously, its promoted `UnmarshalJSON` method skips sibling fields. Use a named field such as `Payment transaction.Payment` for nested JSON, or implement `UnmarshalJSON` on the wrapper for flat JSON.
- Added `DomainID` to `LoanBrokerSet`. Unkeyed positional `LoanBrokerSet{...}` struct literals must be updated to keyed literals or include the new ninth field.
- Added `MPTIssuanceID` (`mpt_issuance_id`) to `PathStep`. Unkeyed positional `PathStep{...}` struct literals must be updated to keyed literals or include the new fourth field.
- Changed `AMMClawback.Asset2` from `types.CurrencyAmount` to required `ledger.Asset` (always included in `Flatten()` and validated with `IsAsset` in `Validate()`) to match xrpld's required `Asset2` `Issue` field and the other `AMM*` transaction structs (`AMMClawback.Asset` remains `types.IssuedCurrency`).
- Changed `TrustSet.QualityIn` and `TrustSet.QualityOut` from `uint32` to `*uint32` so callers can encode an explicit `0` to clear a quality on the ledger while `nil` omits the field. Update callers setting `QualityIn` or `QualityOut` to pass a `*uint32` pointer (for example, `new(uint32(100))`). If you migrate a `uint32` variable to a pointer, pass `nil` when the value is `0` and you want to leave the quality unchanged. A pointer to `0` clears it.
- Removed `ErrOracleProviderLength`. `OracleSet.Validate()` now returns `ErrOracleProviderInvalid` for a `Provider` that is too long or not hex. Replace `errors.As` checks on `ErrOracleProviderLength` with `errors.Is(err, ErrOracleProviderInvalid)`.
- `OracleSet.Validate()` now rejects a `LastUpdateTime` before the Ripple Epoch (`946684800` Unix seconds), including the zero value (`0`), with `ErrOracleLastUpdateTimeInvalid`. Callers and test fixtures that previously left `LastUpdateTime` unset must now set a Unix timestamp on or after `946684800`.
- Validation of non-`Account` address fields no longer returns `ErrInvalidAccount`, which is now reserved for `BaseTx.Account`. Callers that match these cases with `errors.Is(err, ErrInvalidAccount)` must update to the field-specific error: `LoanSet.Counterparty` returns the new `ErrLoanSetCounterpartyInvalid`, `MPTokenAuthorize.Holder` and `MPTokenIssuanceSet.Holder` return `ErrInvalidHolder`, `AMMBid.AuthAccounts[].AuthAccount.Account` returns the new `ErrAMMInvalidAuthAccount`, and `SignerListSet.SignerEntries[].SignerEntry.Account` returns the new `ErrInvalidSignerAccount`.
- Changed the JSON tag on `Balance.Value` from `json:"amount"` to `json:"value"`, matching xrpl.js `getBalanceChanges` output.
- Moved `RawTransaction` from `xrpl/transaction/types` to `xrpl/transaction` and changed `Batch.RawTransactions` from `[]types.RawTransaction` to `[]transaction.RawTransaction`, wrapping `FlattenableTx` instead of `map[string]any`. Pass concrete transaction pointers (such as `*transaction.Payment`, `*transaction.OfferCreate`, or `*transaction.LoanSet`) so `Batch.Validate` runs inner Batch envelope, sponsorship, and concrete type-specific validation (wrapping typed inner errors with `types.ErrBatchInnerTransactionInvalid` and the `RawTransactions[i]` index). `FlatTransaction` remains accepted for pre-flattened or unmodeled transactions, where `RawTransaction.Validate` now requires a recognized `TransactionType` (name or numeric code in `definitions.json`) and a valid non-zero `Account`, accepts integral numeric `Flags` (including JSON-decoded floats), and checks inner Batch envelope and sponsorship rules. `RawTransaction.MarshalJSON` serializes the flattened wire form, so an `UnmarshalJSON` round trip always produces a `FlatTransaction` and loses the concrete type and its type-specific validation. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#batch-rawtransactions).
- `DIDSet.Validate()` now rejects non-hex, odd-length, or oversized (`> 256` bytes) `Data`, `DIDDocument`, and `URI` values.
- `AccountSet.Validate()` now rejects non-hex, odd-length, or oversized (`> 256` bytes) `Domain`, non-empty `EmailHash` other than 32 hex chars, and non-empty `MessageKey` other than a 33-byte hex public key (`02`/`03`/`ED` prefix).
- `PermissionedDomainDelete.Validate()` and `PermissionedDomainSet.Validate()` now reject invalid or all-zero 64-char hex `DomainID` values.
- `AMMDeposit.Validate()` now rejects non-issued, incomplete, zero, or negative `LPTokenOut` values and rejects `TradingFee` above `1000` or nonzero without `TfTwoAssetIfEmpty`. `AMMWithdraw.Validate()` skips `LPTokenIn` validation when the field is omitted unless `TfLPToken` or `TfOneAssetLPToken` is set, and rejects non-issued, incomplete, zero, or negative `LPTokenIn` values when present.
- `DepositPreauth.Validate()`, `PermissionedDomainSet.Validate()`, and `CredentialType.IsValid()` (used by `CredentialCreate`, `CredentialAccept`, and `CredentialDelete`) now reject odd-length `CredentialType` values. `DepositPreauth.Validate()` now rejects credential lists with more than 8 entries, while `PermissionedDomainSet.Validate()` keeps its existing 10-entry limit; both now reject invalid, zero, or tagged X-address issuers and canonical `(AccountID, CredentialType)` duplicates (the 10-entry limit and basic per-entry validation existed in v0.3.1, but duplicate comparison now uses decoded account IDs and case-insensitive credential types).
- `FlatTransaction.TxType()` now resolves `TransactionType` against `definitions.json` (accepting valid numeric codes and returning `""` for unrecognized or retired names such as `"Invalid"` or removed XChain types). As a result, `FlatTransaction.RequireTransactionType()` and client `Autofill` reject unrecognized transaction type strings with `ErrTransactionTypeMissing`. Sponsor-field parsing now resolves numeric `TransactionType` codes through `definitions.json` and rejects unrecognized or retired names with `ErrInvalidTransactionType`.
- `IsMPTCurrency` now requires a 24-byte (48-hex-character) `MPTIssuanceID` (and accepts `*types.MPTCurrencyAmount` while rejecting typed nil pointers).
- `LoanSet`, `LoanBrokerSet`, `VaultCreate`, and `VaultSet` now treat every non-nil string, number, or data pointer as present (`nil` omits the field; non-nil pointers including `""` are emitted by `Flatten()` and validated by `Validate()`, matching `json.Marshal` and `xrpld`; `LoanSet.Data` still permits explicit `""` and `LoanBrokerSet.Data` still permits `""` to clear metadata on update). `VaultSet.Validate()` now rejects all-zero `VaultID`, empty or odd-length `Data`, and empty updates (`ErrVaultSetEmptyUpdate`), and `VaultCreate.Validate()` rejects odd-length `MPTokenMetadata`. Under `fixCleanup3_5_0`, `VaultCreate.Validate()` rejects `AssetsMaximum` values outside the representable range of `Asset`, and `LoanSet.Validate()` rejects `OverpaymentInterestRate + OverpaymentFee >= 100000` when `TfLoanOverpayment` is set (`ErrLoanSetOverpaymentRateSumTooHigh`).

#### xrpl/transaction/types

- Renamed `CurrencyAmount.IsZero()` (and concrete `IssuedCurrencyAmount.IsZero()`, `XRPCurrencyAmount.IsZero()`, `MPTPlainAmount.IsZero()`, and `MPTCurrencyAmount.IsZero()`) to `IsZeroAmount()`. Go's `encoding/json` `omitzero` tag invokes any `IsZero() bool` method on a struct, which caused unset `IssuedCurrencyAmount{}` fields tagged `json:",omitzero"` (such as `AMMWithdraw.LPTokenIn` and `AMMClawback.Amount`) to serialize as `{}` while dropping explicit `"0"` amounts. Update callers and custom `CurrencyAmount` implementations from `IsZero()` to `IsZeroAmount()`.

#### xrpl/transaction, xrpl/transaction/types

- Removed the eight XChain transactions (`XChainAccountCreateCommit`, `XChainAddAccountCreateAttestation`, `XChainAddClaimAttestation`, `XChainClaim`, `XChainCommit`, `XChainCreateBridge`, `XChainCreateClaimID`, `XChainModifyBridge`), their `TxType` constants, `TfClearAccountCreateAmount`, `types.XChainBridge`, `types.FlatXChainBridge`, and the XChain-only validation error sentinels (`ErrMissingXChainClaimID`, `ErrInvalidXChainClaimID`, `ErrInvalidAttestationRewardAccount`, `ErrInvalidAttestationSignerAccount`, `ErrInvalidOtherChainSource`, `ErrInvalidPublicKey`, `ErrInvalidWasLockingChainSend`, `ErrInvalidXChainAccountCreateCount`, and `types.ErrInvalidIssuingChainDoorAddress`, `types.ErrInvalidIssuingChainIssueAddress`, `types.ErrInvalidLockingChainDoorAddress`, `types.ErrInvalidLockingChainIssueAddress`). `ErrInvalidDestinationAddress` remains because `AccountDelete` uses it.

#### xrpl/wallet

- `FromMnemonic(mnemonic)` is now `FromMnemonic(mnemonic, opts)`. It takes `*MnemonicOptions` for a custom BIP32 derivation path or `MasterAddress` and returns `(Wallet, error)` by value instead of `(*Wallet, error)`. Pass `nil` for the defaults and use `&w` where a `*wallet.Wallet` is required.
- `FromMnemonic` applies NFKD normalization before validation and derivation, matching xrpl.js. Compatibility spaces such as non-breaking spaces now produce the same address as single ASCII spaces. Other noncanonical whitespace is rejected.
- `FromMnemonic` now uses 32-byte BIP32 hardened derivation via `github.com/bsv-blockchain/go-sdk` v1.7.12. If an intermediate hardened private key starts with a zero byte, a subsequent hardened derivation produces a different key than in v0.1.13 through v0.3.1; a normal (non-hardened) child derived after that key is unaffected. On the default path (`m/44'/144'/0'/0/0`), the affected intermediate steps are `m/44'` and `m/44'/144'`, so about 0.78% of mnemonics derive a different address.
- `FromSeed` (and the new wallet constructors that accept a `MasterAddress` override) now validate `MasterAddress` with `addresscodec.DecodeAddress`, rejecting invalid addresses with `ErrInvalidMasterAddress` (wrapping `addresscodec.ErrInvalidAddressFormat`), tagged X-addresses with `ErrInvalidMasterAddress` wrapping `ErrAddressHasTag`, and `ACCOUNT_ZERO` with `ErrMasterAddressZero` (wrapping `ErrInvalidMasterAddress` and `transaction.ErrZeroAccountID`).
- `SignMultiBatch` now matches `xrpld` by rejecting the outer `Batch` `Account` in every inner role (`Account`, `Delegate`, `Counterparty`, and `Sponsor`) with `ErrBatchOuterAccountSigner` (wrapping `ErrBatchAccountNotFound`), instead of producing a signer for `CombineBatchSigners` to discard. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#batch-transactions).
- `Wallet.Sign` now requires `Account` and a valid wallet `ClassicAddress`. A present `Delegate` must be a non-empty string identifying a different account. The wallet must match `Delegate` when present or `Account` otherwise, or signing fails with `ErrSignerAccountMismatch`. For regular keys, pass the required account as the master address when creating the wallet.
- `Wallet.Sign` and `Wallet.Multisign` now take `transaction.FlatTransaction` (matching `Wallet.MultisignAs` and `SignAsSponsor`), and reject transactions that already carry a non-empty `TxnSignature` or non-nil `Signers` with `ErrTransactionAlreadySigned`, matching xrpl.js. Empty or nil `TxnSignature` and nil `Signers` (including typed nil slices) are stripped on the signing copy. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#offline-re-signing) for migration steps.
- `CombineLoanSetCounterpartySigners` and `CombineLoanSetCounterpartySignersBlob` now require a structurally complete first-party signature (`ErrBrokerMustSignFirst`, a deliberate library policy matching `xrpl.js` and `xrpl-py` because top-level `SigningPubKey` is a signing field that would invalidate `CounterpartySignature` if filled later) and enforce canonical counterparty multisigner rules (1..32 unique non-zero classic accounts, no `TxnSignature`, no `SigningPubKey` alongside `Signers`, and no unexpected keys).

#### xrpl/websocket

- New fields in `ClientResponse` and `ErrorWebsocketClientXrplResponse` break existing non-empty unkeyed struct literals. Use keyed literals for both types. `ClientResponse` now also has an unexported field.
- `ClientResponse` now implements `json.Unmarshaler`. Anonymously embedding `ClientResponse` (or `*ClientResponse`) in a wrapper struct promotes `UnmarshalJSON`, which prevents sibling fields from decoding and returns `*json.InvalidUnmarshalError` when an embedded pointer is `nil`. Embed a defined type (not a type alias), such as `type Fields websocket.ClientResponse`, to keep standard struct decoding for sibling fields.

### Added

Errors that were created inline now have sentinels or error types. Several error messages changed. Use `errors.Is` for sentinels and `errors.As` for error types.

#### address-codec

- Added `ErrInvalidEncodingType`, returned by `EncodeSeed` for an unknown encoding type.
- Added `ErrBase58InputTooLong`, returned by `DecodeNodePublicKey`, `DecodeAccountPublicKey`, and `DecodeXAddress` when the input is longer than 128 bytes. `DecodeClassicAddressToAccountID` returns `ErrInvalidClassicAddress` and `DecodeSeed` returns `ErrInvalidSeed` for the same input. The generic `Decode`, `Base58CheckDecode`, and `DecodeBase58` do not limit input length.

#### binary-codec

- Added `definitions.LoadDefinitions`, `definitions.DefaultDefinitionsJSON`, and `definitions.ErrInvalidDefinitions` to load standalone binary codec definitions without mutating the package singleton.
- Added `Codec` (`NewCodec`), `types.NewSTObjectWithDefinitions`, `types.NewPermissionValueWithDefinitions`, `types.GetSerializedTypeWithDefinitions`, `types.ErrUnexpectedEnumValueType`, and `types.ErrInvalidUInt8Type` for concurrency-safe encoding and decoding with custom definitions.
- Added `definitions.FormatField`, `definitions.FieldOptionality` (`SOEInvalid`, `SOERequired`, `SOEOptional`, `SOEDefault`), and `definitions.Definitions.LedgerEntryFormats`, decoded from `LEDGER_ENTRY_FORMATS` in `definitions.json`.
- Added `definitions.Definitions.ResolveTransactionType`, `TransactionTypeName`, `ResolveLedgerEntryType`, `LedgerEntryTypeName`, and `definitions.ErrInvalidEnumValue` to resolve JSON `TransactionType` and `LedgerEntryType` values (plain or named strings excluding `json.Number`, or `uint16` numeric codes) to their canonical names and wire codes.
- Added `ErrInvalidSigningClaimAmount`, returned by `EncodeForSigningClaim` when `Amount` is not a non-negative 64-bit integer in drops.
- Added MPT path hop support (`mpt_issuance_id`, type bit `0x40`) in `PathSet` encoding and decoding. On encode, hops that combine `currency` with `mpt_issuance_id` or specify an `issuer` that does not match the issuer embedded in `mpt_issuance_id` are rejected.
- Added `types.ErrAccountIDNotString`, returned when an `AccountID` field receives a non-string JSON value.
- Added `types.ErrBlobNotString`, returned when a `Blob` field receives a non-string JSON value.
- Added the `types.ErrInvalidVector256Length` error type, returned when a `Vector256` byte length is not a multiple of 32. Match it with `errors.As`; its `Got` field holds the byte length.
- Added `types.MaxNestingDepth`, the maximum `STObject`/`STArray` nesting depth, and `types.ErrMaxNestingDepth`, returned when a serialized field exceeds that depth.
- Added `types.ErrNumberUnderflow`, returned when a `Number` value is too small to represent.
- Added `types.ParsedNumber` and `types.ParseNumber` to parse, validate, and compare XRPL `STNumber` values using `STNumber` grammar, exponent bounds, and lossless wire normalization rules.
- Added `types.ErrDuplicateField`, `types.ErrUnexpectedEndMarker`, and `types.ErrMissingEndMarker` for strict binary `STObject` and `STArray` decoding.
- Added `EncodeBytes`, `EncodeForSigningBytes`, `DecodeBytes`, and `TxSigningPrefix` to serialize and deserialize canonical XRPL binary bytes directly.
- Added `definitions.Definitions.TransactionFlags` and `definitions.Definitions.LedgerEntryFlags` loaded from `TRANSACTION_FLAGS` and `LEDGER_ENTRY_FLAGS` in `definitions.json`.
- Added `serdes.EncodeVariableLength` to encode XRPL variable-length prefixes.
- Added `types.EncodeIssuedCurrencyCode` to encode 3-character ISO and 40-character hex issued currency codes to 20 bytes.

#### docs

- Added guides for the [address codec](https://xrplf.github.io/xrpl-go/docs/address-codec), [binary codec](https://xrplf.github.io/xrpl-go/docs/binary-codec), [MPT operations](https://xrplf.github.io/xrpl-go/docs/xrpl/mpt), [sponsorship](https://xrplf.github.io/xrpl-go/docs/xrpl/sponsorship) and [transaction submission](https://xrplf.github.io/xrpl-go/docs/xrpl/submission), added the [v0.3.x to v0.4.0 migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0), and refreshed the existing Get Started guides, API references, and READMEs.

#### keypairs

- Added `DeriveXAddress` to derive an X-Address from a public key, `(tag uint32, hasTag bool)`, and network flag (matching `addresscodec.EncodeXAddress`).
- Added `IsValidPublicKey` to report whether a string is a hex-encoded 33-byte Ed25519 or compressed secp256k1 public key.

#### pkg/crypto

- Added `IsWeakEd25519PublicKey` to detect XRPL Ed25519 small-order points and non-canonical y-coordinates (`y >= 2^255 - 19`), matching xrpld's `isWeakEd25519Key`.

#### pkg/hexutil

- Added `ErrInvalidHexLength`, returned by `DecodeFixedHex` when the decoded length does not match.

#### xrpl/common

- Added `FaucetRequestOptions` and the optional `FaucetProviderWithOptions` interface so faucet providers can support caller contexts and per-request funding overrides while keeping `FaucetProvider` backwards-compatible.

#### xrpl/currency

- Added `SignedDropsToXrp` to convert a signed drops value, such as a balance difference, into an XRP string.
- Added `Drops.IsValid`, which reports whether a value is a whole number of drops no greater than `MaxNativeDrops`.
- Added billionths conversion helpers `DecimalToTransferRate`, `PercentToTransferRate`, `TransferRateToDecimal`, `DecimalToQuality`, `PercentToQuality`, and `QualityToDecimal` with exact rational arithmetic and sentinel errors `ErrInvalidDecimalValue`, `ErrInvalidPercentValue`, `ErrNegativeQuality`, `ErrNegativeTransferRate`, `ErrQualityExceedsPrecision`, `ErrQualityOutOfRange`, `ErrTransferRateExceedsPrecision`, `ErrTransferRateOutOfRange`, and `ErrZeroQuality`.

#### xrpl/faucet

- Added `faucet.Fund(ctx, address, opts)` for a custom faucet host specified in `opts.FaucetHost`. Both `TestnetFaucetProvider` and `DevnetFaucetProvider` now implement `common.FaucetProviderWithOptions`. Call `provider.FundWalletWithOptions(ctx, address, opts)` to use their network defaults.
- Both APIs support cancellation, `xrpAmount`, `usageContext` and custom host, path and protocol settings. They use `DefaultFaucetTimeout` unless you supply an HTTP client. They accept any `2xx` status and require a JSON `Content-Type` when present. The existing `FundWallet` still uses `http.DefaultClient` and requires HTTP `200`.
- Added `ValidateOptions`, `HostForNetwork`, `DefaultFaucetPath`, `DefaultFaucetProtocol`, and validation sentinels `ErrMissingFaucetHost`, `ErrInvalidFaucetHost`, `ErrInvalidFaucetPath`, and `ErrInvalidFaucetProtocol`. Added the `ErrUnexpectedContentType` error type, with a `ContentType` field, for responses whose `Content-Type` is not JSON; match it with `errors.As`.
- Added `Unwrap()` on `ErrMarshalPayload`, `ErrCreateRequest`, and `ErrSendRequest`.

#### xrpl/hash

- Added `ErrInvalidMPTokenIssuanceID`, returned by `MPTokenIssuance` for an ID that is not 48 hex characters.
- Added `ErrInvalidHex`, `ErrInvalidCurrencyCode`, and `ErrSameTrustlineAccounts`, and re-exported `ErrNilTransaction` (for `TxSigning`) and `ErrAmountAndDeliverMaxMustBeIdentical` (for `TxSigning`, `SignTx`, and `TxTree`).
- Added ledger entry index hash helpers `AccountRoot`, `SignerList`, `Offer`, `Trustline`, and `Escrow`.
- Added SHAMap and ledger hashing helpers `TxTree`, `StateTree`, `LedgerHeader`, and `Ledger` (with `LedgerIndex`, `LedgerHeaderData`, `LedgerData`, and sentinel errors `ErrInvalidSHAMapTag`, `ErrDuplicateSHAMapNode`, `ErrVariableLengthOverflow`, `ErrMissingLedgerEntryIndex`, `ErrMissingTransactionMetadata`, `ErrInvalidTransactionMetadata`, `ErrInvalidTransactionEnvelope`, `ErrInvalidLedgerHeader`, `ErrMissingTransactions`, `ErrMissingAccountState`, `ErrTransactionHashMismatch`, and `ErrStateHashMismatch`).
- Added `TxSigning` to compute the SHA-512Half digest for secp256k1 single-signing. It normalizes API v2 `Payment.DeliverMax` and strips known RPC response fields on a private copy. Ed25519 signs the prefixed bytes returned by `binarycodec.EncodeForSigningBytes` directly.
- Added the protocol hash prefix constants `TxSigningPrefix`, `TransactionNodePrefix`, `InnerNodePrefix`, `LeafNodePrefix` and `LedgerPrefix`.

#### xrpl/ledger-entry-types

- Added `ParseLedgerEntryFlags` (covering all `LEDGER_ENTRY_FLAGS` definitions) as well as typed parsers `ParseAccountRootFlags`, `ParseMPTokenIssuanceFlags`, and `ParseMPTokenIssuanceImmutableFlags` (XLS-94) with their flag structs.
- Added `BaseFeeDrops`, `ReserveBaseDrops`, and `ReserveIncrementDrops` to `FeeSettings` for the `XRPFees` amendment, and marked `BaseFee` with `omitempty`.
- Added missing ledger entry fields and flags from xrpld: `AMM.OwnerNode`, `Delegate.DestinationNode`, `DirectoryNode.Index` (`json:"index,omitempty"`), `Escrow.Sequence`, `LoanBroker.DomainID`, `LsfLoanBrokerPrivate` (`SetLsfLoanBrokerPrivate`), `MPToken` (`IssuerKeyMirrorEpoch`, `AuditorKeyMirrorEpoch`, `IssuerMirrorEncryptionKey`, `RecoveryKey`), `MPTokenIssuance` (`IssuerKeyEpoch`, `AuditorKeyEpoch`, `InitialIssuerEncryptionKey`), `Oracle.OracleDocumentID`, `PayChannel.Sequence`, and `SignerList.Owner`.
- Added `Asset.HasConflictingFields`, reporting whether an `Asset` combines `MPTIssuanceID` with `Currency` or `Issuer`.
- Added `FlatLedgerObject.Decode()` and `FlatLedgerObject.DecodeInto(dst)` to decode a generic ledger object, such as a `ledger_entry` node or an `account_objects` entry, into the ledger entry model that its `LedgerEntryType` names. `Decode` returns the model as an `Object` and `ErrUnrecognizedLedgerObjectType` for a type without a model. `DecodeInto` returns `ErrEntryTypeMismatch` for a missing or different entry type and `ErrInvalidDecodeDestination` for a nil or non-pointer `dst`, and changes `dst` only on success.

#### xrpl/queries/account

- Added `AccountFlags`, `PseudoAccount`, `LedgerHash`, and missing `QueueData` / `QueueTransaction` fields (`SequenceCount`, `TicketCount`, `LowestTicket`, `HighestTicket`, `Ticket`, `LastLedgerSequence`) to `account_info` (v1 & v2).
- Added `TransactionsRequest.Delegate` (`*types.DelegateFilter`) for `account_tx` in v1 and v2. The filter uses `types.DelegateFilterType` (`DelegateFilterActor` or `DelegateFilterAuthorizer`). Invalid filters return `ErrInvalidDelegateFilter` or `ErrInvalidDelegateCounterParty`. Added `Actor` and `Authorizer` to `Transaction` in both versions and `MetaBlob` to v2.
- Added `Limit` and `Marker` pagination fields to `account_currencies` (`CurrenciesRequest`/`CurrenciesResponse`, v1 & v2), and added `Marker` to `NoRippleCheckRequest` plus `Limit` and `Marker` to `NoRippleCheckResponse` (v1 & v2); `NoRippleCheckRequest.Limit` already existed in v0.3.1.
- Added `Sponsored` to v1 `ObjectsRequest` and added valid server `ObjectType` constants (`AccountObject`, `AMMObject`, `DelegateObject`, `NFTokenPageObject`, and v1 non-XChain object types).
- Added `DeepFreeze`/`DeepFreezePeer` to `TrustLine` and `Validated` to `LinesResponse` (v1 & v2), plus optional response fields on `account_channels`, `account_currencies`, `account_offers`, `gateway_balances` (`FrozenBalances`, `Locked`, `Validated`), and `noripple_check`.

#### xrpl/queries/clio

- Added `LedgerHash` and `LedgerIndex` to `NFTHistoryRequest` (v1 & v2) and `NFTsByIssuerRequest`, plus `types.ErrNFTHistoryLedgerAndRange`.
- Added `MetaBlob`, `Hash`, `LedgerHash`, `CloseTimeISO`, and `Date` to v2 `NFTHistoryTransactions`, `Date` and binary `MetaBlob` decoding to v1 `NFTHistoryTransactions`, `Validated` to `NFTInfoResponse` (v1 & v2), and `LedgerIndex`/`Validated` to `NFTsByIssuerResponse`.

#### xrpl/queries/common

- Added `ErrInvalidLedgerSpecifier`, `ErrUnsupportedClioLedgerSpecifier`, `ErrLedgerSelectorAndRange`, `ErrInvalidLedgerRange`, `ErrInvalidTxHash`, `ErrInvalidCTID`, `ErrExcessiveTxLedgerRange`, `ErrConflictingBookAsset`, `ErrInvalidBookAsset`, and `ErrIdenticalBookAssets`, together with shared validators `ValidateClioLedgerSpecifier`, `ValidateLedgerRange`, `ValidateTxLookup`, `ValidateBookAsset`, and `ValidateBook`.
- Added `ResponseWarning` as the canonical server warning type shared across RPC responses, WebSocket responses, and subscription stream notifications.

#### xrpl/queries/ledger

- Added `types.ErrInvalidStateField`, returned when a present `index`, `data`, or `LedgerEntryType` field in a `ledger_data` state entry is not a valid JSON string (or when `"data"` is empty).
- Added `types.LedgerSnapshot` (v1 & v2) and `Closed`/`Open` `*LedgerSnapshot` fields on `ledger` `Response` (v1 & v2) for default ledger queries without a selector.
- Added `Validated`, `LedgerCurrentIndex`, and first-page `Ledger` to `DataResponse` (v1 & v2).
- Added `LedgerData`, `CloseTimeISO`, `CloseTimeEstimated`, `LedgerCurrentIndex`, `QueueData.LastLedgerSequence` (v1 & v2), and v2 item-level `QueueData` fields (`Hash`, `TxJSON`, `TxBlob`, `Validated`, `OwnerFunds`) to `ledger` responses.

#### xrpl/queries/nft

- Added `LedgerCurrentIndex`, `LedgerHash`, `LedgerIndex`, and `Validated` to `NFTokenBuyOffersResponse` and `NFTokenSellOffersResponse` (v1 & v2).

#### xrpl/queries/oracle

- Added `LedgerHash` and `LedgerIndex` to `GetAggregatePriceRequest` and `GetAggregatePriceResponse`, plus validation sentinels `ErrMissingBaseAsset`, `ErrMissingQuoteAsset`, `ErrInvalidOracleCount`, `ErrInvalidOracle`, and `ErrInvalidTrim`.

#### xrpl/queries/path

- Added `Domain` to v1 `BookOffersRequest`, `FindCreateRequest`, `FindResponse` and `RipplePathFindRequest`, and `DomainID` and `AdditionalBooks` to `BookOffer`.
- Added `types.ValidateDepositAuthorized` for `DepositAuthorizedRequest.Credentials` (v1 & v2). A non-nil list must contain 1 to 8 distinct, nonzero 64-character hexadecimal IDs. Invalid lists return `types.ErrInvalidCredentials`.
- Added `ID` to v2 `FindResponse`, `DestinationAmount`/`ID`/`LedgerHash`/`LedgerIndex` to v2 `RipplePathFindResponse`, and `LedgerHash`/`LedgerIndex` to v1 `RipplePathFindResponse`.

#### xrpl/queries/server

- Added `ErrInvalidDefinitionFormatField` (for `DefinitionFormatField.Validate`), `ErrInvalidFeatureResponse`, and `types.ErrInvalidFeatureVetoed`.
- Added `NetworkID`, `NetworkLedger`, `PeerDisconnects`, `PeerDisconnectsResources`, and `ServerDomain` to `types.State`, `ServerDomain` to `types.Info`, and `CloseTime` to `types.ClosedLedgerState` (`server_state` / `server_info`).
- Added `Majority`, `Vetoed` (`types.FeatureVetoed`), `Count`, `Threshold`, and `Validations` to `types.FeatureStatus`, plus Clio ledger metadata (`LedgerHash`, `LedgerIndex`, `Validated`) to `FeatureAllResponse` and `FeatureResponse`.

#### xrpl/queries/subscription

- Added `Domain` to v1 `OrderBook` and v1 & v2 `UnsubscribeOrderBook`, and `Bids`, `Asks`, `NetworkID`, and `HostID` to `Response` (v1 & v2).
- Added `ManifestStream` (`manifestReceived`), `PathFindStream` (`path_find`), and `ServerStatusStream` (`serverStatus`) stream models and type constants in `xrpl/queries/subscription/types`.
- Added `NetworkID` to `LedgerStream`, `Data`, `CloseTime`, and `NetworkID` to `ValidationStream`, and `Status`, `CTID`, `Warnings` (`ResponseWarning`), and API v1 `"transaction"` (including nested `"transaction.hash"`) decoding to `TransactionStream` and `OrderBookStream`.

#### xrpl/queries/transactions

- Added `ErrNoTxHash` and `ErrInvalidTxRequest` (v1 & v2), `CTID` to `TxRequest` (v1 & v2), `TxBlob`/`MetaBlob`/`CTID`/`LedgerHash`/`CloseTimeISO` to v2 `TxResponse`, `InLedger` to v1 `TxResponse`, `Meta`/`Hash`/`CloseTimeISO`/`Validated` to v2 `EntryResponse`, `Validated` to v1 `EntryResponse`, and `Hash` to v2 `SubmitMultisignedResponse`.

#### xrpl/rpc, xrpl/websocket

- Added `RequestContext`, a `Request` variant with caller cancellation and deadlines.
- Added `ErrPseudoTransactionNotSubmittable`, returned when attempting to submit a consensus-generated pseudo-transaction (`EnableAmendment`, `SetFee`, or `UNLModify`).
- Added shared `ErrInvalidRequestPayload`, returned when a request is `nil`, a typed `nil` pointer, or does not encode as a JSON object.
- Added `ErrLoanSetMissingCounterpartySignature`, returned when a standalone `LoanSet` transaction is submitted with a missing or structurally incomplete `CounterpartySignature`.
- Added pagination helpers `HasNextPage`, `RequestNextPage`, `RequestAll`, `RequestAllOptions`, and shared pagination errors (`ErrNoNextPage`, `ErrPaginationLoop`, `ErrInvalidMarker`, `ErrInvalidMaxPages`, `ErrMaxPagesExceeded`), plus `Unwrap()` on `rpc.ErrFailedToMarshalJSONRPCRequest`. `RequestAll` forwards `req.Limit` per page, pins the first page's `ledger_index` on subsequent pages when the request did not already pin one, and returns any pages collected so far alongside any error.
- Added typed query wrappers `GetTransaction`, `GetTransactionEntry`, `GetNFTInfo`, `GetNFTHistory`, `GetNFTsByIssuer`, and `GetNoRippleCheck`.
- Added `GetBalances` (`Balance`, `GetBalancesOptions`) and `GetOrderbook` (`Orderbook`, `GetOrderbookOptions`, `DefaultOrderbookLimit`, `ErrInvalidLimit`).
- Added automatic partial payment warning detection (code `2001`, `PartialPaymentWarningID`, `PartialPaymentWarningMessage`) attached to `Response.Warnings` / `ClientResponse.Warnings` on raw JSON `Request`/`RequestContext`/`RequestNextPage`/`RequestAll` calls for `tx`, `account_tx`, and `transaction_entry` responses (skipping `binary: true` responses and preserving Clio ID `2001` warnings), plus pure helpers `HasPartialPayment` and `DetectPartialPaymentWarning` for typed wrapper responses and streams.
- Added `FundWalletWithOptions` (`FundWalletOptions`, `FundWalletResult`, `ErrFaucetProviderRequired`, `ErrUnsupportedFaucetOptions`) supporting automatic wallet generation, lazy network identity discovery on RPC clients, disconnected-client guard on WebSocket clients, custom faucet host/path/protocol, amount, usage context, context cancellation, and returning the updated XRP balance.

#### xrpl/transaction

- Added `DecodeDelegate` to validate `Account` and `Delegate` and return the decoded delegate address.
- Added 64 missing `TxResult` constants matching `binary-codec/definitions/definitions.json`, while preserving and deprecating the four legacy Go-only constants (`TecAMM_UNFUNDED`, `TemBAD_AUTH_MASTER`, `TemREDUNDANT_SEND_MAX`, `TerSUBMITTED`) that are not `xrpld` result codes.
- Added typed pseudo-transaction models `EnableAmendment` (including `TfGotMajority`/`TfLostMajority` and setters `SetGotMajorityFlag`/`SetLostMajorityFlag`), `SetFee` (decoding legacy pre-`XRPFees` fields for history while validating post-`XRPFees` drops and `SmartEscrow` fields against current `xrpld`), and `UNLModify` with canonical JSON round-trips, validation sentinel errors (`ErrPseudoTransactionNonZeroAccount`, `ErrPseudoTransactionNonZeroFee`, `ErrPseudoTransactionNonZeroSequence`, `ErrPseudoTransactionPreviousTxnID`, `ErrPseudoTransactionSigned`, `ErrInvalidAmendment`, `ErrMissingLedgerSequence`, `ErrSetFeeLegacyFields`, `ErrSetFeeMissingFields`, `ErrSetFeeMissingSmartEscrowFields`, `ErrSetFeeInvalidGasLimit`, `ErrSetFeeInvalidBytecodeSizeLimit`, `ErrSetFeeInvalidGasPrice`, `ErrSetFeeDropsExceedsMax`, `ErrInvalidUNLModifyDisabling`, and `ErrInvalidUNLModifyValidator`), and `types.ErrBatchPseudoTransaction` for pseudo-transactions inside `Batch.RawTransactions`.
- Added `ConfidentialMPTHolderKeyUpdateTx`, `TransactionProposalCancelTx`, and `TransactionProposalCreateTx` `TxType` constants for `xrpld 3.5.0`.
- Added `DomainID`, `TfLoanBrokerPrivate`, and `SetLoanBrokerPrivateFlag()` to `LoanBrokerSet` for private loan brokers (`LendingProtocolV1_2`), along with preflight validation and `ErrLoanBrokerSetDomainIDInvalid` (wrapping `ErrInvalidDomainID`), `ErrLoanBrokerSetDomainIDRequiresPrivateFlag`, and `ErrLoanBrokerSetPrivateFlagImmutable` (wrapping `ErrInvalidFlags`).
- Added `ErrAMMDuplicateAssets`, returned when `AMMBid`, `AMMVote`, `AMMDelete`, `AMMDeposit`, or `AMMWithdraw` specify two equivalent non-XRP assets.
- Added `ErrDelegateSetInvalidPermissionValue`, returned by `DelegateSet.Validate` for an unrecognized or retired permission name.
- Added the `FlattenableTx` interface (`Tx` plus `Flatten() FlatTransaction`), `FlatTransaction.Flatten()`, and `RawTransaction.Inner()`.
- Added `ErrInvalidFee`, returned by `BaseTx.Validate()` when `Fee` exceeds `currency.MaxNativeDrops`.
- Added `ErrPaymentChannelClaimConflictingFlags` (wrapping `ErrInvalidFlags`), `ErrPaymentChannelClaimInvalidBalance`, `ErrPaymentChannelClaimInvalidAmount`, `ErrPaymentChannelClaimBalanceExceedsAmount`, `ErrPaymentChannelClaimSignatureRequiresBalance`, `ErrPaymentChannelClaimSignatureRequiresPublicKey`, `ErrPaymentChannelCreateInvalidAmount`, and `ErrPaymentChannelFundInvalidAmount` for payment channel validation errors.
- Added `PathStep.MPTIssuanceID` (`mpt_issuance_id`) and updated `PathStep.Flatten()` and `IsPath` to support MPT path hops.
- Added validation sentinels `ErrAMMDepositTradingFeeRequiresTwoAssetIfEmpty`, `ErrDIDSetInvalidData`, `ErrDIDSetInvalidDIDDocument`, `ErrDIDSetInvalidURI`, `ErrAccountSetInvalidDomain`, `ErrAccountSetInvalidEmailHash`, and `ErrAccountSetInvalidMessageKey`, plus length constants `Hex128Length`, `DIDSetMaxDataBytes`, `DIDSetMaxDIDDocumentBytes`, `DIDSetMaxURIBytes`, and `MaxDomainLength`.
- Added validation sentinels for lending and vault preflight rules (`ErrDestinationZero`, `ErrLoanSetPrincipalRequestedNotPositive`, `ErrLoanSetOverpaymentRateSumTooHigh`, `ErrLoanSetLoanOriginationFeeOutOfRange`, `ErrLoanSetLoanServiceFeeNegative`, `ErrLoanSetLatePaymentFeeNegative`, `ErrLoanSetClosePaymentFeeNegative`, `ErrLoanPayAmountZero`, `ErrLoanBrokerSetImmutableFieldsOnUpdate`, `ErrLoanBrokerSetDebtMaximumTooHigh`, `ErrLoanBrokerCoverDepositAmountZero`, `ErrLoanBrokerCoverWithdrawAmountZero`, `ErrLoanBrokerCoverClawbackMPTRequiresLoanBrokerID`, `ErrLoanBrokerCoverClawbackSameAccount`, `ErrLoanBrokerCoverClawbackIssuerZero`, and `ErrVaultSetEmptyUpdate`). `LoanSet.Validate` now requires `PrincipalRequested > 0`. If present, `LoanOriginationFee` must be between zero and `PrincipalRequested`, inclusive.
- Added `LoanSetDefaultPaymentInterval` and `LoanSetMinGracePeriod`, both 60 seconds. `LoanSet.Validate` uses the default interval when `PaymentInterval` is absent. An explicit `GracePeriod` must be at least 60 seconds and cannot exceed the payment interval.
- Added `ParseTransactionFlags` to decode a numeric bitmask into a map of enabled transaction-specific and universal flags. It recognizes the historical `tfTrustLine` flag for `NFTokenMint` and skips the deprecated `tfFullyCanonicalSig` flag.
- Added `ParseNFTokenID`, which returns `NFTokenIDInfo` with the issuer, flags, transfer fee, taxon, scrambled taxon and sequence. Added `GetNFTokenID` and `GetNFTokenIDFromBlob` to extract the minted token ID from metadata, with `ErrInvalidNFTokenMintMeta` and `ErrNFTokenIDNotFound`.

#### xrpl/transaction/types

- Added `XRPCurrencyAmount.IsValid`, which reports whether an XRP drops value does not exceed `currency.MaxNativeDrops`.
- Added `VaultWithdrawalPolicy.IsValid`, which reports whether the policy is `VaultStrategyFirstComeFirstServe`.
- Added `ErrZeroAccountID`, `ErrZeroCredentialIssuer`, `ErrCredentialIssuerTagNotAllowed`, `ErrNilCredentialExtractor`, `MaxCredentialsArraySize`, and `ValidateCredentialList`.
- Added `MaxTransactionSigners` (32) for the protocol maximum number of multisigners on a transaction or role signature.

#### xrpl/wallet

- Added `ErrIncompatibleBatchSigners` and `ErrInvalidBatchSignature`, returned by `CombineBatchSigners` when single-signed and multisigned `BatchSigner` entries are combined for the same `BatchSigner.Account` or when a non-submitter `BatchSigner` signature does not verify against the Batch signing payload.
- Added `ErrBatchOuterAccountSigner` (wrapping `ErrBatchAccountNotFound`, for `SignMultiBatch`) and `ErrBatchMultisignSelf` (for `SignMultiBatch` and `CombineBatchSigners`).
- Added `ErrInvalidSignedTransaction`, returned by `Wallet.Sign` and `Wallet.Multisign` before signing when a standalone inner Batch transaction carries `TfInnerBatchTxn`.
- Added `ErrSignerAccountMismatch`, returned by `Wallet.Sign` when the wallet does not match `Delegate` when present or `Account` otherwise.
- Added `VerifyPaymentChannelClaim` to verify payment channel claim signatures offline, along with `ErrInvalidPaymentChannelClaimAmount` and `ErrInvalidPaymentChannelClaimSignature`.
- Added `ErrNonCanonicalMnemonic`, returned by `FromMnemonic` when the words are not separated by single ASCII spaces after NFKD normalization. It wraps `bip39.ErrInvalidMnemonic`.
- Added `FromMnemonicLegacy(mnemonic)` for recovery of wallets created with v0.1.13 through v0.3.1. It returns `(Wallet, error)` using the original mnemonic bytes without NFKD normalization and the previous BIP32 derivation. This deprecated helper remains available throughout v0.4.x and may be removed in v0.5.0 or later.
- Added `VerifySignature` and `Wallet.VerifyTransaction` to verify single-signed transaction blobs offline for both Ed25519 and secp256k1 wallets, along with `ErrEmptyTransactionBlob`, `ErrMissingTxnSignature`, and `ErrMissingSigningPubKey`. `Wallet.VerifyTransaction` requires the transaction's embedded `SigningPubKey` to match `w.PublicKey` (matching `xrpld`'s `STTx::checkSingleSign`, unlike `xrpl.js`'s `Wallet.verifyTransaction`).
- Added `Wallet.GetXAddress` to encode the wallet's classic address as a Mainnet or Testnet X-address with an optional 32-bit tag.
- Added `Wallet.MultisignAs` to multisign a transaction on behalf of a specified classic or untagged X-address signer account (for example, with a regular key).
- Added `FromEntropy` (with `EntropyOptions`), `FromSecretNumbers` and `FromSecretNumberBlocks` (XLS-12 secret numbers with `SecretNumbersOptions`, `ErrInvalidSecretNumbers`, and `ErrInvalidSecretNumbersChecksum`), `MnemonicOptions` and `ErrInvalidDerivationPath` for `FromMnemonic`, `ErrInvalidMasterAddress` and `ErrMasterAddressZero`, and `IsValidSecret`.

#### xrpl/websocket

- Added `Client.OnManifestReceived`, `Client.OnPathFind`, and `Client.OnServerStatus` stream handlers for `manifestReceived`, `path_find`, and `serverStatus` notifications.
- Added `ErrorCode` and `ErrorMessage` to `ErrorWebsocketClientXrplResponse` and `ClientResponse`, and `Request` to `ClientResponse`.

### Changed

#### binary-codec

- Updated the embedded `definitions.json` to the xrpld 3.5.0 snapshot with XChain removed (XRPLF/rippled#8255). It adds the transaction types `ConfidentialMPTHolderKeyUpdate`, `ConfidentialMPTMirrorUpdate`, `TransactionProposalCancel` and `TransactionProposalCreate`, the `TransactionProposal` ledger entry type, eight result codes and new fields, formats and flags. `ConfidentialMPTMirrorUpdate` has no corresponding Go `TxType` constant.
- Field-aware `UInt8` encoding now resolves `TransactionResult` only against `TRANSACTION_RESULTS` (accepting plain and named string types such as `transaction.TxResult`), rejecting string values on non-enum `UInt8` fields with `types.ErrInvalidUInt8Type`.
- `EncodeForSigningClaim` now returns `ErrInvalidSigningClaimAmount` for invalid `Amount` inputs instead of `types.Amount` parser errors.
- A `PathSet` step that has no recognized keys now reports `path step has no account/currency/issuer/mpt_issuance_id` instead of `path step has no account/currency/issuer`; it still wraps `types.ErrInvalidPathSet` (whose text already supplied the `invalid path set: ` prefix in v0.3.1).
- A non-string `AccountID` value now returns `account ID must be a string: got <type>` instead of `expected a string but got <type>`.
- An unknown field type now returns `unknown field type: type "<type>", field "<field>"` instead of `unknown type "<type>" for field "<field>"`.
- An unsupported amount value type now returns `unsupported amount value type: <type>` instead of `unsupported type <type> for amount value`.
- Deprecated `types.IOUCodeRegex`; currency validation now uses the allowed standard-character set in `currency.go`.

#### dependencies

- Updated `github.com/gorilla/websocket` from v1.5.3 to `v1.5.4-0.20240701034025-d67f41855da4`. The Go team withdrew [GO-2026-6278](https://pkg.go.dev/vuln/GO-2026-6278) on 2026-12-09.

#### examples

- The sponsor-signing example is split into `examples/sponsor-signing/rpc` and `examples/sponsor-signing/ws`. The `examples/queries/account-tx` example now funds a new account so that its history query has a transaction to return. The `examples/queries/vault-info` example now funds a new account and creates the vault that it queries.

#### pkg/hexutil

- `DecodeFixedHex` length errors now start with `invalid hex length: `.

#### pkg/typecheck

- `ToString` no longer treats `json.Number` as a string (returning `("", false)`), while `TransactionType` resolution across `definitions`, `FlatTransaction.TxType`, `xrpl/hash`, `xrpl/internal/client`, and `xrpl/wallet` now resolves valid numeric codes uniformly.
- `ToUint32` now requires RFC 8259 number syntax for `json.Number`, rejecting hex (`0x15`), leading plus, leading zeros, underscores, and rational fractions (`21/1`); this also affects `UInt32.FromJSON` and `PermissionValue.FromJSON`.

#### xrpl/hash

- `Loan` now requires a 64-character hexadecimal `loanBrokerID`, returning an error wrapping `ErrInvalidHex` otherwise.
- `MPTokenIssuance` now returns an error wrapping `ErrInvalidMPTokenIssuanceID` for a 48-character ID that is not valid hex, instead of `failed to decode hex payload: ...`.
- `SignTxBlob` now returns an error wrapping `ErrInvalidHex` for an empty blob or malformed hexadecimal input.
- `SignTx` and `SignTxBlob` now reject `Signers` lists with more than 32 entries, duplicate accounts, accounts out of ascending decoded `AccountID` order, zero or non-classic accounts, or unexpected signer fields. Use `errors.Is` to match `ErrInvalidSignedTransaction`. Wallet helpers that hash signed transactions inherit these checks.

#### xrpl/ledger-entry-types

- `ErrUnrecognizedLedgerObjectType` now reads `unrecognized Ledger Object type: the LedgerEntryType string is missing or empty` when the type is empty.

#### xrpl/queries/common

- `UnmarshalLedgerSpecifier` now returns `invalid ledger specifier: "<name>"` instead of `decoding LedgerTitle: invalid string <name>`.

#### xrpl/queries/server

- `DefinitionFormatField.Validate` errors now start with `server_definitions: invalid format field: `.

#### xrpl/rpc, xrpl/websocket

- `ErrMissingTxSignatureOrSigningPubKey`, `ErrNilTransaction`, `ErrMissingLastLedgerSequenceInTransaction`, `ErrMissingWallet`, `ErrMissingAccountInTransaction`, `ErrInvalidFulfillmentLength`, `ErrFeeFieldMissing`, `ErrCannotFundWalletWithoutClassicAddress`, `ErrFundWalletBalanceNotUpdated`, `ErrCouldNotFetchLoanBroker`, and `ErrCounterpartyRequired` now share values across both clients, so `errors.Is` matches an error raised by either client. `websocket.ErrCannotFundWalletWithoutClassicAddress` now returns `cannot fund wallet without a classic address` instead of `cannot fund a wallet without a classic address`, matching `rpc`.
- `SubmitTx`, `SubmitTxAndWait`, `SubmitTxBlob`, `SubmitTxBlobAndWait`, `SubmitMultisigned`, `Autofill`, and `AutofillMultisigned` now explicitly reject consensus-generated pseudo-transactions (by name or numeric type code `100`/`101`/`102`, including inside `Batch` inner transactions) locally with `ErrPseudoTransactionNotSubmittable`. Previously, unsigned pseudo-transactions with an empty `SigningPubKey` failed with `ErrInvalidSignedTransaction` and signed or autofilled pseudo-transactions were not blocked locally. Binary decoding and hashing of historical pseudo-transactions are unaffected.
- Per-inner validation errors from both clients now include a `RawTransactions[i]: ` prefix (and `RawTransactions[i] LastLedgerSequence: ` for an invalid `LastLedgerSequence`), including `ErrRawTransactionFieldIsNotAnObject`, `ErrAccountFieldIsNotAString`, `ErrSigningPubKeyFieldMustBeEmpty`, `ErrTxnSignatureFieldMustBeEmpty`, `ErrSignersFieldMustBeEmpty`, missing `TfInnerBatchTxn`, invalid inner `Fee`, and `ErrTransactionTypeMissing`; `errors.Is` matching is preserved. Fee calculation wraps standalone `LoanSet` counterparty signer errors with `counterparty signers: `.

#### xrpl/transaction

- `Batch.Validate` and `RawTransaction.Validate` now reject inner pseudo-transactions by name or numeric code before checking the envelope, account, or sponsorship. The error matches both `types.ErrBatchPseudoTransaction` and `types.ErrBatchInnerTransactionInvalid`. In v0.3.1, an unsponsored pseudo-transaction could pass validation. For a sponsored pseudo-transaction identified by name, `Batch.Validate` returned `ErrPseudoTransactionSponsorship`.
- `DelegateSet.Validate` now reports the index of a duplicate permission. `IsPath` reports the index of the invalid step. Use `errors.Is` to match `ErrDelegateSetDuplicatePermissions` and `ErrInvalidPathStepCombination`.
- `ErrTransactionTypeMissing` now reports `transaction type is missing or not a recognized transaction type name or code`.
- `ErrInvalidDestinationAddress` now returns `invalid destination address` instead of `xchain claim: invalid destination address`.
- `ErrInvalidTokenCurrency` now returns `invalid token currency: issued currency cannot be native XRP` instead of `invalid or missing token currency, it also cannot have a similar standard code as XRP`.
- `ErrInvalidAssetIssuer` now returns `invalid asset issuer` instead of `issuer field must be a valid XRPL classic address`, and `IsAsset` wraps it with specific context for native XRP assets with an issuer vs. non-XRP assets with an invalid classic address.
- `VaultCreate.Validate()` now includes the invalid numeric value in errors wrapping `ErrVaultCreateScaleInvalid`, `ErrVaultCreateKindInvalid`, and `ErrVaultCreateInvestmentPeriodInvalid`, while preserving `errors.Is` matching.
- `ErrInvalidChannel` now returns `invalid Channel, must be a non-zero 64-character hexadecimal string` instead of `invalid Channel, must be a valid 64-character hexadecimal string`.
- `ErrInvalidHexPublicKey` now returns `invalid PublicKey, must be a hex-encoded 33-byte Ed25519 or compressed secp256k1 public key` instead of `invalid PublicKey, must be a valid hexadecimal string`.
- `DepositPreauth.Validate()` credential validation errors now wrap both the field sentinel (`ErrDepositPreauthInvalidAuthorizeCredentials` or `ErrDepositPreauthInvalidUnauthorizeCredentials`) and the underlying `types` credential error sentinel, so callers can match either with `errors.Is`.
- `ErrVaultCreateAssetsMaximumInvalid` and `ErrVaultSetAssetsMaximumInvalid` now state `must be a valid non-negative XRPL number` instead of `must be a valid XRPL number`, and `ErrVaultSetVaultIDInvalid` now states `must be a non-zero 64-character hexadecimal string`.

#### xrpl/transaction/types

- Updated error text of `ErrInvalidCredentialIssuer` (`invalid credential issuer`) and `ErrInvalidCredentialCount` (`invalid credential count`, with `: at most <N> credentials are allowed` when exceeding the maximum).

#### xrpl/wallet

- `Wallet.Sign` and `Wallet.Multisign` now return an error for unknown fields (including `DeliverMax` on non-`Payment` transactions) instead of silently dropping them before encoding, matching `xrpld`.

#### xrpl/websocket

- `ErrorWebsocketClientXrplResponse.Error()` continues to return `Type` verbatim and now falls back to `ErrorMessage` and then `"error"` when `Type` is empty.

### Fixed

#### address-codec

- Fixed `EncodeXAddress` to write zero tag bytes when `tagFlag` is `false` even if a non-zero `tag` value is passed, ensuring the resulting X-address decodes cleanly with `DecodeXAddress`.
- Fixed a panic in `DecodeBase58` and address, seed, and key decoders for some non-ASCII input, and limited XRPL-typed base58 inputs to 128 bytes.

#### binary-codec

- Fixed `definitions.Definitions.GetFieldNameByFieldHeader` to look up field headers on the receiver's `FieldIDNameMap` instead of the package singleton.
- Encode and Decode return an error for fields nested deeper than xrpld's limit of 10.
- Blob fields return an error for non-string JSON values.
- Empty Vector256 fields decode to JSON arrays and can be encoded again after a JSON round trip.
- Preserved currency code case and non-standard 160-bit hex codes during decoding across `Amount`, `Currency`, `Issue`, and `PathSet` (abbreviating to 3 characters only when the other 17 bytes are zero and the code is not `XRP`), and fixed issued-currency encoding for 3-character codes starting with `0x` and `0x00`-prefixed non-standard hex codes so valid signed transactions with issued currencies round-trip cleanly.
- Fixed `EncodeForSigningClaim` to serialize claim amounts as raw 8-byte big-endian `uint64` drops (accepting `[0, 2^64-1]` as base-10 ASCII strings) instead of masking a native `Amount`, fixing corruption for amounts at or above 2^56 drops and rejecting non-string, non-integer, negative, overflowing, and non-XRP amount inputs.
- Fixed `PathSet` decoding to reject missing `0x00` terminators, unknown path hop type bits, empty hop type bytes, empty paths after a separator, and hops that set both currency and MPT bits.
- Fixed 40-character hex currency encoding to accept valid raw 160-bit currencies whose bytes 12-14 fall outside the 3-character ISO alphabet (such as `00000000000000000000000041442F0000000000`), matching `xrpld` and `xrpl.js`.
- Fixed `types.Hash128.FromJSON` to accept `""` as 16 zero bytes (matching `xrpl.js` and `xrpl-py`), so clearing `EmailHash` via `AccountSet.Flatten()` or `json.Marshal` encodes cleanly.
- Fixed `types.Number.FromJSON` wire normalization to check exponent bounds before narrowing to `int32`, reject non-canonical grammar (such as leading zeros), and reject values that cannot be represented without rounding.
- Fixed `definitions.DelegatablePermissions` to skip negative sentinel transaction codes such as `"Invalid"` (`-1`), so `binary-codec` rejects `PermissionValue: "Invalid"` and does not decode `0` as `"Invalid"`.
- Fixed `Encode` to recognize numeric `TransactionType` codes for `UNLModify`, applying the canonical empty-`Account` override and `ErrInvalidUNLModifyAccount` validation consistently with string names.

#### dependencies

- Upgraded `github.com/bsv-blockchain/go-sdk` from v1.2.9 to v1.7.12 to fix 32-byte BIP32 hardened derivation when an intermediate hardened key begins with a zero byte and the next derivation is hardened, and to provide `ChildNonStandard` for legacy wallet recovery.
- Upgraded `golang.org/x/crypto` from v0.54.0 to v0.60.0 to include upstream security fixes (GO-2026-6303, GO-2026-6354, GO-2026-6355).

#### keypairs

- Fixed `keypairs.Validate` (and callers such as `xrpl.Multisign`) to reject weak Ed25519 public keys (small-order points and non-canonical y-coordinates) with `ErrInvalidPublicKeyFormat`, matching xrpld's `isWeakEd25519Key` check.

#### pkg/crypto

- Fixed `ED25519CryptoAlgorithm.Validate` to reject weak Ed25519 public keys (small-order points and non-canonical y-coordinates), matching xrpld's `isWeakEd25519Key` check.

#### xrpl/hash

- Fixed `SignTx` to normalize API v2 `Payment` `DeliverMax` to `Amount` (returning `ErrAmountAndDeliverMaxMustBeIdentical` when both differ) and strip known RPC response envelope fields on a private copy without mutating the caller's map, matching `TxTree` and `TxSigning`.
- Fixed `SignTx` to recognize numeric `TransactionType` codes for pseudo-transactions (`EnableAmendment`, `SetFee`, and `UNLModify`), matching `SignTxBlob`.

#### xrpl/ledger-entry-types

- Added `omitempty` to ledger entry fields that xrpld omits when 0 or absent so absent fields round-trip without re-emitting zero or empty values: `AMM.TradingFee`, `AuctionSlot.DiscountedFee`, `VoteEntry.TradingFee`, `Loan.TotalValueOutstanding`, `Loan.PrincipalOutstanding`, `Loan.GracePeriod`, `Loan.NextPaymentDueDate`, `Loan.PaymentRemaining`, `LoanBroker.DebtMaximum`, `Credential.SubjectNode`, `RippleState.LowNode`, and `RippleState.HighNode`. (Numeric fields omit `0`; string-backed `XRPLNumber` fields omit `""` rather than explicit `"0"`.)
- Removed `omitempty` from required ledger entry fields so JSON retains zero and empty values for `AccountRoot.Balance`, `AMM.LedgerEntryType`, `Check.DestinationNode`, `NFTokenOffer.OwnerNode`, `NFTokenOffer.NFTokenOfferNode`, `NFTokenPage.PreviousTxnID` and `NFTokenPage.PreviousTxnLgrSeq`.
- Top-level `null` now leaves a reused `Escrow`, `NFTokenOffer` or `Offer` unchanged, as it already did for `Check`. Previously it cleared those three values. [Decode through a pointer variable](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#clear-a-record-on-null) if `null` means absence. Amount errors include the field name.
- Fixed `FlatLedgerObject.EntryType` to return `""` instead of panicking when `LedgerEntryType` is absent or not a string.

#### xrpl/queries

- Removed `omitempty` from `Validated` on `account.ChannelsResponse`, `account.ObjectsResponse`, `amm.InfoResponse`, `clio.AccountSponsoringResponse`, `clio.NFTHistoryResponse`, `path.DepositAuthorizedResponse`, and `vault.Response` so `validated: false` survives JSON round trips.

#### xrpl/queries/account

- Fixed v1 `account_tx` response decoding to accept binary string `"meta"` payloads into `MetaBlob` without failing JSON unmarshaling, marked optional v2 `Transaction` fields with `omitempty`/`omitzero` so binary-mode entries omit empty JSON fields, and cleared stale fields when decoding into a reused v2 `Transaction`.
- Fixed v1 `account_info` `AccountData` decoding through RPC and WebSocket `GetResult` so embedded `AccountRoot` fields are preserved alongside `signer_lists`, preserved empty requested `signer_lists: []` (`omitzero`), and marked `NoRippleCheckResponse.Transactions` (v1 & v2) with `omitzero` so unrequested lists are omitted while empty `[]` is preserved.

#### xrpl/queries/amm

- `Info.UnmarshalJSON` now replaces the whole value on a successful object read. Omitted fields reset to zero values. [Merge partial updates explicitly](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#apply-partial-amm-updates) to keep previous fields. Top-level `null` and errors leave the value unchanged. Amount errors include `Info.Amount:` or `Info.Amount2:`.

#### xrpl/queries/common

- Fixed `UnmarshalLedgerSpecifier` to trim surrounding whitespace, parse quoted decimal ledger indices (such as `"29"`), and return `(nil, nil)` for JSON `null` instead of `LedgerIndex(0)`.

#### xrpl/queries/ledger

- Fixed `ledger_data` `types.State` (aliased by `v1/types.State`) JSON decoding so JSON-mode responses populate `State.LedgerObject`, `State.LedgerEntryType`, and `State.Index` instead of discarding the ledger entry body, and removed `omitempty` from `QueueData.AuthChange` (v1 & v2) so `auth_change: false` is preserved. `BaseLedger.AccountState` and `BaseLedger.Transactions` (v1 & v2) now use `omitzero` instead of `omitempty` so empty slices survive JSON round trips.

#### xrpl/queries/path

- Fixed v1 `FindCloseRequest.APIVersion()` and `FindStatusRequest.APIVersion()` to return `version.RippledAPIV1` instead of `0`.

#### xrpl/queries/subscription

- Changed `Response.Offers` (v1 & v2) from `omitempty` to `omitzero`, and added `Bids` and `Asks` with `omitzero`, so requested empty snapshots (`[]`) survive JSON round trips.

#### xrpl/queries/transactions

- Fixed `transaction_entry` `EntryRequest` (v1 & v2) to embed `common.BaseRequest` and implement `APIVersion()` and `Validate()`, satisfying both `rpc.XRPLRequest` and `websocket/interfaces.Request`.
- Fixed v1 `tx` `TxResponse` decoding to capture root-level JSON transaction payloads in `Tx` and binary string `"tx"`/`"meta"` payloads in `TxBlob`/`MetaBlob`, and cleared stale fields when decoding into a reused v2 `TxResponse` or `clio.NFTHistoryTransactions`.

#### xrpl/rpc

- Context-aware methods return `ctx.Err()` when the caller cancels while the response body is read.
- Fixed HTTP 200 responses with a top-level `error` field (such as `slowDown` or `tooBusy`) to return `*ClientError` instead of an empty response, rejecting non-string top-level `error` values (including `{"error":null}` without `result`) with `ErrResponseErrorFieldIsNotAString` (while still allowing JSON-RPC 1.0 `{"result":...,"error":null}` responses).
- Switched RPC request encoding from `github.com/json-iterator/go` to standard library `encoding/json` (removing the `jsoniter` dependency from the root module) so Go 1.24+ `omitzero` tags and `nil`-slice omission match WebSocket transport behavior.

#### xrpl/rpc, xrpl/websocket

- Fixed `DecodeResultInto` (backing RPC and WebSocket `GetResult`) to decode into a fresh zero target passed directly to `mapstructure` and replace the caller's target atomically on success, so custom `UnmarshalJSON` methods run consistently and reusing a destination struct across pages never retains stale fields.
- Unified WebSocket `formatRequest` to encode all requests via `encoding/json` with `UseNumber()`, preventing embedded Go struct fields (such as `BaseRequest`) from leaking onto the wire, and rejected nil or typed-nil requests in both RPC and WebSocket clients with `ErrInvalidRequestPayload`.
- Allowed `LastLedgerSequence` on inner `Batch` transactions during autofill, preserving supplied values and not autofilling absent inner values, while rejecting values outside the whole `uint32` numeric range with an error wrapping `types.ErrBatchInnerTransactionInvalid`.
- Fixed `Batch` autofill fee calculation to skip counterparty signer lookups on inner `LoanSet` transactions and to count `BatchSigners` entries already present when no explicit signer count is passed (single-signed entries with a non-empty `TxnSignature` and the full length of nested `Signers` arrays, such as `Autofill` after `SignMultiBatch` or multisigned simulation placeholders), without double-counting in `AutofillMultisigned`.
- Fixed `Batch` client helpers (`Autofill`, `SubmitTx`, address normalization, `NetworkID` policy, and fee calculation) to accept JSON-shaped `[]any` `RawTransactions` slices alongside `[]map[string]any` and to reject typed-nil wrapper or inner `RawTransaction` maps instead of panicking on map writes.
- Fixed legacy `FundWallet` to return `ErrCannotFundWalletWithoutClassicAddress` for a `nil` wallet and `ErrFaucetProviderRequired` when no faucet provider is configured instead of panicking.
- Fixed Batch autofill so it does not increment the first inner transaction `Sequence` for the outer `Account` when the outer Batch transaction uses a `TicketSequence`.

#### xrpl/transaction

- Fixed `GetBalanceChanges` to report exact balance deltas and return errors for malformed balance fields, values longer than 1024 characters, or issued-currency values with an exponent beyond ±256. Native `AccountRoot` balances use `DropsFromString`, which limits exponent magnitude to 17, requires whole non-negative drops, and returns errors matching `currency.ErrInvalidNativeAmount`, `currency.ErrNegativeNativeAmount`, or `currency.ErrFractionalDrops`. `GetBalanceChanges` then checks `Drops.IsValid` and returns an error matching `currency.ErrDropsToXrpExceedsMax` for a balance above `MaxNativeDrops`. Issued currency values use exponential notation below 1e-6 and from 1e21, matching xrpl.js.
- Fixed `Payment.Validate()` and `CheckCreate.Validate()` to reject malformed non-empty `InvoiceID` values with `ErrInvalidInvoiceID`.
- `BaseTx.Validate()` caps `Fee` at the native XRP limit. `PaymentChannelClaim.Validate()` requires a non-zero 64-character hex `Channel`, rejects unsupported flags and conflicting `TfClose` and `TfRenew` flags, caps `Balance` and `Amount` at the native XRP limit, rejects `Balance` above a supplied `Amount`, requires `Balance` and `PublicKey` with `Signature`, and validates `PublicKey` on signed claims as a 33-byte Ed25519 or compressed secp256k1 public key. `PaymentChannelFund.Validate()` requires a non-zero 64-character hex `Channel` and a positive `Amount` within the native XRP limit. `PaymentChannelCreate.Validate()` requires a positive `Amount` within the native XRP limit, rejects `Destination` matching `Account`, and validates `PublicKey` as a 33-byte Ed25519 or compressed secp256k1 public key.
- Fixed `Payment.Flatten()` path serialization so payments with non-empty `Paths` can be encoded and signed without an `invalid path set` error.
- `RawTransaction.Validate` now accepts an optional `LastLedgerSequence` on inner `Batch` transactions. Values must be whole numbers in the `uint32` range. Invalid values return an error wrapping `types.ErrBatchInnerTransactionInvalid`.
- Updated `NonDelegatableTransactionsMap` and `DelegateSet.Validate()` to reject `ConfidentialMPTHolderKeyUpdate`, `TransactionProposalCancel`, and `TransactionProposalCreate` per `xrpld 3.5.0`, and to reject unrecognized or retired permission names (including removed XChain permissions) with `ErrDelegateSetInvalidPermissionValue`.
- Fixed `IsPath` to validate every step in a path instead of returning after the first valid step, to reject hops that combine `Account` with `Currency` and `Issuer`, and to reject MPT hops followed by bare `Account` or `Issuer` hops or with zero/non-classic/mismatched issuers.
- Fixed native XRP currency detection in `IsAsset`, `IsIssuedCurrency`, `IsPath`, and AMM asset-pair validation (`AMMBid`, `AMMVote`, `AMMDelete`, `AMMDeposit`, `AMMWithdraw`) to recognize only exact `"XRP"` and the 40-zero hex currency code as native XRP, treating case variants such as `"XRp"`, `"xrP"`, and `"xrp"` as issued currencies, rejecting any non-empty issuer (including whitespace) on native XRP assets, and rejecting duplicate native XRP or non-XRP asset pairs across all five AMM transactions.
- Top-level `null` now leaves a reused `Clawback` or `EscrowCreate` unchanged. Previously it cleared the transaction. [Decode through a pointer variable](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#clear-a-record-on-null) if `null` means absence. Amount errors include the field name.
- Fixed `LoanSet.Validate()` to return `ErrInvalidCounterpartySignature` for a malformed `CounterpartySignature`: an unsupported `SigningPubKey`, a signature blob that is not whole-byte hex, a `TxnSignature` without `SigningPubKey`, `Signers` combined with a single-signature field, any signature field on an inner Batch transaction, or an invalid, duplicate, unsorted, or oversized `Signers` list. Unsigned and simulated placeholders are still allowed.
- Fixed `LoanSet.Validate()` to return `ErrLoanSetPaymentTotalInvalid` for an explicit zero `PaymentTotal`. `LoanSet.Flatten()` now includes any non-nil `PaymentTotal`, instead of dropping zero so that the ledger default applied.
- Fixed `OracleSet.Validate()` to reject a non-empty `Provider`, `URI`, or `AssetClass` that is not whole-byte hex of at most `OracleSetProviderMaxLength` (256), `OracleSetURIMaxLength` (256), or `OracleSetAssetClassMaxLength` (16) bytes, with `ErrOracleProviderInvalid`, `ErrOracleURIInvalid`, or `ErrOracleAssetClassInvalid`. `Provider` is now measured in decoded bytes, so a hex `Provider` of 129 to 256 bytes is valid. It also rejects a `LastUpdateTime` before the Ripple Epoch (946684800 Unix seconds), which xrpld always rejects with a fee-charging `tecINVALID_UPDATE_TIME`, with `ErrOracleLastUpdateTimeInvalid`.
- Fixed `VaultCreate.Validate()` to reject a supplied `WithdrawalPolicy` other than `types.VaultStrategyFirstComeFirstServe` (`1`) with `ErrVaultCreateWithdrawalPolicyInvalid`; omitting the field still uses the default.
- Fixed `LoanSet.Flatten()` to keep explicit zero values for `OverpaymentFee`, `InterestRate`, `LateInterestRate`, `CloseInterestRate`, `OverpaymentInterestRate`, `PaymentInterval`, and `GracePeriod` (matching `json.Marshal` and preventing xrpld from applying its default of 60 to `PaymentInterval` and `GracePeriod`), and fixed `LoanSet.Validate()` to reject an explicit zero `PaymentInterval` with `ErrLoanSetPaymentIntervalInvalid` and a `GracePeriod` below 60 or above `PaymentInterval` (60 when omitted) with `ErrLoanSetGracePeriodInvalid`.
- Fixed `LoanSet.Validate()` to reject a typed inner Batch `LoanSet` (with `TfInnerBatchTxn`) that omits `Counterparty` with `ErrLoanSetInnerBatchCounterpartyRequired` when validating the `LoanSet` before flattening it into a `Batch`.
- Fixed `AMMWithdraw.Validate()` to skip `LPTokenIn` validation when omitted (unblocking withdrawals such as `TfWithdrawAll` and `TfSingleAsset`), and fixed `IsIssuedCurrency` to accept `*types.IssuedCurrencyAmount` pointers while rejecting typed nil pointers.
- Fixed `PaymentChannelFund.Validate()` to remove the non-deterministic local `time.Now()` check on `Expiration` (deprecating `ErrInvalidExpiration`).
- Fixed `TxMetadataBuilder.TransactionIndex` to omit `omitempty` so `TransactionIndex: 0` is preserved during JSON serialization (matching `TxObjMeta` and `xrpld`).
- `BaseTx.Flatten` now emits `"Fee": "0"` for zero-fee transactions with `types.TfInnerBatchTxn` set. It also preserves an explicit empty `SigningPubKey` when `Signers` is populated so multisigned transactions round-trip through typed structs.
- Fixed lending and vault `STNumber` validation (`LoanSet`, `LoanBrokerSet`, `VaultCreate`, `VaultSet`) to parse with `binary-codec/types.ParseNumber` (wrapping the underlying parse cause), preserve explicit zero rates on `LoanBrokerSet.Flatten()`, and align preflight rules across `LoanSet`, `LoanBrokerSet`, `LoanBrokerCoverClawback`, `LoanBrokerCoverWithdraw`, `LoanBrokerCoverDeposit`, `LoanBrokerDelete`, `LoanDelete`, `LoanManage`, `LoanPay`, `VaultCreate`, and `VaultSet` (rejecting zero ledger IDs, immutable update fields with `LoanBrokerID`, `DebtMaximum` above `9223372036854775807`, negative `AssetsMaximum` or fee values, invalid IOU/MPT or brokerless clawbacks including explicit empty `LoanBrokerID`, zero deposit/withdrawal/payment amounts, zero `Destination`, odd-length `Data`, and any two non-universal `LoanManage` flag bits, wrapping `ErrInvalidFlags` in `ErrLoanManageFlagsConflict` and `ErrLoanPayMutuallyExclusiveFlags`, and both `ErrInvalidIssuer` and `ErrZeroAccountID` in `ErrLoanBrokerCoverClawbackIssuerZero`).

#### xrpl/transaction/types

- Fixed `Signer.Flatten()` and `SignerData.Flatten()` to always write `Account`, `SigningPubKey`, and `TxnSignature`, including empty placeholder values required for simulation.
- Updated `UnmarshalCurrencyAmount` to trim RFC 8259 JSON whitespace and return `(nil, nil)` for JSON `null`, so decoders treat explicit `null` amount fields as absent.
- Fixed nil-receiver panics in `AuthorizeCredentialList.Validate()` (returns `ErrEmptyCredentials`), `AuthorizeCredentials.IsValid()` (returns `false`), and `CredentialType.IsValid()` (returns `false`).
- Fixed `IssuedCurrencyAmount.IsZeroAmount()` to delegate to `binary-codec/types.VerifyIOUValue`, so zero values with large exponents (such as `"0e999999999999999999999"`) match the wire encoder.

#### xrpl/wallet

- Fixed `SignMultiBatch` to accept the `Sponsor` of a co-signed inner transaction (carrying a `SponsorSignature` placeholder) as a batch signer, to compare batch signer accounts by decoded `AccountID` for classic and X-address equivalence (including canonical outer `Account` normalization), and to reject nil transactions, self-multisigned `BatchSigner` entries (`ErrBatchMultisignSelf`), missing or invalid outer `Account`, missing `TfInnerBatchTxn` flags, invalid inner sponsor fields, and tagged or zero-account `BatchAccount`/`MultisignAccount` values.
- Fixed `CombineBatchSigners` to normalize `BatchSigner` accounts to canonical classic addresses, filter the outer submitter and duplicate signers by decoded `AccountID`, merge nested `Signers` across multisigned fragments for the same `BatchSigner.Account`, verify every non-submitter signature against the Batch signing payload (`ErrInvalidBatchSignature`), reject self-multisigned nested `Signers` (`ErrBatchMultisignSelf`), and reject mixed single-signed and multisigned fragments for the same `BatchSigner.Account` with `ErrIncompatibleBatchSigners`.
- Fixed `AuthorizeChannel` to sign payment channel claims in `[2^56, currency.MaxNativeDrops]` drops accurately (removing the prior `0x40` prefix-mask corruption) while enforcing the `[0, currency.MaxNativeDrops]` (`0` to `100000000000000000` drops) cap with `ErrInvalidPaymentChannelClaimAmount`.
- Fixed `Wallet.Sign` and `Wallet.Multisign` so `Payment` transactions carrying `DeliverMax` normalize `DeliverMax` to `Amount` on the signing copy before encoding (including numeric `TransactionType` `0`, returning `ErrAmountAndDeliverMaxMustBeIdentical` when both differ), instead of signing a blob without an `Amount` field. Payment `DeliverMax` normalization is now shared across `Sign`, `Multisign`, `SignAsSponsor`, `xrpl/rpc`, and `xrpl/websocket`.
- Updated `SignLoanSetByCounterparty` and `SignLoanSetByCounterpartyBlob` to accept a multisigned first-party signature and resolve numeric `TransactionType` `80` in the map-based API. The combine helpers (`CombineLoanSetCounterpartySigners`, `CombineLoanSetCounterpartySignersBlob`) now require a complete first-party signature and enforce canonical counterparty multisigner rules (see Breaking Changes); blob wrappers already decoded numeric codes to names.

#### xrpl/websocket

- Canceling a context-aware request no longer closes the shared connection while its write is in progress. The write stays bounded by `WithTimeout`, and late `response` frames for IDs with no pending request are ignored; unmatched `type: "error"` frames still reach `OnError`.
- Fixed WebSocket response dispatch to classify stream notifications (including `path_find` frames carrying a numeric `id`) before matching pending request IDs, so a stream frame cannot resolve an unrelated active request.
- Context-aware methods return `ctx.Err()` on cancellation, as documented, instead of a custom cancellation cause.
- Canceling a context-aware request now stops its wait for a connection that is in progress. The connection attempt continues.
- Fixed `type: "error"` frames (such as `jsonInvalid`) with JSON string or object `value` payloads to fail the matching pending request immediately (including during `Connect`, as well as uncorrelated handshake errors) instead of timing out or reporting `ErrUnknownStreamType`, and to deliver unmatched error frames to `OnError`.
- Fixed typeless and uncorrelated server error frames (including `{"error":"slowDown"}`, `{"status":"error","error_message":"..."}`, and non-string JSON-RPC 2.0 `error` objects) to deliver errors to `OnError` and fail `Connect` immediately, while ensuring `status: "error"`, `type: "error"`, and `error_message`-only responses produce `*ErrorWebsocketClientXrplResponse`.

## [v0.3.1]

Core-library changes since `v0.3.0`, including the core changes from `v0.3.1-mpt.0`. The original [pre-release notes](https://xrplf.github.io/xrpl-go/changelog/v0.3.x/v0_3_1_mpt_0) remain available.

### Added

#### address-codec

- Added `DecodeAddress()` to resolve classic and X-addresses to their decoded AccountID, and `IsZeroAccountID()` to identify ACCOUNT_ZERO.

#### binary-codec

- Added XLS-96 confidential MPT fields and definitions for `ConfidentialMPTSend`, `ConfidentialMPTConvert`, `ConfidentialMPTConvertBack`, `ConfidentialMPTMergeInbox`, and `ConfidentialMPTClawback`. `ConfidentialOutstandingAmount` uses decimal-string serialization.
- Added the `tecBAD_PROOF`, `tecNO_SPONSOR_PERMISSION`, `temBAD_CIPHERTEXT`, `tefBAD_PATH_COUNT`, `tefNO_DST_PARTIAL`, and `terNO_PERMISSION` transaction result mappings.
- Added single-sign and multisign encoders for counterparty and sponsor roles using the `fixCleanup3_4_0` signing prefixes.

#### pkg/crypto

- Added `IsCompressedSECP256K1Point()` to validate compressed secp256k1 curve points and `CompressedSECP256K1PointByteLength` for their encoded size.

#### pkg/hexutil

- Added `DecodeFixedHex()` to decode hexadecimal values and enforce their decoded byte length.

#### pkg/mptsizes

- Added CGo-free XLS-96 wire-size constants shared by the transaction models and native bindings. The bindings check these constants against the vendored `mpt-crypto` headers at compile time.

#### xrpl/flag

- Added `ContainsAny` to check whether any bits in a flag mask are set.

#### xrpl/hash

- Added `MPToken()` and `MPTokenIssuance()` helpers for computing MPT ledger-entry keylet indexes.

#### xrpl/ledger-entry-types

- Added confidential balance and encryption-key fields to `MPToken` and `MPTokenIssuance`.
- Added optional `VaultID` and `LoanBrokerID` fields to `AccountRoot`, preserving pseudo-account links in typed ledger and `account_info` responses.
- Added the `Sponsorship` ledger model and factory support, sponsor fields on supported ledger entries, and sponsorship counters on `AccountRoot`. Optional budgets and counters preserve absent versus explicit zero values. Network use requires the `Sponsor` amendment.
- Added optional `LEVersion`, `VaultKind`, `SubscriptionDate`, and `RedemptionDate` fields to `Vault` for `LendingProtocolV1_1`.

#### xrpl/queries

- Added `account_sponsoring` models and RPC/WebSocket client methods. Requires a server supporting this method, identified as Clio-only by XRPL.js.
- Added the optional `account_objects.sponsored` filter, the sponsorship object type, and `ledger_entry` sponsorship selectors by object ID or sponsor/sponsee pair.

#### xrpl/queries/vault

- Added `AssetScale`, `MaximumAmount`, `TransferFee`, `MPTokenMetadata`, `LockedAmount`, and `ReferenceHolding` to typed `vault_info` share responses.
- Added optional `LEVersion`, `VaultKind`, `SubscriptionDate`, and `RedemptionDate` fields to typed `vault_info` responses.

#### xrpl/rpc, xrpl/websocket

- Added the required 10x base fee for confidential MPT transactions during autofill, including inner Batch transactions, plus the normal per-signer surcharge.
- Added X-address normalization for `Sponsor`, `Sponsee`, and `CounterpartySponsor`, with embedded tags rejected.
- Added `ValidateSponsorship` and `ValidateSponsorshipContext` for opt-in checks of sponsorship signature requirements and fee budgets against the current ledger. They reuse the transaction sponsorship rules without modifying the input. `SponsorshipValidation` reports the outcome, entry, and fee checked. Only `entryNotFound` means an absent entry. Other lookup errors and mismatched entries are returned as errors. Autofill and submission remain unchanged by this optional check.

#### xrpl/transaction

- Added the five XLS-96 confidential MPT transaction models with amount, encryption-key, blinding-factor, ciphertext, commitment, and proof-size validation. `ConfidentialMPTSend` supports `DestinationTag` and rejects duplicate tags in the destination X-address.
- Added `IssuerEncryptionKey` and `AuditorEncryptionKey` to `MPTokenIssuanceSet`. An auditor key requires an issuer key in the same transaction, and neither can be combined with `Holder`.
- Added `IsMPTokenIssuer()` to check whether an address is the issuer encoded in an MPT issuance ID.
- Added `ErrZeroAccountID`, `ErrAccountZero`, `ErrDelegateZero`, `ErrDelegateTagNotAllowed`, `ErrSignerAccountZero`, and `ErrSignerAccountTagNotAllowed` for field-specific address validation. Wrapped conditions remain matchable with `errors.Is`.
- Added `ErrAccountIDTagNotAllowed` and `ErrDuplicateXAddressTag` as aliases of the binary-codec sentinels, so validation and encoding share error identities.
- Added `InspectSponsorFields` for non-mutating sponsorship validation before autofill, returning the typed sponsor signature while preserving field presence.
- Added common sponsorship fields, fee and reserve flags, and sponsor signature validation, including Batch inner transaction checks. Pseudo-transactions reject sponsorship with `ErrPseudoTransactionSponsorship`. Sponsor multisignatures require at most 32 signers in strict decoded AccountID order. Network use requires the `Sponsor` amendment.
- Added `SponsorshipSet` and `SponsorshipTransfer` transactions with operation flags, signed budget deltas, and validation for counterparty, deletion, reserve sponsorship, and account-level sponsor authorization rules. Network use requires the `Sponsor` amendment.
- Added `LedgerStateFixTx`, `SponsorshipSetTx`, and `SponsorshipTransferTx` transaction type constants.
- Added the Payment `TfSponsorCreatedAccount` flag and setter, with validation for native XRP amounts and incompatible fields and flags. Network use requires the `Sponsor` amendment.
- Added `IsNonZeroDomainID` to check 64-character hexadecimal domain IDs excluding zero, without checking ledger existence or permissions. `IsDomainID` still accepts zero.
- Added closed-ended VaultCreate fields with investment-period validation and top-level VaultDelete `MemoData` for `LendingProtocolV1_1`.
- Added `CredentialIDs` to VaultWithdraw and LoanBrokerCoverWithdraw. These fields require `Credentials` and `fixCleanup3_4_0`.

#### xrpl/wallet

- Added non-mutating `SignAsSponsor` and `CombineSponsorSigners` helpers, with map/blob APIs and examples. Co-signing preserves account signatures and requires the `Sponsor` and `fixCleanup3_4_0` amendments.
- Added `AddPreFundedSponsor` to attach sponsorship fields to an unsigned copy before autofill and account signing. It does not create or fund a ledger Sponsorship entry.

### Changed

#### module

- Separated the confidential cryptography and builders introduced in `v0.3.1-mpt.0` into the optional `github.com/Peersyst/xrpl-go/confidential` module, first released as `v0.1.0`. Core retains protocol models, codecs, clients, and wallet signing without a dependency on the native helpers. Core Go module downloads no longer include the confidential native bundles. Repository clones and GitHub source archives still contain both modules.

#### binary-codec

- Updated binary definitions to a rippled 3.4.0 development build (`21890d9d`), including new protocol fields and removal of unused Hook field definitions.
- `FeeAmountDelta` now accepts negative XRP strings and rejects non-string values, including IOU and MPT objects. Ordinary amount encoding is unchanged.

#### development

- Root `./...` commands now check core only. Use `make workspace` and the separate confidential test and lint targets for paired development. Core and confidential CI and releases are scoped to the selected module.

#### xrpl/queries/transactions

- Deprecated `SimulateRequest.ValidateNetworkID` and the simulation input-validation error values, retaining them for source compatibility. `Validate` and `ValidateNetworkID` now only reject nil requests.

#### xrpl/rpc, xrpl/websocket

- `Simulate` now delegates request validation to the server, including input selection, signatures, blob syntax, and `NetworkID`. Removed simulation-specific network identity discovery. Nil-request protection and response validation remain enabled.
- `ErrRawTransactionsFieldMissing`, `ErrRawTransactionFieldMissing`, `ErrCouldNotGetBaseFeeXrp`, `ErrCouldNotFetchOwnerReserve`, `ErrLoanBrokerIDRequired`, and `ErrCouldNotFetchLoanBrokerOwner` now share values across both clients, so `errors.Is` matches an error raised by either client.
- Deprecated `ErrFeeFieldMissing`, `ErrCounterpartyRequired`, and `ErrFailedToParseFee`. Fee calculation no longer returns them.
- Autofill fetches the network fee once per transaction instead of once per inner Batch transaction, reducing repeated `server_info` requests.

#### xrpl/transaction

- `BaseTx.Validate()` now rejects ACCOUNT_ZERO for `Account` and `Delegate`, and rejects tagged X-addresses for `Delegate`. Consensus-generated pseudo-transactions remain exempt from the Account zero check.
- Transaction multisigner validation now rejects more than 32 signers, duplicate accounts, and lists not ordered by decoded AccountID. Validation does not reorder signers.
- `ErrClawbackHolderTagNotAllowed` now wraps `ErrAccountIDTagNotAllowed`, preserving consistent `errors.Is` checks and adding the wrapped reason to its message.

#### xrpl/wallet

- LoanSet counterparty signing now uses role-specific prefixes and requires `fixCleanup3_4_0` on the target network. For networks without this amendment, use a previous library release.

### Fixed

#### dependencies

- Raised the minimum Go version from 1.25.12 to 1.25.13 to fix the `net/url` quadratic path-resolution vulnerability (GO-2026-6218).

#### xrpl/ledger-entry-types

- Fixed `Check.SendMax` JSON decoding to select the concrete amount type and preserve all other fields. Failed decoding leaves the receiver unchanged. Successful object decoding replaces its contents, while top-level `null` remains a no-op.
- Fixed JSON decoding to preserve `index` in `Offer` and `NFTokenOffer`.
- Fixed failed JSON decoding to leave existing `Escrow`, `NFTokenOffer`, `Offer`, and `PriceData` values unchanged.

#### xrpl/rpc, xrpl/websocket

- Fixed fee calculation for transactions whose fee is a multiple of the base fee. Multipliers now apply to the exact load-adjusted network fee, and the total is rounded once. Batch inner fees are summed at the same precision.
- Fixed AccountDelete autofill to reject outstanding sponsorship obligations with `ErrAccountHasSponsorshipObligations` and a supplied destination that does not identify the account's sponsor with `ErrAccountDeleteSponsorMismatch`.

#### xrpl/transaction

- Fixed failed JSON decoding to leave an existing `EscrowCreate` value unchanged.
- Reject zero `DomainID` references in Payment, OfferCreate, MPTokenIssuanceCreate, and VaultCreate. Preserve zero-domain clearing in MPTokenIssuanceSet and VaultSet.
- Reject an empty `MPTokenIssuanceSet.DomainID` during validation instead of failing later during binary encoding. Use 64 zero digits to request domain removal.
- Compare decoded account identities in BaseTx Delegate checks and in DepositPreauth, NFTokenCreateOffer, SetRegularKey, DelegateSet, NFTokenMint, NFTokenModify, MPTokenAuthorize, and MPTokenIssuanceSet self-reference checks, so equivalent classic and X-addresses cannot bypass them. AMMClawback now accepts equivalent address forms in its asset issuer/account check.
- Reject tagged X-addresses and ACCOUNT_ZERO in `Signers` with `ErrSignerAccountTagNotAllowed` and `ErrSignerAccountZero`, respectively.
- Reject `ConfidentialMPTConvert` and `SponsorshipTransfer` permissions in `DelegateSet` because these transaction types are not delegatable.
- Reject odd-length `VaultCreate.Data` hex during validation instead of failing later during binary encoding.

#### xrpl/transaction/types

- Fixed `CredentialIDs.IsValid()` to require one to eight distinct, nonzero 256-bit hexadecimal IDs. This tightens validation of previously accepted lists. Zero IDs are rejected offline without checking `fixCleanup3_4_0` activation.

## [v0.3.0]

### BREAKING CHANGES

#### binary-codec

- `EncodeForSigningBatch` now creates the `BatchV1_1` signing payload from xrpld 3.3.0 and requires the outer `account` and effective `sequence`. The optional `batchAccount` binds the Batch signer. `signerAccount` binds a nested multisigner account and is valid only when `batchAccount` is also present. The obsolete `Batch` signing payload is no longer supported. Added `ErrBatchAccountFieldNotFound`, `ErrBatchSequenceFieldNotFound`, and `ErrBatchSignerAccountWithoutBatchAccount` for these requirements.
- `EncodeQuality` now normalizes nonzero values to a 16-digit mantissa and accepts only normalized exponents from -96 through 80. This rejects some extreme values that v0.2.0 accepted, such as `1e-85`.
- Removed the unused `ErrBatchTxIDNotString` sentinel. Invalid transaction ID collection types continue to return `ErrBatchTxIDsNotArray`.
- Renamed the `UInt384` and `UInt512` protocol type definitions to `Hash384` and `Hash512`, and removed the `tecHOOK_REJECTED` and `tecNO_DELEGATE_PERMISSION` transaction result mappings.
- Removed `types.MaxDrops`. Use `currency.MaxNativeDrops` for the maximum native XRP amount in drops.

#### dependencies

- Raised the minimum Go version from 1.24.3 to 1.25.12 to include upstream standard-library security fixes.

#### keypairs

- `DeriveClassicAddress` now accepts only Ed25519 and compressed secp256k1 public keys. Uncompressed secp256k1 and other unsupported public-key encodings return `ErrInvalidPublicKeyFormat`.

#### pkg/crypto

- `SECP256K1CryptoAlgorithm.Sign` now returns `ErrInvalidPrivateKey` directly for malformed hexadecimal private keys instead of wrapping the hexadecimal decode error. Ed25519 signing continues to preserve its wrapped decode error.

#### xrpl/hash

- `SignTx` and `SignTxBlob` now reject partial, empty, malformed, or mixed single-sign/multisign structures. Multisigned transactions require an explicit empty top-level `SigningPubKey`. Inner Batch transactions remain hashable only in their canonical unsigned shape with an explicit empty `SigningPubKey` and no `TxnSignature` or `Signers`. Consensus-generated `EnableAmendment`, `SetFee`, and `UNLModify` pseudo-transactions remain hashable without account signatures. Deprecated `ErrMissingSignature` is now an alias of `ErrNonSignedTransaction`, so `errors.Is` matches either name.

#### xrpl/common

- Changed `DefaultFeeCushion` from `float32` to `float64` and `DefaultMaxFeeXRP` from `float32` to a decimal string.

#### xrpl/currency

- Replaced the deprecated `float64` constant `DropsPerXrp` with the exact untyped constant `DropsPerXRP`. This is a source-breaking rename, use `DropsPerXRP` or the native amount conversion helpers.

#### xrpl/ledger-entry-types

- Changed MPT ledger amount fields from `uint64` to quoted base-10 strings. Changed `MPToken.OwnerNode` and `MPTokenIssuance.OwnerNode` from `uint64` to hexadecimal strings. `MPTokenIssuance` JSON now omits absent `AssetScale`, `TransferFee`, and `MPTokenMetadata` fields.
- Changed `Oracle.OwnerNode` and `Escrow.IssuerNode` from `uint64` to hexadecimal strings. Changed `PriceData.AssetPrice` from `uint64` to `*uint64`, use `ledger.AssetPrice` to set a value. `PriceData` now decodes `rippled` hexadecimal price strings, preserves absent and explicit zero prices, and accepts the XLS-47 `Scale` range through 20. `PriceData.Flatten` omits `Scale` when `AssetPrice` is absent, while `PriceData.Validate` rejects a nonzero `Scale` without a price. Added the missing `Oracle.LedgerEntryType` and `Oracle.Flags` fields.
- Replaced the v0.2.0 `MPTokenIssuance.MutableFlags` model and `LsmfMPT*` constants with the rippled 3.3.0 `ImmutableFlags` model and `LsifMPT*` constants. Set bits now identify capabilities and fields that can no longer change.

#### xrpl/queries

- `EntryRequest.Validate` now requires exactly one top-level selector instead of accepting requests with no selector or multiple selectors. `EntryRequest.Index` now omits an empty value from JSON.

#### xrpl/queries/server

- Changed `types.Info.NetworkID` from `uint` to `*uint32`, so callers must check for `nil` before dereferencing the server-reported network ID. Current self-hosted rippled nodes can omit `server_info.network_id`: rippled sends it only when a network ID is configured, and the example configuration stanza is disabled by default. This is not only an old-server case. Clients can use `rpc.WithNetworkIdentity` or `websocket.ClientConfig.WithNetworkIdentity` with trusted deployment values.
- Changed `ClosedLedger.BaseFeeXRP` from `float32` to `*float64` so fee calculation starts with binary64 precision and callers can distinguish a missing or null value from an explicit zero.
- Changed the normalized `types.Info` load factor fields from `uint` to `float64` so fractional `server_info` values are accepted. A missing `load_factor` now uses the protocol default of `1` instead of `0`.
- Renamed `types.Info.LoadFactorFeeEscelation` to `LoadFactorFeeEscalation` and corrected its JSON tag to `load_factor_fee_escalation`.
- Changed `types.ClosedLedgerState.BaseFee` and `ReserveBase` from `float32` to `uint64`, and `ReserveInc` from `float32` to `*uint64`, because `server_state` reports these values as integer drops. The pointer distinguishes a missing or null owner reserve from an explicit zero.
- Changed `types.LedgerState.BaseFee` and `ReserveBase` from `uint` to `uint64`, and `ReserveInc` from `uint` to `*uint64`, so drop values are architecture-independent and callers can distinguish a missing or null owner reserve from an explicit zero.

#### xrpl/queries/clio

- Changed `LedgerInfo.BaseFeeXRP` and `LedgerInfo.ReserveIncXRP` from `float32` values to `*float64` pointers so Clio responses preserve missing or null fee data separately from explicit zero.

#### xrpl/rpc

- Changed `WithFeeCushion` from `float32` to `float64` and `WithMaxFeeXRP` from `float32` to a decimal string so fee configuration preserves binary64 inputs and exact decimal caps.
- Replaced the public client `NetworkID` field with the mutex-guarded `NetworkIdentity()` snapshot accessor, which returns `(*uint32, string)` for the network ID and build version. A nil network ID means discovery has not completed. An omitted `server_info.network_id` resolves to rippled's default network ID `0`. Use `WithNetworkIdentity(networkID, buildVersion)` with a non-empty build version to bypass discovery with trusted deployment values. An empty build version leaves the identity incomplete, so the client performs discovery.
- Replaced the exported `ErrMismatchedTag` struct type with an error sentinel of the same name. Replace struct literals and `errors.As` checks with `errors.Is(err, rpc.ErrMismatchedTag)`.
- Submit preflight now requires a complete single-sign or multisign structure, including an explicit empty top-level `SigningPubKey` for multisigned transactions. Partial signing fields now return `ErrInvalidSignedTransaction`. `SubmitMultisigned` returns `ErrTransactionNotMultisigned` for another signing form, `ErrSignerDataIsEmpty` remains as a deprecated compatibility alias.
- `DeliverMax` normalization is Payment-only. Other transaction types do not rewrite this field.
- Removed `ErrTransactionNotFound`. Reliable submission now treats exact `txnNotFound` responses as a pending state until validation, expiry, finality transport failure, or context cancellation.

#### xrpl/testutil

- Added `NetworkIdentity`, `GetServerDefinitions`, and `Simulate` to the integration `Client` interface. External implementations and generated mocks of this test interface must implement these methods.
- `NewRunner` now replaces zero `WalletCount` and `MaxRetries` values with their defaults and modifies those fields in the supplied `RunnerConfig`. `WithWallets(0)` and `WithMaxRetries(0)` no longer preserve explicit zero values.

#### xrpl/transaction

- Replaced the v0.2.0 Dynamic MPT `MutableFlags` fields with rippled 3.3.0 `ImmutableFlags` fields on `MPTokenIssuanceCreate` and `MPTokenIssuanceSet`. Use `types.ImmutableFlags` and the `TifMPT*` constants and setters to make issuance capabilities or fields permanently immutable.
- Moved `MPTokenIssuanceSet` capability enablement into transaction `Flags`. Use `TfMPTSetCanLock` (`0x04`), `TfMPTSetRequireAuth` (`0x08`), `TfMPTSetCanEscrow` (`0x10`), `TfMPTSetCanTrade` (`0x20`), `TfMPTSetCanTransfer` (`0x40`), `TfMPTSetCanClawback` (`0x80`), and `TfMPTSetCanHoldConfidentialBalance` (`0x100`). `Validate` accepts universal transaction flags and rejects unsupported bits.
- Removed the v0.2.0 `MutableFlags` constants, set and clear methods, helper, and validation errors. The rippled 3.3.0 model permits capability flags with metadata, transfer-fee, and immutability changes, but not with lock or unlock operations. A `Holder`-only transaction is rejected as empty, it must include a lock or unlock flag.
- Added `types.MPTAmount` for quoted base-10 MPT values and changed `MPTokenIssuanceCreate.MaximumAmount` from `*types.XRPCurrencyAmount` to `*types.MPTAmount`. When present, `MaximumAmount` must be in the range `1..2^63-1`. `types.MaxMPTAmount` exposes the upper bound, and `types.ErrInvalidMPTAmount` reports invalid quoted values.

#### xrpl/wallet

- `types.BatchSignable` now includes the outer `Account`, effective `Sequence`, optional `BatchAccount`, and optional `SignerAccount` required by `BatchV1_1`. `FromBatchTransaction` and `FromFlatBatchTransaction` require a non-empty outer account and exactly one nonzero `Sequence` or `TicketSequence`. Added `ErrAccountFieldIsNotAString`, `ErrSequenceFieldIsNotAnUint32`, `ErrTicketSequenceFieldIsNotAnUint32`, `ErrBatchSequenceAndTicket`, and `ErrBatchSequenceNotSet` for invalid constructor input. `Equals` now also compares the outer account and effective sequence. Old unkeyed literals no longer compile. Old keyed literals that omit `Account` or `Sequence` compile but cannot create a valid signing payload. Existing Batch signature fragments must be recreated.

#### xrpl/websocket

- Changed `ClientConfig.WithFeeCushion` and `DefaultFeeCushion` from `float32` to `float64`, changed `ClientConfig.WithMaxFeeXRP` and `DefaultMaxFeeXRP` from `float32` to decimal strings. Fee configuration now preserves binary64 inputs and exact decimal caps.
- Replaced the public client `NetworkID` field with the mutex-guarded `NetworkIdentity()` snapshot accessor, which returns `(*uint32, string)` for the network ID and build version. A nil network ID means discovery has not completed. An omitted `server_info.network_id` resolves to rippled's default network ID `0`. Use `ClientConfig.WithNetworkIdentity(networkID, buildVersion)` with a non-empty build version to bypass discovery with trusted deployment values. An empty build version leaves the identity incomplete, so the client performs discovery.
- Changed `Client.Connect` to request `server_info` before it starts the background reader. A request, response, or identity failure now fails `Connect` and closes the new connection. An omitted `network_id` resolves to rippled's default network ID `0`.
- `Client.Connect` no longer replaces an active or in-progress connection and now returns `ErrAlreadyConnected`.
- Added the exported `Err` field to `ErrMaxReconnectionAttemptsReached`. Unkeyed literals such as `ErrMaxReconnectionAttemptsReached{3}` no longer compile. Use keyed literals such as `ErrMaxReconnectionAttemptsReached{Attempts: 3}`.
- Submit preflight now requires a complete single-sign or multisign structure, including an explicit empty top-level `SigningPubKey` for multisigned transactions. Partial signing fields now return `ErrInvalidSignedTransaction`. `SubmitMultisigned` returns `ErrTransactionNotMultisigned` for another signing form, `ErrSignerDataIsEmpty` remains as a deprecated compatibility alias.
- `DeliverMax` normalization is Payment-only. Other transaction types do not rewrite this field.
- Removed `ErrTransactionNotFound`. Reliable submission now treats exact `txnNotFound` responses as a pending state until validation, expiry, finality transport failure, or context cancellation.

### Added

#### binary-codec

- Added serialization definitions for `ReferenceHolding`, `TakerPaysMPT`, and `TakerGetsMPT`.
- Added `types.RawFieldValueOverrides` and `STObject.FromJSONWithRawFieldValueOverrides` for controlled raw field-value serialization.

#### documentation

- Added a v0.2.0-to-v0.3.0 upgrade guide and versioned v0.3.x changelog pages, and expanded package documentation for currency, hashing, ledger entries, queries, transactions, RPC, and WebSocket usage.

#### development

- Added an xrpld localnet integration runner and CI workflow, with configurable image, configuration, and container settings.

#### keypairs

- Added `ErrInvalidPrivateKeyFormat` and `ErrInvalidPublicKeyFormat`, which wrap `ErrInvalidCryptoImplementation` for backward-compatible `errors.Is` checks without exposing key material.

#### pkg/typecheck

- Added `ToString` to convert plain and named string values through one shared helper.

#### xrpl/currency

- Exported the typed `MaxNativeDrops` constant for the maximum native XRP amount in drops.
- Added the exact, immutable `Drops` arithmetic type for non-negative drop quantities, with drops and XRP constructors, fraction-preserving arithmetic, comparison, rounding, and formatting methods. Constructors accept valid non-canonical decimal inputs up to 1024 bytes but do not enforce `MaxNativeDrops`; callers must validate the protocol limit before encoding or submission. Added `ErrInvalidNativeAmount`, `ErrNegativeNativeAmount`, `ErrInvalidDecimalMultiplier`, `ErrFractionalDrops`, and `ErrDropsDivisionByZero` for validation failures.

#### xrpl/flag

- Added `ContainsOnly` to check that a flag value contains no bits outside an allowed mask.

#### xrpl/ledger-entry-types

- Added `MPTokenIssuance.ReferenceHolding`, `DirectoryNode.TakerPaysMPT`, and `DirectoryNode.TakerGetsMPT`, plus the `LsfMPTAMM` flag and `SetLsfMPTAMM` setter for AMM-owned MPT holdings.
- Added `LsfMPTCanHoldConfidentialBalance` and `SetLsfMPTCanHoldConfidentialBalance` for the rippled 3.3.0 MPT confidential-balance capability.

#### xrpl/queries

- Added query field coverage for account lines (`ignore_default` request and `limit` response), AMM info (`account`, frozen flags, auction `time_interval`), NFT offer pagination (`limit`/`marker`), vault current-ledger metadata, and v1 account NFT ledger metadata, with default and v1 JSON serialization fixtures including the AMM expired-slot interval sentinel.
- Expanded typed `ledger_entry` selector support with Clio deleted-entry metadata and distinct JSON (`node`) and binary (`node_binary`) responses across RPC and WebSocket transports. Responses must contain exactly one non-empty payload.
- Added typed `server_definitions` support for validated full, legacy, and hash-only protocol definitions. Validation rejects null or incomplete core sections, accepts the five enhanced sections independently, and requires hash-only responses to match the request hash. Response values can be marshaled before they are complete, while decoding and explicit validation enforce wire requirements. RPC and WebSocket integration tests cover full and hash-only response forms.
- Added XLS-69 `simulate` dry runs to the RPC and WebSocket clients, with JSON and binary responses and validated JSON or opaque hexadecimal blob requests. JSON requests support server-autofilled NetworkID values and validate supplied NetworkID values against the client target network, with RPC identity discovery when needed. They permit non-empty `SigningPubKey` values and unsigned `Signers` or `BatchSigners` entries. They reject non-empty `TxnSignature` values in the transaction or supported signer entries. Blob requests check hexadecimal syntax and delegate transaction, signature, and NetworkID validation to the server. Response values can be marshaled before they are complete, while decoding and request-mode validation remain strict. Integration tests cover JSON and binary simulations.
- Added `ErrInvalidEntryRequest`, `ErrInvalidEntrySelector`, `ErrInvalidBridgeSelector`, and `ErrInvalidEntryResponse` for typed `ledger_entry` validation failures.

#### xrpl/queries/amm

- Added `ledger_hash` and `ledger_index` fields to `InfoRequest`, and `ledger_current_index` to `InfoResponse` for open-ledger responses.

#### xrpl/queries/subscription/types

- Added `BookChangesStreamType` for the `bookChanges` subscription notification discriminator.

#### xrpl/transaction

- Added centralized transaction type constants and `IsPseudoTransactionType` classification for `EnableAmendment`, `SetFee`, and `UNLModify`.
- Added `ErrBatchRawTransactionsCount` for the XLS-56 limit of 2 through 8 Batch inner transactions. RPC and WebSocket expose the shared signed-Batch preflight sentinel with the same name.
- Added `ErrMPTIssuanceCreateInvalidImmutableFlags` and `ErrMPTIssuanceSetInvalidImmutableFlags` for unsupported Dynamic MPT immutability bits, `ErrMPTIssuanceSetInvalidFlags` for unsupported `MPTokenIssuanceSet` `Flags` bits, and transfer-fee conflict errors for confidential MPT balances.
- Added `TfMPTCanHoldConfidentialBalance` and its create setter, plus immutability support for confidential balances, metadata, and transfer fees.
- Added MPT amount and `Holder` support to `Clawback`, including JSON, binary encoding, signing, and validation. Validation rejects invalid issuer and holder combinations, invalid or zero amounts, and XRP amounts.

#### xrpl/queries/server

- Added `types.Info.RippledVersion` for Clio `server_info` responses and `types.Info.ServerVersion` to prefer `build_version` with `rippled_version` as the fallback.
- Added `ErrInvalidDefinitionsHash`, `ErrInvalidDefinitionsResponse`, and `ErrInvalidDefinitionField` for `server_definitions` validation failures.

#### xrpl/queries/transactions

- Added `ErrInvalidSimulateRequest`, `ErrInvalidSimulateTxJSON`, `ErrInvalidSimulateTxBlob`, `ErrSignedSimulateTransaction`, `ErrInvalidSimulateNetworkID`, `ErrMismatchedSimulateNetworkID`, and `ErrInvalidSimulateResponse` for `simulate` validation failures.

#### xrpl/rpc

- Added `WithNetworkIdentity` for trusted network identity configuration.
- Added `ErrAddressFieldIsNotAString`, `ErrTagFieldIsNotAUint32`, `ErrInvalidAddress`, and `ErrAccountIDTagNotAllowed` for address autofill errors, and `ErrNetworkIDFieldUnexpected`, `ErrInvalidBuildVersion`, `ErrNetworkIDOverrideMismatch`, `ErrNetworkIDUnavailable`, and `ErrBuildVersionUnavailable` for network identity errors.
- Added `ErrNilTransaction` for nil autofill or submission inputs and `ErrLastLedgerSequenceFieldMustBeAbsent` for invalid Batch inner transactions.
- Added X-address autofill for Account, Destination, Authorize, Unauthorize, Owner, RegularKey, Delegate, NFTokenMinter, Subject, Issuer, and Holder fields in outer and Batch inner transactions. Embedded Account and Destination tags, including tag `0`, populate the matching tag field. Conflicting explicit tags return `ErrMismatchedTag`, and tagged X-addresses in fields without a tag counterpart return `ErrAccountIDTagNotAllowed`.
- Added `SubmitTxAndWaitContext` and `SubmitTxBlobAndWaitContext` with caller cancellation across transaction preparation, submission, and finality monitoring, plus reliable-submission error sentinels for malformed preliminary results, ledger expiry, repeated monitoring transport failure, and invalid polling intervals.
- Added `ErrInvalidMaxRetries` and `ErrInvalidLastLedgerSequence` for non-positive retry limits and zero ledger boundaries.
- Added `ErrInvalidFeeValue` and `ErrFeeHasTooManyDecimals` for fee validation.
- Added `ErrResponseErrorFieldIsNotAString` for malformed RPC error responses.
- Added `ErrInsecureAuthorization` and `ErrAuthorizationRequestFailed` for secure, redaction-safe authorized transport failures.

#### xrpl/transaction/integration

- Added RPC and WebSocket live-ledger coverage for X-address autofill and discovered NetworkID policy.

#### xrpl/transaction/types

- Added shared `TfFullyCanonicalSig` and `TfUniversal` transaction flag definitions, and moved the existing `TfInnerBatchTxn` definition alongside them.
- Added `MaxMPTAmount` and `ErrInvalidMPTAmount` for the quoted base-10 MPT amount range.

#### xrpl/websocket

- Added `ClientConfig.WithNetworkIdentity` for trusted network identity configuration and `NetworkIdentity` for concurrency-safe identity access.
- Added `ErrAddressFieldIsNotAString`, `ErrTagFieldIsNotAUint32`, `ErrInvalidAddress`, `ErrMismatchedTag`, and `ErrAccountIDTagNotAllowed` for address autofill errors, and `ErrNetworkIDFieldUnexpected`, `ErrInvalidBuildVersion`, `ErrNetworkIDOverrideMismatch`, `ErrNetworkIDUnavailable`, and `ErrBuildVersionUnavailable` for network identity errors.
- Added `ErrNilTransaction` for nil autofill or submission inputs and `ErrLastLedgerSequenceFieldMustBeAbsent` for invalid Batch inner transactions.
- Added X-address autofill for Account, Destination, Authorize, Unauthorize, Owner, RegularKey, Delegate, NFTokenMinter, Subject, Issuer, and Holder fields in outer and Batch inner transactions. Embedded Account and Destination tags, including tag `0`, populate the matching tag field. Conflicting explicit tags return `ErrMismatchedTag`, and tagged X-addresses in fields without a tag counterpart return `ErrAccountIDTagNotAllowed`.
- Added `SubmitTxAndWaitContext` and `SubmitTxBlobAndWaitContext` with caller cancellation across transaction preparation, submission, and finality monitoring, plus reliable-submission error sentinels for malformed preliminary results, ledger expiry, repeated monitoring transport failure, and invalid polling intervals.
- Added `ErrInvalidMaxRetries` and `ErrInvalidLastLedgerSequence` for non-positive retry limits and zero ledger boundaries.
- Added `ErrInvalidFeeValue` and `ErrFeeHasTooManyDecimals` for fee validation.

### Changed

#### binary-codec

- Replaced the v0.2.0 Dynamic MPT codec definitions with the rippled 3.3.0 `ImmutableFlags` field and current MPT transaction and ledger flags.
- `UInt64` serialization is now field-aware. MPT amount fields (`MaximumAmount`, `OutstandingAmount`, `MPTAmount`, and `LockedAmount`) use quoted base-10 strings, while other `UInt64` fields use hexadecimal strings.
- Issued-currency amounts now accept tagless mainnet and testnet X-address issuers and encode the underlying AccountID. Issuers with embedded tags are rejected.
- Expanded the embedded protocol definitions with account-set, ledger-entry, and transaction flag maps, ledger-entry and transaction format maps, and updated protocol type and transaction result mappings.

#### dependencies

- Upgraded `golang.org/x/crypto` to v0.54.0 to include upstream SSH security fixes.

#### documentation

- Refreshed the README and contribution guide, upgraded the documentation toolchain to Docusaurus 3.10.2, and updated or pinned patched transitive documentation dependencies.

#### development

- Standard test and coverage targets now include `xrpl/testutil/integration` unit tests. Integration test targets now cover nested integration packages, and the localnet target runs them serially.

#### xrpl/queries/amm

- `InfoRequest.Validate` now rejects `amm_info` requests that combine `amm_account` with the `asset` and `asset2` lookup form.

#### xrpl/rpc

- Autofill now omits and rejects an explicit `NetworkID` for network IDs from 0 through 1024 and for network IDs above 1024 on rippled versions before 1.11.0. It adds and requires the exact `NetworkID` for IDs above 1024 on rippled 1.11.0 or later. The same rules apply to outer and Batch inner transactions.
- The client now discovers and caches network identity with `server_info` before an identity-dependent operation. A discovery failure fails the operation without mutation and is retried by a later operation.
- Client-side submission helpers now discover and validate network identity before they sign an unsigned transaction, including when autofill is disabled. Use `wallet.Sign` for fully offline signing, or `WithNetworkIdentity` when trusted deployment configuration supplies the identity.
- Network identity discovery now uses Clio `rippled_version` only when `build_version` is absent.
- `WithMaxRetries` now limits consecutive incomplete finality rounds caused by query or transport failures. A complete round resets the count, and successful pending rounds do not consume the limit.
- Authorized RPC requests now require a parsed HTTPS endpoint for every HTTP client, recognize header names case-insensitively and URL userinfo, and redact credential material from returned diagnostics. Standard `*http.Client` requests also reject authenticated plaintext redirects, while custom `HTTPClient` implementations remain supported on HTTPS and control their own redirects.

#### xrpl/transaction

- `MPTokenIssuanceCreate` and `MPTokenIssuanceSet` validation now rejects unsupported `ImmutableFlags` bits and an explicitly zero mask. `MPTokenIssuanceSet` rejects holder-only no-op transactions, so `Holder` must be paired with a lock or unlock flag. `MPTokenIssuanceSet`, `MPTokenAuthorize`, and `MPTokenIssuanceDestroy` also require their `MPTokenIssuanceID` to be an exact 192-bit hexadecimal value.
- `DelegateSet` now uses a present empty `Permissions` list to delete a Delegate object. Vault and Loan transaction types are rejected as non-delegable according to XLS-75.
- Inner Batch transaction flattening now preserves the wire-required empty `SigningPubKey`, and raw inner-transaction validation requires that explicit empty field. Explicit null Batch inner fields now fail where the wire requires absent or empty values.
- `Batch.Validate` now requires 2 through 8 inner transactions. `ErrBatchRawTransactionsEmpty` remains a compatibility alias that matches the new count error with `errors.Is`.

#### xrpl/websocket

- Autofill now omits and rejects an explicit `NetworkID` for network IDs from 0 through 1024 and for network IDs above 1024 on rippled versions before 1.11.0. It adds and requires the exact `NetworkID` for IDs above 1024 on rippled 1.11.0 or later. The same rules apply to outer and Batch inner transactions.
- Identity discovery or validation failures now make `Connect` fail closed. Autofill and unsigned signing fail when identity data required by the target-network policy is unavailable. An omitted `server_info.network_id` resolves to rippled's default network ID `0`.
- Client-side signing now applies network identity policy when autofill is disabled.
- Network identity discovery now uses Clio `rippled_version` only when `build_version` is absent. Explicit and automatic connections rediscover untrusted server identity and reject a discovered network-ID change before the socket is published.
- `WithMaxRetries` now limits consecutive incomplete finality rounds caused by query or transport failures. A complete round resets the count, and successful pending rounds do not consume the limit.
- Documented the stream-handler concurrency, per-stream ordering, and unbuffered backpressure contract.

### Fixed

#### address-codec

- Base58Check checksum and family-seed-prefix comparisons now run in constant time (`crypto/subtle`) to avoid leaking timing information while decoding addresses and seeds.

#### binary-codec

- `UInt16` transaction and ledger entry type encoding now accepts named string values, including `transaction.TxType` values.
- Encoding a field with an unsupported serialized type now returns a descriptive error instead of panicking.
- `BinaryParser.ReadBytes` now returns `ErrParserOutOfBound` for negative lengths instead of silently returning no data.
- `DecodeQuality` now returns `ErrInvalidQuality` for malformed hex input or input that decodes to fewer than 8 bytes, instead of returning raw hex errors or panicking on short input.
- `DecodeQuality` now positions the decimal point correctly for quality values below 1.
- `EncodeQuality` now wraps invalid decimal parsing errors with `ErrInvalidQuality`, so callers can match the stable sentinel and inspect the underlying parsing error.
- `EncodeQuality` now validates the complete numeric syntax before zero detection. Malformed inputs such as `.` or `0..0` no longer encode as zero and return `ErrInvalidQuality`, while valid zero forms such as `-0` and `0e5` now encode as the canonical zero quality.
- Encoded the empty `Account` of `UNLModify` pseudo-transactions through a transaction-boundary raw field-value override, keeping generic `STObject` encoding transaction-agnostic and rippled-compatible. `UNLModify` now accepts an absent `Account`, an empty string, or the canonical XRPL zero account, including equivalent named strings, other supplied values return `ErrInvalidUNLModifyAccount` without changing caller data.
- `Decode` now returns an error for malformed `Vector256` fields whose byte length is not a multiple of 32 instead of panicking.

#### xrpl/currency

- `XrpToDrops` and `DropsToXrp` now accept valid non-canonical decimal inputs up to 1024 bytes, including long zero-padded values, while retaining bounded exponent, input-size, and native-amount range validation.

#### xrpl/internal/client

- Preserved recovered binary codec error identity during transaction blob decoding so callers can use `errors.Is` and `errors.As`, while converting non-error panic values to ordinary errors.
- Centralized Batch inner traversal and validation for RPC and WebSocket autofill, and removed the duplicate NetworkID policy application.
- Shared DeliverMax conflict, signed-Batch count, non-multisigned transaction, Batch structure, and NetworkID validation error identities across both public clients. `errors.Is` can match corresponding shared sentinels from either client package.
- Normalized the Batch transaction count error text to the Go error-string convention while preserving sentinel identity.

#### xrpl/hash

- `SignTx` and `SignTxBlob` now calculate transaction IDs for `EnableAmendment`, `SetFee`, and `UNLModify` pseudo-transactions with an absent or empty `SigningPubKey` and no `TxnSignature` or `Signers`. Named string `TransactionType` map values are supported without changing caller data.

#### keypairs

- Key algorithm detection now validates the requested key type, complete hexadecimal encoding, prefix, and exact length before selecting Ed25519 or secp256k1. Signing supports raw and `00`-prefixed secp256k1 private keys, verification and classic-address derivation support Ed25519 and compressed secp256k1 public keys.
- `DeriveClassicAddress` now rejects unsupported public-key formats with `ErrInvalidPublicKeyFormat` instead of hashing any decodable 33-byte value.
- secp256k1 signing now rejects zero and out-of-range private scalars instead of reducing them modulo the curve order.
- secp256k1 verification now rejects malleable high-S signatures that do not meet XRPL's fully canonical signature requirement.
- `DeriveClassicAddress` now verifies that compressed secp256k1 public keys encode valid curve points before address hashing.

#### xrpl/transaction

- `OracleSet` now omits the default `Scale` value of zero from flattened price data, as required by the server object template.
- Fixed `DelegateSet` validation to reject `Batch` permissions as required by XLS-75.
- Named string `TransactionType` values now work consistently through `FlatTransaction` validation, special fee selection, Batch inner processing, submission policy, and binary encoding. Malformed values remain rejected.

#### xrpl/transaction/types

- Rejected currency amount JSON that combines `mpt_issuance_id` with issued-currency `currency` or `issuer` fields.

#### xrpl/wallet

- `SignMultiBatch` and `CombineBatchSigners` now implement `BatchV1_1` signing from xrpld 3.3.0. Batch signatures bind the outer account and sequence or ticket value, support inner `Delegate` and `Counterparty` authorizers, bind nested multisigner accounts, and reject fragments with different signed outer fields. `CombineBatchSigners` sorts fragments by outer Batch signer account and keeps the first fragment for each duplicate account; it does not merge nested `Signers` arrays. Flat Batch transactions accept `Flags`, `Sequence`, and `TicketSequence` values of any whole-number Go type.

#### xrpl/rpc

- AccountDelete autofill now runs blocker checks for plain and named string Account values, including values converted from X-addresses.
- Concurrent callers now share one in-flight network identity discovery result, including failures, while later independent operations can retry.
- Rippled prerelease versions with numeric suffixes now compare the suffix numerically.
- Made autofill and unsigned signing fail closed when network identity discovery or validation fails, unless `WithNetworkIdentity` supplies an explicit trusted identity.
- Rejected nil custom HTTP clients during configuration and request-time revalidation with `ErrNilHTTPClient` instead of allowing request-time panics.
- Redacted bare authorization credentials and percent-encoded URL passwords from authorized RPC request errors.
- Authorized RPC redirects now reject an HTTPS-to-HTTP downgrade before invoking the caller's `CheckRedirect`, so a callback never observes `Authorization` on a plaintext target.
- Account-only `amm_info` requests now omit empty `asset` and `asset2` selectors from the RPC payload.
- Corrected fee precision and rounding with shared exact rational arithmetic, including fractional base fees and load factors, rippled-compatible integer `EscrowFinish` fulfillment scaling, final whole-drop half-up rounding, validated-ledger `LoanSet` signer data, and presence-aware zero base and owner-reserve fees.
- Made submit options nil-safe without enabling autofill by default. Forced `fail_hard` for `AccountDelete`. The standard `maxFeeXRP` cap now applies. Normalized Payment `DeliverMax` to wire `Amount`. Prevented autofill and submission failures from changing caller-owned maps.
- `AutofillMultisigned` now preserves a supplied `Fee`, when absent, it calculates the fee once with the signer count.
- `SubmitTxBlobAndWait` now decodes the signed blob once and uses the decoded transaction for preflight and hashing.
- Autofill now normalizes named string address values, such as `types.Address`, before account checks.
- Rejected tagged X-addresses for fields that cannot represent tags instead of silently discarding the embedded tag.
- Signed Batch blob submission now rejects a malformed inner transaction (non-empty `TxnSignature`/`Signers`, or a missing inner-Batch form) even when the outer signature is valid.
- Batch fee calculation now rejects a nested `Batch` before recursive fee calculation.
- Made reliable-submission outcomes ledger-driven: require a positive `LastLedgerSequence`, reject non-positive maximum retry values, reject missing preliminary engine results and preliminary `tem` results, retry exact `txnNotFound` responses, and return every validated transaction response without an error. Each polling round verifies the latest validated ledger, performs a final transaction lookup, and reports expiry only when that lookup remains inconclusive after the ledger passes `LastLedgerSequence`. Expiry errors retain the preliminary engine result, and negative polling intervals fail before submission.

#### xrpl/testutil

- Local integration wallet funding now waits for a validated `tesSUCCESS` result before it returns, preventing later validated-ledger autofill requests from observing an unfunded account.

#### xrpl/websocket

- Corrected fee precision and rounding with shared exact rational arithmetic, including fractional base fees and load factors, rippled-compatible integer `EscrowFinish` fulfillment scaling, final whole-drop half-up rounding, validated-ledger `LoanSet` signer data, and presence-aware zero base and owner-reserve fees.
- Pending requests now return `ErrDisconnected` immediately on connection loss or write failure and are never replayed after reconnection. A request timeout covers both its write and response wait. Write deadlines are cleared on all completion paths, and cancellation after a completed write does not invalidate the healthy socket. Stale read failures do not close replacement sockets, and disconnecting an idle client succeeds.
- Reconnection exhaustion now unwraps the last connection or identity failure while preserving `errors.As` checks for `ErrMaxReconnectionAttemptsReached`.
- Made connection-time network discovery atomic and leak-free. Reconnecting sockets remain private and application requests remain gated until identity checks finish. Cancellation closes in-progress connection attempts, and failed attempts cannot replace a live connection. After a prior socket is lost or disconnected, a successful manual `Connect` cancels the old reader lifecycle and fails its pending requests with `ErrDisconnected` before publishing the new socket.
- AccountDelete autofill now runs blocker checks for plain and named string Account values, including values converted from X-addresses.
- Identity discovery now accepts out-of-order frames, replays buffered stream messages, and clears temporary read deadlines after failed reads. The client timeout now bounds the whole connection handshake, covering the WebSocket dial and identity discovery in a single window, for both `Connect` and automatic reconnects.
- Made autofill and unsigned signing reject public network identity values until successful discovery, unless `WithNetworkIdentity` supplies an explicit trusted override.
- Autofill now normalizes named string address values, such as `types.Address`, before account checks.
- Rejected tagged X-addresses for fields that cannot represent tags instead of silently discarding the embedded tag.
- Signed Batch blob submission now rejects a malformed inner transaction (non-empty `TxnSignature`/`Signers`, or a missing inner-Batch form) even when the outer signature is valid.
- Batch fee calculation now rejects a nested `Batch` before recursive fee calculation.
- Made submit options nil-safe without enabling autofill by default. Forced `fail_hard` for `AccountDelete`. The standard `maxFeeXRP` cap now applies. Normalized Payment `DeliverMax` to wire `Amount`. Prevented autofill and submission failures from changing caller-owned maps.
- `AutofillMultisigned` now preserves a supplied `Fee`, when absent, it calculates the fee once with the signer count.
- `SubmitTxBlobAndWait` now decodes the signed blob once and uses the decoded transaction for preflight and hashing.
- Matched RPC reliable-submission outcomes: require a positive `LastLedgerSequence`, reject non-positive maximum retry values, reject missing preliminary engine results and preliminary `tem` results, retry exact `txnNotFound` responses, and return every validated transaction response without an error. Each polling round verifies the latest validated ledger, performs a final transaction lookup, and reports expiry only when that lookup remains inconclusive after the ledger passes `LastLedgerSequence`. Expiry errors retain the preliminary engine result, and negative polling intervals fail before submission.
- Closed and invalidated WebSocket connections after write or write-deadline failures. The active read loop now attempts reconnection after any read error, not only close errors, within the existing `WithMaxReconnects` budget.
- Made manual disconnect claim an in-progress reconnect socket before lifecycle cancellation so cancellation-driven invalidation cannot cause a false not-connected error.
- Made reconnect backoff configuration immutable per client to prevent concurrent clients and reconnect tests from racing over shared delay state.
- Preserved per-handler serialization across manual disconnects and later connections by waiting for detached handler runners before starting replacements.
- `Client.Request` now preserves custom JSON from request types that implement `json.Marshaler`, including flattened and object-form selectors, while retaining exact JSON number values before transport fields are added.
- Preserved `validated`, `domain`, and MPT issuance identifiers in typed `bookChanges` notifications.
- Dispatched `bookChanges` notifications to the exported book-changes handler with typed decoding and no duplicate handler delivery across reconnects. Automatic reconnects do not replay subscriptions, so callers must resubscribe.

## [v0.2.0]

### BREAKING CHANGES

#### address-codec

- `DecodeXAddress` and `XAddressToClassicAddress` now return `hasTag`, preserving explicit tag `0` separately from no tag.

#### binary-codec

- `AccountID.FromJSON` now rejects X-addresses that carry an embedded tag (returning `ErrAccountIDTagNotAllowed`). Previously the tag was silently dropped for non-`Account`/`Destination` AccountID fields, including nested `SignerEntry.Account` and `EncodeForMultisigning`.
- `Amount` serialization no longer accepts `float64` values. Use strings, `json.Number`, or exact amount types to preserve precision.
- Removed the exported `ErrUInt64OutOfRange` error variable. `UInt64.FromJSON` now returns `ErrInvalidUInt64String` for all invalid inputs (non-string, non-hex characters, or length > 16).
- Changed the exported `MaxDrops` constant to a typed `uint64` drops limit.
- Removed the exported `MinXRP` constant. Native XRP amount serialization validates drops, not XRP-denominated decimal values.
- `UInt64.FromJSON` now accepts only 1 to 16 character hex strings. Decimal-looking inputs are parsed as hex, so `"10"` is `0x10`, not decimal `10`.
- X-address encoding now rejects duplicate `SourceTag`/`DestinationTag` whenever the X-address carries an embedded tag (zero or non-zero), including the previously accepted case where both values matched.
- Removed the exported `ErrInvalidJSONNumber` error variable. `PermissionValue.FromJSON` now returns `ErrPermissionValueOutOfRange` for any `json.Number` input that cannot be coerced to a `uint32` in the `[0, 4294967295]` range (including malformed, fractional, or negative values that previously surfaced as `ErrInvalidJSONNumber`).

#### keypairs

- `GenerateSeed` now accepts caller-supplied entropy as `[]byte` instead of `string`. Empty or nil entropy still generates random entropy with the provided randomizer, while non-empty entropy must be exactly 16 raw bytes. Callers that need to recover old seeds generated from arbitrary strings must reproduce the legacy first-16-byte behavior outside this function.

#### xrpl

- `SortSigners` now returns an error when signer extraction or address decoding fails. Errors are wrapped with the failing item index to help diagnose which signer caused the failure.
- Removed the exported `ErrTransactionTypeMissing` error variable from the `rpc` and `websocket` packages. The equivalent error now lives in the `transaction` package as `transaction.ErrTransactionTypeMissing`.

#### xrpl/transaction

- All loan transaction `Flatten()` methods now return `FlatTransaction` instead of `map[string]any`, consistent with the rest of the transaction types. Affected transactions: `LoanSet`, `LoanDelete`, `LoanManage`, `LoanPay`, `LoanBrokerSet`, `LoanBrokerDelete`, `LoanBrokerCoverDeposit`, `LoanBrokerCoverWithdraw`, `LoanBrokerCoverClawback`.
- Removed exported `DomainIDLength` and `SHA512HalfLength` constants. Use `Hex256Length`, `IsHex256`, `IsDomainID`, or `IsLedgerEntryID` depending on whether the code needs a raw 256-bit hex length or semantic validation.
- `GetBalanceChanges` no longer returns an error for affected `AccountRoot` and `RippleState` nodes without a balance change. Previously a balance-neutral affected node aborted the entire computation with an error, that case is now handled silently by skipping the node and returning the remaining balance changes. Affected nodes whose net balance delta is zero are likewise skipped instead of being emitted as `0`-value entries. Callers that relied on the returned error to detect these conditions will no longer receive it. Genuinely malformed balance values still return an error.
- Added regression coverage for `GetBalanceChanges` deleted-node JSON metadata, `AccountDelete` integration metadata, and zero-delta trustline changes.

#### xrpl/wallet

- Renamed `ErrAddressTagNotZero` to `ErrAddressHasTag`. The error now fires for any embedded X-address tag, including explicit tag `0`.

### Added

#### binary-codec

- Added `ErrDuplicateXAddressTag` for detecting duplicate tag fields when encoding tagged X-addresses.
- Added `ErrAccountIDTagNotAllowed` for `AccountID`-typed fields that receive a tagged X-address (used by both `AccountID.FromJSON` and the `STObject` X-address preprocessor for non-`Account`/`Destination` fields).
- Exported `VerifyIOUValue(value) (isZero bool, err error)` for issued-currency value validation. The `isZero` return distinguishes canonical zero forms (`"0"`, `"0.0"`, `"-0"`, `"0e5"`, etc.) so callers don't need to repeat grammar checks to handle signed zero.
- Exported `ErrInvalidStringNumber` (sentinel error) for inputs whose characters are all legal but whose structure violates the XRPL String Number grammar (e.g. `"00.1"`, `".5"`, `"1."`, `"1e"`, `""`, `"-"`, `"+1"`). Distinct from `bigdecimal.ErrInvalidCharacter`, which signals an out-of-set character.

#### keypairs

- Exported `ErrRandomizerRequired` sentinel for `GenerateSeed` calls with empty entropy and a nil randomizer.
- Exported `ErrInvalidEntropyLength` sentinel wrapping caller-supplied entropy length errors, so callers can `errors.Is` without importing `address-codec`.

#### pkg/typecheck

- Added `IsHexBlob` helper that reports whether a string is a hex-encoded whole-byte sequence (valid hex characters and even length). Used by the Escrow transaction validators.
- Added `ToUint32`, which coerces any integer, whole-number float, or `json.Number` to a `uint32` when the exact value fits the `[0, 4294967295]` range.

#### xrpl

- Added `SortByAccountID` helper for canonical account ID byte ordering.
- Added multisigned payment integration coverage, including sub-quorum (`tefBAD_QUORUM`) and non-listed-signer (`tefBAD_SIGNATURE`) negative-path tests.
- Expanded lending protocol integration coverage.

#### xrpl/queries/account

- Added `LoanObject` and `LoanBrokerObject` `ObjectType` constants for `account_objects` query.

#### xrpl/rpc

- Added `GetXrpBalanceValidated` and `GetXrpDropsBalanceValidated` to read validated-ledger balances. The drops variant avoids the XRP string round trip.
- `SetLogger` lets consumers safely override or silence the `*log.Logger` used for SDK-emitted warnings.

#### xrpl/testutil

- Added `GetLedgerEntry`, `GetXrpBalanceValidated`, `GetXrpDropsBalanceValidated`, and `AutofillMultisigned` methods to the testutil integration `Client` interface.

#### xrpl/transaction

- Exported `MinTransferRate` and `MaxTransferRate` constants alongside the existing `MinTickSize`/`MaxTickSize`, so callers can reference the AccountSet bounds without hardcoding values.
- Added `FlatTransaction.NormalizeFlags`, which defaults a missing `Flags` field to `uint32(0)` and coerces a present `Flags` (any integer, whole-number float, or `json.Number`) to `uint32` when the exact value fits the `[0, 4294967295]` range, returning the new `ErrInvalidFlagsValue` otherwise.
- Added `FlatTransaction.RequireTransactionType`, which returns `ErrTransactionTypeMissing` when `TransactionType` is absent or not a string.

#### xrpl/transaction/types

- Added `IsZero() bool` to the `CurrencyAmount` interface. Implementations check numeric value: `XRPCurrencyAmount` against `uint64` zero, `IssuedCurrencyAmount` via `math/big.Float` to stay faithful to the textual XLS-33 decimal (so amounts that underflow IEEE-754 are not falsely zero), and `MPTCurrencyAmount` via `strconv.ParseInt`. Renamed the existing `IssuedCurrencyAmount.IsZero` empty-struct check to `IsEmpty` to avoid clashing with the new value-zero semantics.

#### xrpl/websocket

- Added `GetXrpBalanceValidated` and `GetXrpDropsBalanceValidated` to read validated-ledger balances. The drops variant avoids the XRP string round trip.
- `SetLogger` lets consumers safely override or silence the `*log.Logger` used for SDK-emitted warnings.

### Changed

#### binary-codec

- `UInt32.FromJSON` and `PermissionValue.FromJSON` now delegate numeric coercion to `pkg/typecheck.ToUint32`, accepting the broader set of integer and whole-number float types it supports (including `uint8`, `uint16`, `int8`, `int16`, `int32`, `float32`, and `json.Number`).

#### docs

- Added a v0.1.x to v0.2.0 upgrade guide and v0.2.x changelog docs.
- Added wallet credential leakage warnings to the wallet docs and example comments.

#### pkg/crypto

- Ed25519 and SECP256K1 `Sign` now wrap the underlying `hex.DecodeString` error with `ErrInvalidPrivateKey`. `errors.Is(err, ErrInvalidPrivateKey)` still matches, and the hex offset / invalid-byte detail is now reachable via `errors.As` and `errors.Unwrap`.

#### pkg/decodehook

- Replaced the archived mapstructure dependency with `github.com/go-viper/mapstructure/v2 v2.5.0` while preserving existing decode hook behavior.

#### xrpl/currency

- Deprecated exported `DropsPerXrp`, it remains available for compatibility, but native amount conversion helpers use exact rational arithmetic internally instead of `float64`.
- Changed `MaxFractionLength` from `uint` to `int` to match Go precision and length APIs without repeated casts.

#### xrpl/rpc

- `FundWallet` now polls the validated ledger after calling the faucet, treats `actNotFound` as an unfunded account while polling, and returns `ErrFundWalletBalanceNotUpdated` if the balance never increases.
- HTTP 503 retries now recreate the RPC request, close retry response bodies before retrying, and respect the configured retry delay. Each attempt also gets a fresh context, so `cfg.timeout` now bounds a single attempt rather than the full retry window.
- Updated `response.go` to import `github.com/go-viper/mapstructure/v2` in place of the archived `github.com/mitchellh/mapstructure`.

#### xrpl/transaction

- `NFTokenCreateOffer.Validate` now reports `Amount` and `NFTokenID` errors before owner, destination, and flag errors. Callers that pattern-match on the first returned error from `Validate()` may observe a different error for the same input.
- After `Autofill` (and any direct `FlatTransaction.NormalizeFlags` call), the `Flags` entry in a `FlatTransaction` is always stored as `uint32`. Callers that previously relied on the original Go type of a present `Flags` value (e.g. `int`) surviving `Autofill` must update their assertions.

#### xrpl/websocket

- `FundWallet` now polls the validated ledger after calling the faucet, treats `actNotFound` as an unfunded account while polling, and returns `ErrFundWalletBalanceNotUpdated` if the balance never increases.
- Documented that `Connect` must not be called synchronously from stream or error handlers.
- `OnXxx` now atomically replaces previously registered handlers on the same stream instead of spawning an additional goroutine, an event already queued for delivery may still be dispatched to the previously registered handler.
- `Request` now translates the connection-layer `ErrNotConnected` into the public `ErrNotConnectedToServer` so `errors.Is(err, ErrNotConnectedToServer)` keeps matching across the read-loop refactor.
- Updated `client.go` and `response.go` to import `github.com/go-viper/mapstructure/v2` in place of the archived `github.com/mitchellh/mapstructure`.

### Fixed

#### address-codec

- `Decode` now validates Base58Check checksums and prefix lengths before slicing, preventing panics on malformed public key input.
- `DecodeClassicAddressToAccountID` and `IsValidClassicAddress` now reject checksum-valid classic-address payloads with non-account prefixes.
- `DecodeSeed` now returns errors for checksum-valid seeds with invalid decoded lengths or unknown prefixes instead of reading past the decoded payload or treating them as secp256k1 seeds.
- X-address decoding now rejects `TAG_32` addresses with non-zero reserved high-order tag bytes.

#### binary-codec

- `Amount` serialization now rejects `float64` values, preventing precision loss when encoding amounts parsed from JSON without `UseNumber`.
- `Encode`, `EncodeForSigning`, and `EncodeForMultisigning` no longer remove fields from the caller's input map. Callers throughout `xrpl/` no longer need to defensively copy input maps before encoding.
- `FieldIDCodec.Decode` no longer writes decode errors or input lengths to stdout.
- Fixed off-by-one in the variable-length prefix encoder (`serdes.encodeVariableLength`) at the 2-byte/3-byte boundary. Length 12480 was routed to the 3-byte branch and underflowed to bytes `[0xF0, 0xFF, 0xFF]`, corrupting the next field on decode. The 2-byte branch now correctly covers lengths 193..12480 inclusive per the XRPL serialization spec.
- IOU amount decoding now rejects non-canonical wire values whose mantissa or exponent fall outside the XRPL token amount ranges.
- Native XRP amount serialization now validates drops with exact integer bounds instead of float comparisons.
- `PathSet.FromJSON` now returns errors for malformed inputs (non-`[]any` paths, empty paths, non-map steps, non-string `account`/`currency`/`issuer` values) instead of panicking, and propagates account, currency, and issuer decode errors that were previously swallowed and produced malformed signed paths.
- `UInt64` JSON serialization now treats input as 1 to 16 character hex strings instead of applying decimal range validation before hex encoding. Empty-string inputs are now rejected (previously silently produced 0 bytes).
- X-address encoding now rejects duplicate `SourceTag` and `DestinationTag` fields consistently when the X-address already carries a tag, including explicit tag `0`.
- `XChainBridge.FromJSON` now returns errors for non-string `LockingChainDoor`, `LockingChainIssue`, `IssuingChainDoor`, and `IssuingChainIssue` values instead of panicking on the type assertions.
- `XChainBridge.ToJSON` now returns an error when the read byte buffer is not 80 bytes instead of panicking on out-of-range slice access.
- `VerifyIOUValue` and `SerializeIssuedCurrencyValue` now validate issued-currency values as XRPL String Numbers, rejecting malformed float-like inputs (`NaN`, `Inf`, `+Inf`, `-Inf`, hex-floats like `0x1p10`, prefixed or suffixed strings, leading-zero mantissas such as `-000.2345` or `00.5`, incomplete exponents like `1e`/`1e+`/`1e-`, and out-of-range exponents such as `1e1000`) while accepting zero token values. `SerializeIssuedCurrencyValue` emits the XRPL zero amount encoding (`0x8000000000000000`) for those zero values.

#### keypairs

- `GenerateSeed` now rejects non-empty entropy whose length is not exactly 16 bytes, removing silent truncation of longer inputs. Shorter inputs previously panicked at 1 to 8 bytes or returned a zero-padded seed at 9 to 15 bytes.
- `GenerateSeed` returns `ErrRandomizerRequired` instead of panicking when called with empty entropy and a nil randomizer.
- `GenerateSeed` no longer wraps unsupported algorithm errors with `ErrInvalidEntropyLength` when caller-supplied entropy has the correct length.
- Keypair signing and validation now reject keys shorter than the crypto prefix before slicing, preventing panics on empty or one-character keys.

#### pkg/crypto

- Ed25519 signing and validation now reject malformed keys and signatures by length and ED prefix before slicing decoded bytes or verifying, preventing panics on malformed inputs.

#### pkg/typecheck

- `ToUint32` now rejects `json.Number` values with non-zero fractional digits instead of allowing `float64` rounding to normalize them to a different `uint32` value.
- `ToUint32` now accepts narrower Go integer types such as `uint8`, `uint16`, `int8`, and `int16` when they fit in `uint32`.

#### xrpl

- `Multisign`, `CombineLoanSetCounterpartySigners`, and `CombineBatchSigners` now propagate signer sort errors and use canonical account ID byte ordering.
- `Multisign` now validates that all input blobs represent the same transaction (ignoring `Signers`) and returns `ErrMultisignTxNotEqual` otherwise.
- `Multisign` now rejects input blobs containing invalid signer signatures before returning an aggregated blob.
- `Multisign` now returns `ErrInvalidSigner` for malformed signer data instead of panicking.
- `MPTokenIssuanceCreate` integration tests now handle RPC numeric fields decoded as `json.Number`.
- `Autofill` now validates `TransactionType` before normalizing `Flags`, then correctly defaults a missing `Flags` field to `0`. The previous internal `setTransactionFlags` helper had an unsatisfiable condition (`!ok && flags > 0`) that meant the default was never applied, the logic now lives in the shared `FlatTransaction.NormalizeFlags` helper used by both the `rpc` and `websocket` clients.

#### xrpl/currency

- Native amount conversion helpers now reject overly long decimal strings and large scientific-notation exponents before arbitrary-precision conversion.
- XRP drops conversion helpers now use exact arithmetic and validate native amount bounds, preserving precision up to the maximum XRP supply.

#### xrpl/rpc

- `Batch` inner transaction autofill now validates inner accounts and supplied `NetworkID` values (both inner and outer) before filling missing fields, preventing partial mutation on syntactic validation errors. Type-only `NetworkID` failures return the new `ErrNetworkIDFieldIsNotAUint32` sentinel, `ErrNetworkIDFieldMismatch` is reserved for actual value disagreement. Note: this guarantee covers syntactic validation only, if a later `GetAccountInfo` call fails while filling sequences, earlier inner transactions may have already had `Fee` and `SigningPubKey` filled.
- `fetchCounterPartySignersCount` in the RPC client now uses `"current"` ledger index instead of `"validated"` when fetching the loan broker and counterparty signer information, avoiding lookup failures before the transaction is validated.
- `NewClientConfig` now logs a warning when configured with a remote non-TLS URL scheme. Bare-host inputs (e.g. `"s1.ripple.com:6006"`) are now detected instead of being misparsed as schemes. URL userinfo is removed before logging.
- RPC client now caps HTTP response bodies at 64 MiB by default to prevent unbounded memory growth from oversized server responses. Use `WithMaxResponseSize(0)` to disable the limit.

#### xrpl/transaction

- `AccountSet.Validate` now rejects invalid `TransferRate`, `ClearFlag`, and reserved `SetFlag` values before submission.
- `AccountSet.Validate` now rejects `SetFlag == ClearFlag` (non-zero) locally, matching rippled's `temINVALID`. Returned via the new `ErrAccountSetMutuallyExclusiveFlags` sentinel.
- `EscrowCreate`, `CheckCreate`, `NFTokenCreateOffer`, and `OfferCreate` now omit nil amount fields in `Flatten()` instead of panicking.
- `EscrowCreate.Validate` now rejects `Condition` values that are not valid hex-encoded byte sequences with the new `ErrEscrowCreateInvalidCondition` sentinel, matching the parity check on `EscrowFinish`.
- `EscrowCreate.Validate` now rejects zero `Amount` (XRP, IOU, or MPT) with `ErrEscrowCreateZeroAmount`, matching rippled's `temBAD_AMOUNT` rejection.
- `EscrowFinish.Validate` now rejects `Condition` and `Fulfillment` values that are not valid hex-encoded byte sequences (non-hex characters or odd length) with the new `ErrEscrowFinishInvalidCondition` and `ErrEscrowFinishInvalidFulfillment` sentinels. Previously malformed values were forwarded to the binary codec and the fee calculator.
- `EscrowCreate` and `NFTokenCreateOffer` now return validation errors for missing or malformed required amount fields. `NFTokenCreateOffer` also rejects missing or malformed 64-character hexadecimal `NFTokenID` values and zero amounts except XRP sell offers.
- `NFTokenAcceptOffer.Validate` now rejects zero issued-currency `NFTokenBrokerFee` via canonical numeric comparison (`IssuedCurrencyAmount.IsZero`), so non-canonical zero representations like `"0.0"`, `"00"`, `"0e0"`, and `"-0"` are no longer accepted past the validator.
- `NFTokenModify.Validate` now rejects short or non-hex `NFTokenID` values with `ErrInvalidNFTokenID`, matching the new `NFTokenBurn` and `NFTokenCreateOffer` checks.
- `SignerListSet.Validate` now rejects duplicate signer accounts including classic/X-address equivalents, signer entries that reference the transaction account, zero signer weights, and correctly handles signer weight sums above `uint16`.
- `IsIssuedCurrency` now validates token values as XRPL String Numbers (the same gate the binary codec applies at encode time) instead of `strconv.ParseFloat`. Inputs that previously passed `Validate` (`NaN`, `Inf`, hex-floats like `0x1p10`, prefixed or suffixed strings, leading-zero values, and out-of-range exponents such as `1e1000`) are now rejected. Zero is accepted as a valid token amount, negative amounts are still rejected. The returned error now wraps both `ErrInvalidTokenValue` and the underlying binary-codec cause via `errors.Is`, preserving diagnostic context for callers.

#### xrpl/wallet

- `Sign` and `Multisign` now return `ErrNilTransaction` for nil transaction maps instead of panicking.
- `Wallet.Sign` and `Wallet.Multisign` no longer mutate caller-provided transaction maps while adding signing fields.

#### xrpl/websocket

- `Batch` inner transaction autofill now validates inner accounts and supplied `NetworkID` values (both inner and outer) before filling missing fields, preventing partial mutation on syntactic validation errors. Type-only `NetworkID` failures return the new `ErrNetworkIDFieldIsNotAUint32` sentinel, `ErrNetworkIDFieldMismatch` is reserved for actual value disagreement. Note: this guarantee covers syntactic validation only, if a later `GetAccountInfo` call fails while filling sequences, earlier inner transactions may have already had `Fee` and `SigningPubKey` filled.
- `NewClient` now logs a warning when configured with a remote non-TLS URL scheme. The warning was previously emitted from `ClientConfig.WithHost`, which fired once per fluent-setter call, it now fires exactly once per client. Bare-host inputs (e.g. `"s1.ripple.com:6006"`) are now detected instead of being misparsed as schemes. URL userinfo is removed before logging.
- Serialized concurrent WebSocket reads in `Connection.ReadMessage`, matching gorilla/websocket's single-reader contract.
- WebSocket client now caps inbound messages at 16 MiB by default to prevent unbounded memory growth from oversized server messages. Use `WithMaxResponseSize(0)` to disable the limit.
- WebSocket reconnects now preserve the reconnect attempt budget until the connection receives a message, preventing immediate-close loops from bypassing `WithMaxReconnects`.
- WebSocket reconnect now applies capped exponential backoff between attempts and consumes the full `WithMaxReconnects` budget before surfacing `ErrMaxReconnectionAttemptsReached`, instead of hot-looping and aborting on the first failed reconnect.
- WebSocket request responses are now dispatched by request ID, preventing late or out-of-order responses from blocking unrelated requests. Concurrent request writes are serialized on the shared connection.
- WebSocket handler registration no longer starts handler runner goroutines before the first active client lifecycle.
- WebSocket lifecycle reset and cancellation now serialize context swaps, handler runner resets, and handler restarts, preventing concurrent connect/disconnect interleavings from leaving stale stream runners.
- WebSocket lifecycle resets now wait for old stream runners to exit before starting replacements, preventing stale events from reaching fresh handlers after reconnect.
- WebSocket stream and error handlers now run through lifecycle-bound handler goroutines, avoiding handler leaks across disconnects.
- WebSocket stream handler registration and stale reader dispatch now use the active lifecycle context atomically, preventing reconnect races from leaving handlers dormant or routing old messages into fresh handlers.
- WebSocket stream reports now snapshot the active handler when queued, preventing in-flight stream events from being delivered to a later replacement handler.
- WebSocket subscription tests now wait for request IDs before sending mock responses, avoiding dropped-response flakes with per-ID dispatch.

## [v0.1.19]

### Fixed

#### xrpl

- Preserved `DeletedNode.PreviousFields` in transaction metadata so balance changes can be decoded for deleted ledger entries.

## [v0.1.18]

### Added

#### xrpl

- Added method `GetAccountObjects` and `GetAccountLines` to testutil `client` interface-
- Added integration tests for `TrustSet` transaction
- Added Dynamic MPT support for `MPTokenIssuanceCreate`:
  - `MutableFlags` field to declare which properties can be mutated after creation.
  - `DomainID` field to associate a permissioned domain (requires `TfMPTRequireAuth` flag).
  - MutableFlags constants: `TmfMPTCanMutateCanLock`, `TmfMPTCanMutateRequireAuth`, `TmfMPTCanMutateCanEscrow`, `TmfMPTCanMutateCanTrade`, `TmfMPTCanMutateCanTransfer`, `TmfMPTCanMutateCanClawback`, `TmfMPTCanMutateMetadata`, `TmfMPTCanMutateTransferFee`.
  - Flag setter methods for all mutable flags.
- Added Dynamic MPT support for `MPTokenIssuanceSet`:
  - `MutableFlags`, `MPTokenMetadata`, `TransferFee`, and `DomainID` fields for post-creation mutation.
  - MutableFlags set/clear constant pairs: `TmfMPTSetCanLock`/`TmfMPTClearCanLock`, `TmfMPTSetRequireAuth`/`TmfMPTClearRequireAuth`, `TmfMPTSetCanEscrow`/`TmfMPTClearCanEscrow`, `TmfMPTSetCanTrade`/`TmfMPTClearCanTrade`, `TmfMPTSetCanTransfer`/`TmfMPTClearCanTransfer`, `TmfMPTSetCanClawback`/`TmfMPTClearCanClawback`.
  - Flag setter methods for all set/clear mutable flags.
  - Validation: mutual exclusivity between `Holder`/`Flags` and DynamicMPT fields, set/clear conflict detection, `TransferFee` + `ClearCanTransfer` conflict, `DomainID` format validation, no-op transaction detection.
- Added `MutableFlags` and `DomainID` fields to `MPTokenIssuance` ledger entry type with ledger-state mutable flags constants (`Lsmf` prefix) and flag setter methods.
- Added `MutableFlags` helper function in `types` package.
- Added integration tests for account transactions `AccountSet` and `AccountDelete`
- Added integration test for permissioned domain transactions
- Added integration test for check transactions `CheckCreate`, `CheckCash` and `CheckCancel`
- Added integration tests for did transactions `DIDSet` and `DIDDelete`
- Added integration test for credential transactions `CredentialAccept` and `CredentialDelete`
- Added integration test for `DepositPreauth` transaction
- Added integration test for escrow transactions.
- Added integration test for payment and payment channels transactions.
- Added integration test for vault transactions
- Added integration test for oracle transactions `OracleSet` and `OracleDelete`
- Added integration test for NFT transaction `NFTModify`
- Added integration tests for MPT transactions `MPTokenAuthorize`, `MPTokenIssuanceCreate`, `MPTokenIssuanceDestroy` and `MPTokenIssuanceSet`
- Added `RippleTimeToUnixSeconds` function
- Added `GetAMMInfo` query for both RPC and WebSocket clients
- Added unit tests for `amm_info` request and response serialization
- Added integration test for amm transactions
- Added `pkg/decodehook` package with shared `JSON()` decode hook for `mapstructure`
- Added `hash.PaymentChannel()` function to compute payment channel ID from source, destination, and sequence
- Added `hash.MPTID()` function to compute MPT ID from sequence and issuer
- Added `ObjectType` constants for `DID`, `MPToken`, `MPTIssuance`, `Oracle`, `PermissionedDomain`, and `Vault` in account objects query

### Changed

#### Makefile

- Changed localnet rippled image to `develop`
- Exposed RPC port in localnet command
- Use `gotest` (colorized output) with fallback to `go test`

### Fixed

#### xrpl

- Validate `DomainID` is valid hexadecimal in `IsDomainID` check (previously only checked length).
- Validate `MPTokenMetadata` length (max 1024 bytes) in `MPTokenIssuanceCreate` (previously only checked hex format).
- Reject `MPTokenIssuanceSet` when `Holder` equals `Account` (`temMALFORMED` per rippled spec).
- Validate `MPTokenIssuanceID` is valid hexadecimal in `MPTokenIssuanceSet`, `MPTokenIssuanceDestroy`, and `MPTokenAuthorize` (previously only checked non-empty).
- `PaymentChannelCreate.Flatten()` and `PaymentChannelFund.Flatten()` now set `TransactionType` in flattened output.

#### binary-codec

- `UInt64` type now validates hex string length (max 16 chars) before padding, preventing silent overflow.

#### xrpl/websocket

- `GetResult` now composes a `jsonUnmarshalerHookFunc` alongside the existing `TextUnmarshallerHookFunc`, so any target type implementing `json.Unmarshaler` is decoded via its own `UnmarshalJSON` rather than by mapstructure directly.

#### xrpl/queries/server/types

- `State.ValidatorListExpires` remains a `string`. A custom `UnmarshalJSON` on `State` now accepts both a JSON string and a JSON number for that field, converting the number to its string representation. This fixes a crash when rippled returns `0` for `validator_list_expires` over WebSocket.

#### xrpl/ledger-entry-types

- Fixed `AuthAccount.Flatten()` storing `types.Address` without converting to `string`, causing binary codec serialization to fail.

#### Makefile

- Corrected localnet setup to automatically create ledgers periodically

### Removed

#### xrpl/transaction

- Removed integration tests for obsolete transactions `Batch` and `DelegateSet`

## [v0.1.17]

### Fixed

#### pkg/crypto

- **Fixed a bug in secp256k1 `deriveScalar` where the discriminator and iteration counter were written to the input seed slice instead of their own buffers.** The old code wrote `discrim` and `i` values into `bytes[0..3]` (the caller's seed) rather than into `discrimBytes[0..3]` and `shiftBytes[0..3]`, causing two problems:
  1. **Input mutation**: the seed passed by the caller was silently corrupted on every call.
  2. **Zero-hashing**: the actual `discrimBytes` and `shiftBytes` arrays were never populated, so the hash always received zeros regardless of the discriminator or iteration values.
- **Practical impact was limited**: because the hash of the seed is written *before* the mutation, and the first iteration (`i = 0`) with `discrim = 0` produces the same zeros in both the buggy and fixed code paths, the bug was invisible for the overwhelmingly common case (a valid scalar is found on the first try, which happens with probability ~1 − 2⁻²⁵⁶). The bug would only produce incorrect results in the astronomically rare scenario where the first hash overflows the curve order or is zero, triggering a retry with the now-corrupted seed. No real-world keypair derivation is believed to have been affected.
- Replaced manual DER signature encoding/decoding with the `dcrec/secp256k1` library's `Serialize()` and `ParseDERSignature()`, and replaced `btcsuite/btcd/btcec/v2` with `decred/dcrd/dcrec/secp256k1/v4` (v4.4.1).

#### xrpl/transaction

- **`BaseTx.Flatten()` now preserves `Sequence: 0` when `TicketSequence` is set.** Previously, the condition `if tx.Sequence != 0` caused `Sequence` to be omitted from the flattened transaction when its value was `0`. This caused `Autofill` to overwrite it with the account's current sequence number, resulting in both a non-zero `Sequence` and a `TicketSequence` being present, which the server rejects with `temSEQ_AND_TICKET`.

#### xrpl

- Fixed struct-typed JSON fields not being omitted from JSON output when zero-valued. Previously, `omitempty` was used but had no effect on struct types, causing empty structs to always be serialized. Replaced with `omitzero` (Go 1.24+) to match the original intent.
- `waitForTransaction` in both RPC and WebSocket clients now checks `txResponse.Validated` and returns early once the transaction is confirmed, instead of only relying on ledger sequence. The RPC client also now handles `txnNotFound` errors gracefully during the polling loop.
- RPC client now applies a default timeout (`common.DefaultTimeout`) to the HTTP client. `NewClientConfig` keeps `Config.timeout` and `http.Client.Timeout` in sync, if the HTTP client already has a custom timeout it is respected, otherwise the config default is applied.

## [v0.1.16]

### Added

#### binary-codec

- Added `Int32` serialized type with two's complement encoding for signed 32-bit integers.
- Added comprehensive tests for `Number` type covering roundtrip encoding/decoding, error cases, hex roundtrip, zero handling, and parser errors.

#### xrpl

- Added `flag` package with `Contains` utility function to check if a flag is fully set within a combined flag value.
- Added `Vault` ledger entry type with support for XRP, IOU, and MPT assets.
- Added vault transaction types:
  - `VaultCreate` - Creates a new vault with asset configuration, optional scale, and privacy/transferability flags.
  - `VaultSet` - Updates an existing vault's settings.
  - `VaultDelete` - Deletes an existing vault.
  - `VaultDeposit` - Deposits assets into a vault.
  - `VaultWithdraw` - Withdraws assets from a vault, with optional `Destination` and `DestinationTag`.
  - `VaultClawback` - Claws back assets from a vault holder.
- Added `VaultWithdrawalPolicy` type with `VaultStrategyFirstComeFirstServe` constant for specifying vault withdrawal strategies.
- Added `vault_info` query for both RPC and WebSocket clients with lookup by `VaultID` or `Owner`+`Seq`, including `AssetsMaximum`, `Data`, and `Scale` fields in the response.
- Added `ManagementFeeOutstanding` and `LoanScale` fields to `Loan` ledger entry type.
- Added `ManagementFeeRate` and `Data` fields to `LoanBroker` ledger entry type.
- Added `LoanPay` transaction flags: `TfLoanPayOverpayment`, `TfLoanPayFullPayment`, `TfLoanPayLatePayment` with mutual exclusivity validation and flag setter methods.
- Added `DestinationTag` field to `LoanBrokerCoverWithdraw` transaction.
- Added `IsMPTCurrency` validation helper for MPT currency amounts, and updated `IsAmount` to support MPT amounts.
- Added `SignLoanSetByCounterparty` to sign a LoanSet transaction as the counterparty (single-sign or multisign).
- Added `SignLoanSetByCounterpartyBlob` convenience wrapper that accepts a hex-encoded transaction blob.
- Added `CombineLoanSetCounterpartySigners` to merge multiple counterparty multisig transactions into one.
- Added `CombineLoanSetCounterpartySignersBlob` convenience wrapper that accepts hex-encoded transaction blobs.
- Added integration test for full lending protocol lifecycle (VaultCreate -> VaultDeposit -> LoanBrokerSet -> LoanSet with counterparty signing).

### Changed

#### binary-codec

- Refactored `Number` (STNumber) serialization to use `big.Int` mantissa instead of `int64`, supporting values that exceed the `int64` range. Updated mantissa bounds from 10^15–(10^16-1) to 10^18–(10^19-1), added rounding for mantissa truncation, underflow detection, and trailing-zero stripping in scientific/decimal formatting.
- Renamed `PreviousPaymentDate` to `PreviousPaymentDueDate` in `definitions.json`.

#### xrpl

- Extracted `Asset` to its own file and added MPT asset support in `IsAsset` validation.
- Renamed `PreviousPaymentDate` type to `PreviousPaymentDueDate` to align with protocol field naming.
- Updated `Loan` ledger entry `PreviousPaymentDate` field to `PreviousPaymentDueDate`.
- Make `ComputeSignature` public

### Fixed

#### binary-codec

- Fixed `FromJSON` returning `ErrInvalidCurrency` instead of `ErrInvalidIssueObject` when `mpt_issuance_id` value is not a string.
- Moved `ErrInvalidCurrency` to `currency.go` where it belongs.

#### xrpl

- Add missing `omitempty` tag to `RipplePathFindRequest.Domain`
- Added nil guards for `opts` in `SubmitTx` and `SubmitTxAndWait` client methods.

## [v0.1.15]

### Added

#### xrpl

- `EncodeMPTokenMetadata`, `DecodeMPTokenMetadata` and `ValidateMPTokenMetadata` utils to encode, decode and validate MPTokenMetadata as per XLS-89 standard.
- `AuthorizeChannel` to authorize a payment channel.
- Added `Loan` and `LoanBroker` ledger entry types for the lending protocol.
- Added loan transaction types:
  - `LoanSet` - Creates or updates a loan with terms including principal, interest rates, payment intervals, and fees.
  - `LoanDelete` - Deletes an existing loan.
  - `LoanManage` - Modifies loan state (default, impair, unimpair).
  - `LoanPay` - Submits a payment on a loan.
- Added loan broker transaction types:
  - `LoanBrokerSet` - Creates or updates a loan broker with management fee rates, cover rates, and debt limits.
  - `LoanBrokerDelete` - Deletes a loan broker.
  - `LoanBrokerCoverDeposit` - Deposits first-loss capital into a loan broker.
  - `LoanBrokerCoverWithdraw` - Withdraws first-loss capital from a loan broker.
  - `LoanBrokerCoverClawback` - Claws back first-loss capital from a loan broker.
- Added supporting types for loan transactions:
  - `XRPLNumber` - Represents XRPL numbers as strings.
  - `OwnerCount`, `CoverRate`, `InterestRate`, `PreviousPaymentDate` - Wrapper types for uint32 values.
  - `Data`, `GracePeriod`, `PaymentInterval`, `PaymentTotal`, `LoanBrokerID` - Additional wrapper types for loan-related fields.

### Fixed

#### xrpl

- `rpc` client timeout fetched from config.

## [v0.1.14]

### Fixed

#### xrpl

- Bumped `golang.org/x/crypto` version to `v0.45.0`
- Fix `websocket` client retrial mechanism on transaction await.
- `TxResponse` `Meta` field type changed to `TxMetadataBuilder`, enabling custom parsing for specific transactions metadata such as `Payment`, `NFTokenMint`, etc.

## [v0.1.13]

### Added

#### binary-codec

- `Number` and `AssetScale` fields to `definitions.json`.

#### xrpl

- `PermissionedDEX` support (XLS-81d).

### Fixed

#### xrpl

- `OracleSet` transaction to Flatten correctly and `Oracle` PriceDataSeries array.

#### binary-codec

- `definitions.json` where `LastUpdatedTime` had a typo issue.

### Refactored

#### xrpl

- Replaced `bip32` and `bip39` dependencies due to repository deletion and, therefore, dependency outdated.

## [v0.1.12]

### Added

#### xrpl

- Adds `PermissionedDomain` ledger entry type (XLS-80d).
- Adds `TokenEscrow` support (XLS-85).

### Fixed

- Flatten function in Escrow transaction types for Destination and Owner fields.

## [v0.1.11]

### BREAKING CHANGES

#### xrpl

- Moved `Signers` type from `github.com/Peersyst/xrpl-go/xrpl/transaction` package to `github.com/Peersyst/xrpl-go/xrpl/transaction/types`.

### Added

#### binary-codec

- Added `MPToken` definitions.
- Added `Hash192` type.
- Added functions to serialize and deserialize `MPTCurrencyAmount`.
- Added `GranularPermissions` and `DelegatablePermissions` entries to definitions.
- Added `PermissionValue` serialized type with custom serializer routing.
- Added`EncodeForSigningBatch` function.

#### xrpl

- Added `AMMClawback` transaction type.
- Added `MPTokenAuthorize`, `MPTokenIssuanceCreate`, `MPTokenIssuanceDestroy`, `MPTokenIssuanceSet` transactions. It also adds the `types.Holder`, `types.AssetScale`, `types.MPTokenMetadata` and `types.TransferFee` types to represent the holder of the token, the asset scale, the metadata and the transfer fee of the token respectively.
- Added `NFTokenMintOffer` support by adding `Amount`, `Expiration`, and `Destination` fields to `NFTokenMint` transaction. Also add `NFTokenMintMetadata` struct to handle transaction metadata with `nftoken_id` and `offer_id` fields.
- Added `MPTCurrencyAmount` for currency kinds.
- Added unit tests for `MPTCurrencyAmount`.
- Added `NFTokenModify` transaction type.

##### Account Permission Delegation (XLS-74d, XLS-75d)

- Added `DelegateSet` transaction type (XLS-74d) with validation and error support.
- Added `Delegate` ledger entry type (XLS-74d).
- Added `PermissionValue` and `Permission` types for delegated permissions.
- Added integration tests for `DelegateSet` submission and delegated `Payment` execution (XLS-75d).

##### Batch (XLS-56d)

- Added `Batch` transaction type.
- Added `CombineBatchSigners` function to combine the batch signers of a set of transactions into a single transaction.
- Added `SignMultiBatch` function to sign a multi-account Batch transaction.
- Added `TfInnerBatchTxn` flag.

## Changed

### binary-codec

- Refactored `Issue` codec type to support `Currency` and `Issuer` fields.

### Dependencies

- Bumped Go version to 1.23.0.

## Fixed

### xrpl

- Fixed some flatten fields with the `Flatten` function for `NFTokenMint`, `NFTokenCancel`, `NFTokenCreate`, `NFTokenBurn`

## [v0.1.10]

### BREAKING CHANGES

#### xrpl

- `Submit` client method is renamed to `SubmitTxBlob` in both clients.
- `SubmitAndWait` client method is renamed to `SubmitTxBlobAndWait` in both clients.

### Added

#### xrpl

- Added `SubmitTx` and `SubmitTxAndWait` client methods to both clients.
- Added support for the Credential fields in the following transaction types:
  - Payment
  - DepositPreauth
  - AccountDelete
  - PaymentChannelClaim
  - EscrowFinish
- Added the `credential` ledger entry for the `account_objects` request.
- Added tec/tef/tel/tem/ter TxResult codes.
- Added `XLS-80d` support with `PermissionedDomain` transaction types:
  - `PermissionedDomainSet`
  - `PermissionedDomainDelete`

### Fixed

#### binary-codec

- Added native `uint8` type support for `Uint8` type.

#### big-decimal

- Fixed `BigDecimal` precision.

## [v0.1.9]

### Added

#### xrpl

- Added support for all the Credential transaction types:
  - CredentialCreate
  - CredentialAccept
  - CredentialDelete

### Fixed

#### big-decimal

- Amounts transcoding fix for large values.

## [v0.1.8]

### Added

#### xrpl

- Added `BalanceChanges` to the `Transaction` type.

### Changed

#### xrpl

- Updated `AffectedNode` type fields to be a pointer to allow nil values.
- Fixed `BaseLedger` field in `ledger` response (v1 and v2). BaseLedger.Transactions is now an array of interfaces instead of a slice of `FlatTransaction` due to `Expand` field in the request.

## [v0.1.7]

### Added

#### xrpl

- Added support for websocket client subscriptions. Now you can subscribe to streams like `ledgerClosed`, `transaction`, `consensus`, `peerStatusChange`, `validationReceived`, etc.

## [v0.1.6]

### Added

#### xrpl

- Configurable timeout for the RPC client. New default timeout of 5 seconds instead of 1 second.

### Fixed

#### xrpl

- Updates some fields in AccountSet and Payment related transactions to a pointer to allow 0 or "" values. For example:
  - `DestinationTag`
  - `TickSize`
  - `Domain`
  - `WalletLocator`
  - `WalletSize`
  - `TransferRate`

- Adds more tests for setting some `asf` flags in `AccountSet`.
- Fixed `Transaction` field in `account_tx` response.
- Fixed `Ledger` field in `ledger` response. LedgerIndex is now an uint32 instead of a string.

## [v0.1.5]

### Added

#### xrpl

Support for the XLS-77d (deep freeze)

## [v0.1.4]

### Added

#### xrpl

- Added `GatewayBalances` and `GetAggregatePrice` queries.

### Fixed

#### xrpl

- Updated SignerQuorum in SignerListSet to be an interface{} with uint32 type assertion instead of a value (uint32).
  - This allows distinguishing between an unset (nil) and an explicitly set value, including 0 to delete a signer list.
  - Ensures SignerQuorum is only included in the Flatten() output when explicitly defined.
  - Updates the `Validate` method to make sure `SignerEntries` is not set when `SignerQuorum` is set to 0

## [v0.1.3]

### Added

- Added `APIVersion` field to the `Client` struct.
- Added `RippledAPIV1` and `RippledAPIV2` constants.
- Added missing `ctid` field on `TxRequest` v1 query.
- Added missing `NoRippleCheck` query (v1 & v2 support).

### Changed

- RippledAPIV2 is set as default API version. Queries and transactions are now compatible with Rippled v2 by default. V1 is still supported. In order to use v1, you need to use the `v1` package of each query type.

## [v0.1.2]

### Fixed

#### xrpl

- The `InfoRequest` for the `account_info` method had an incorrect field `signer_list` (an `s` was missing). The correct field is now `signer_lists`.  
  Link to the documentation [here](https://xrpl.org/docs/references/http-websocket-apis/public-api-methods/account-methods/account_info#request-format).

## [v0.1.1]

### Added

#### address-codec

- New `ErrInvalidAddressFormat` error.

### Fixed

#### binary-codec

- Fixed `AccountID` X-Address decoding/encoding support.

#### xrpl

- Replace `IsValidClassicAddress` with `IsValidAddress` on transactions `Validate` methods:
  - `AccountDelete`
  - `AMMBid`
  - `DepositPreauth`
  - `EscrowCancel`
  - `EscrowFinish`
  - `EscrowCancel`
  - `NFTokenBurn`
  - `NFTokenCreateOffer`
  - `NFTokenMint`
  - `NFTokenOffer`
  - `Payment`
  - `PaymentChannelCreate`
  - `SetRegularKey`
  - `SignerListSet`
  - `BaseTx`
  - `XChainBridge`
  - `XChainAccountCreateCommit`
  - `XChainAddAccountCreateAttestation`
  - `XChainAddClaimAttestation`
  - `XChainClaim`
  - `XChainCreateClaimID`
- Master address derivation on wallet `FromSeed` function.
- `NetworkID` field on `BaseTx` type.

## [v0.1.0]

### Added

#### binary-codec

- Updated `definitions`.
- New `DecodeLedgerData` function.
- `Quality` encoding/decoding functions.
- New `XChainBridge` and `Issue` types.

#### address-codec

- Address validation with `IsValidAddress`, `IsValidClassicAddress` and `IsValidXAddress`.
- Address conversion with `XAddressToClassicAddress` and `ClassicAddressToXAddress`.
- X-Address encoding/decoding with `EncodeXAddress` and `DecodeXAddress`.

#### keypairs

- New `DeriveNodeAddress` function.

#### xrpl

- New `AccountRoot`, `Amendments`, `Bridge`, `DID`, `DirectoryNode`, `Oracle`, `RippleState`, `XChainOwnedClaimID`, `XChainOwnedCreateAccountClaimID` ledger entry types.
- New `Multisign` utility function.
- New `NftHistory`, `NftsByIssuer`, `LedgerData`, `Check`, `BookOffers`, `PathFind`, `FeatureOne`, `FeatureAll` queries.
- New `SubmitMultisigned` request.
- New `AMMBid`, `AMMCreate`, `AMMDelete`, `AMMDeposit`, `AMMVote`, `AMMWithdraw` amm transactions.
- New `CheckCancel`, `CheckCash`, `CheckCreate` check transactions.
- New `DepositPreauth` transaction.
- New `DIDSet` and `DIDDelete` transactions.
- New `EscrowCreate`, `EscrowFinish`, `EscrowCancel` escrow transactions.
- New `OracleSet` and `OracleDelete` oracle transactions.
- New `XChainAccountCreateCommitment`, `XChainAddAccountCreateAttestation`, `XChainAddClaimAttestation`, `XChainClaim`, `XChainCommit`, `XChainCreateBridge`, `XChainCreateClaimID` and `XChainModifyBridge` cross-chain transactions.
- New `Multisign` wallet method.
- Ripple time conversion utility functions.
- Added query methods for websocket and rpc clients.
- New `SubmitMultisigned`, `AutofillMultisigned` and `SubmitTxBlobAndWait` methods for both clients.
- Added `Autofill` method for rpc client.
- New `MaxRetries` and `RetryDelay` config options for both clients.

#### Other

- Implemented `secp256k1` algorithm.

### Changed

#### binary-codec

- Exported `FieldInstance` type.
- Updated `NewBinaryParser` constructor to accept `definitions.Definitions` as a parameter.
- Updated `NewSerializer` to `NewBinarySerializer` constructor.
- Refactored `FieldIDCodec` to be a struct with `Encode` and `Decode` methods.
- `FromJson` methods to `FromJSON`.
- `ToJson` methods to `ToJSON`.

#### address-codec

No changes were made.

#### keypairs

- Decoupled `ed25519` and `secp256k1` algorithms from `keypairs` package.
- Decoupled `der` parsing from `keypairs` package.

#### xrpl

- Renamed `CurrencyStringToHex` to `ConvertStringToHex` and `CurrencyHexToString` to `ConvertHexToString`.
- Renamed `HashSignedTx` to `TxBlob`.
- Wallet API methods have been renamed for better usability.
- Renamed `SendRequest` to `Request` methods for websocket and rpc clients.

### Fixed

#### xrpl

- Some queries did not have proper fields. All queries have been updated with the fields that are required by the XRP Ledger.
- Some transaction types did not have proper fields. All transaction types have been updated with the fields that are required by the XRP Ledger.
