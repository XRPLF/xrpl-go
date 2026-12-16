---
title: Core (unreleased)
---

**The same mnemonic can now produce a different wallet address.** If you use `wallet.FromMnemonic`, compare the derived address with the one you funded before signing. See the [mnemonic recovery guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#wallet-mnemonics).

### BREAKING CHANGES

#### module path

- The module path changed from `github.com/Peersyst/xrpl-go` to `github.com/XRPLF/xrpl-go`. Versions through `v0.3.1` remain available at the old path. New releases use only the new path. Once `v0.4.0` is published, update your imports and run `go get github.com/XRPLF/xrpl-go@v0.4.0` followed by `go mod tidy`. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#update-the-module-path).

#### binary-codec

- Changed `definitions.Definitions.Fields` from the unexported `fieldInstanceMap` type to `map[string]*FieldInstance` and removed the `github.com/ugorji/go/codec` dependency; `&defs.Fields` no longer implements `codec.Selfer` (`CodecEncodeSelf`/`CodecDecodeSelf`). Decode full definitions JSON documents with `definitions.LoadDefinitions` instead.
- The layout of `definitions.Definitions` changed with new exported and unexported fields, so existing non-empty unkeyed struct literals no longer compile; use keyed literals or `definitions.LoadDefinitions`. Loaded definitions are read-only for type-code reverse lookups: `GetTransactionTypeNameByTransactionTypeCode` and `GetLedgerEntryTypeNameByLedgerEntryTypeCode` use indexes built at load time, so mutating `TransactionTypes` or `LedgerEntryTypes` in place leaves those two lookups stale instead of rescanning as v0.3.1 did; a copied `Definitions` value falls back to scanning. Other lookups, such as transaction results, delegatable permissions, and field headers, still read their maps directly.
- `types.SerializedType.ToJSON` now takes a `types.DecodeContext`. Pass `types.DecodeContext{}` for a root object or a fixed-width value, `types.DecodeContext{Length: &n}` for a length-prefixed value, or set `FieldName` for a field-specific UInt64 representation. Implementations of `SerializedType` must update their method signature. `Currency.ToJSON` now always reads 20 bytes and ignores `Length` (`types.ErrMissingCurrencyLengthOption` is deprecated), and `Vector256.ToJSON` returns `types.ErrNoLengthPrefix` instead of panicking when `Length` is nil.
- `Encode`, `EncodeBytes`, `EncodeForSigning`, `EncodeForSigningBytes`, `EncodeForSigningCounterparty`, `EncodeForSigningSponsor`, `EncodeForMultisigning`, `EncodeForMultisigningCounterparty`, `EncodeForMultisigningSponsor`, and `STObject.FromJSON` reject unknown fields at the top level and in nested `STObject` and `STArray` values, matching `xrpld`'s `STParsedJSON`. In v0.3.1, `Encode` and the signing helpers silently dropped unknown top-level fields. `STObject.FromJSON` already rejected them. Signing helpers now also check skipped non-signing containers supplied as `map[string]any`, `[]any`, or `[]map[string]any`. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#strict-binary-codec-encoding-and-decoding).
- Currency encoding across `types.EncodeIssuedCurrencyCode`, `types.Currency.FromJSON`, and `PathSet` now accepts only 3-character standard ASCII codes or 40-character hex strings (matching `xrpld` and `xrpl.js`), rejecting legacy 42-character `0x`-prefixed currency codes with `*types.InvalidCodeError` (wrapping `types.ErrInvalidCurrency`). Issued currency encoding (`types.EncodeIssuedCurrencyCode` and issued `Amount`) also rejects the all-zero 40-character XRP hex code (`0000000000000000000000000000000000000000`), and `Currency.FromJSON` rejects the reserved ISO-encoded XRP code (`0000000000000000000000005852500000000000`), matching `xrpld`.
- `Decode`, `DecodeBytes`, and `STObject.ToJSON` now reject duplicate fields (`types.ErrDuplicateField`) and top-level `ObjectEndMarker` or `ArrayEndMarker` (`types.ErrUnexpectedEndMarker`), matching `xrpld`.
- `types.Hash128.ToJSON` now returns `""` instead of `"00000000000000000000000000000000"` when decoding 16 zero bytes (such as a cleared `EmailHash`), matching `xrpl.js` and `xrpl-py`.
- Removed `types.XChainBridge` and all XChain protocol definitions (XChain ledger entry types, transaction types, fields, flags, and format entries) from `definitions.json` while keeping the `tecXCHAIN_*` and `temXCHAIN_*` result codes. Encoding or decoding XChain transactions or ledger entries (by name or numeric code) now returns an error. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#xchainbridge-removal).
- `Encode` now validates `TransactionType` and `LedgerEntryType` against their respective tables in `definitions.json`, rejecting unknown numeric codes (including codes absent from the embedded snapshot), negative sentinel entries such as `"Invalid"`, cross-table enum names, and string values in ordinary `UInt16` fields. `definitions.GetTransactionTypeCodeByTransactionTypeName`, `GetLedgerEntryTypeCodeByLedgerEntryTypeName`, and their reverse lookup methods now return `NotFoundError` / `NotFoundErrorInt` for negative sentinel entries such as `"Invalid"` (previously `-1, nil` / `"Invalid", nil`). `types.UInt16.FromJSON` now accepts numeric values in `[0, 65535]` only; use `definitions.Get().ResolveTransactionType` or `ResolveLedgerEntryType` (or `binarycodec.Encode`) for enum names.

#### dependencies

- Raised the minimum Go version from 1.25.13 to 1.26.12 to fix standard-library vulnerabilities in `net/http`, `net/textproto`, and `crypto/tls` (GO-2026-6603, GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6610, GO-2026-6611, GO-2026-6612, GO-2026-6613, GO-2026-6617, GO-2026-6859). Go 1.25 no longer receives security fixes, and `golang.org/x/crypto` v0.60.0 requires Go 1.26. Modules that build with Go 1.25 must upgrade Go before they use this release.

#### xrpl/ledger-entry-types

- Added fields to `AMM`, `Delegate`, `DepositPreauthObj`, `DirectoryNode`, `Escrow`, `FeeSettings`, `LoanBroker`, `MPToken`, `MPTokenIssuance`, `Oracle`, `PayChannel`, and `SignerList`. Existing non-empty unkeyed struct literals for these types no longer compile. Use keyed literals instead.
- Added `AuthorizeCredentials` (`types.AuthorizeCredentialList`, a slice) to `DepositPreauthObj` and marked `Authorize` with `omitempty`; the new slice field makes `DepositPreauthObj` non-comparable in Go (`a == b` no longer compiles and `any(a) == any(b)` panics at runtime). Use `reflect.DeepEqual` or field-by-field comparison instead.
- Changed `FeeSettings.ReferenceFeeUnits`, `FeeSettings.ReserveBase`, and `FeeSettings.ReserveIncrement` from `uint32` to `*uint32` with `omitempty` so absent post-`XRPFees` fields remain distinct from explicit `0`.
- Moved `NFToken` from `xrpl/transaction/types` to `xrpl/ledger-entry-types`, changed `NFTokenPage.NFTokens` from `[]types.NFToken` to `[]NFTokenWrapper` to match the xrpld wire format `[{"NFToken": {"NFTokenID": ..., "URI": ...}}]`, and marked `NFToken.NFTokenURI` with `omitempty`.
- Changed `Loan.OverpaymentFee` from `*types.XRPLNumber` to `*uint32` to match xrpld's `UInt32` JSON number encoding and `LoanSet.OverpaymentFee`.
- Removed `PermissionedDomain.Fee`, which is a transaction-only field not present on the ledger entry.
- Changed `AMM.LedgerEntryType` from `string` to `EntryType` to match all other ledger entry structs.
- Removed `Bridge`, `XChainOwnedClaimID`, `XChainOwnedCreateAccountClaimID`, their attestation and proof types (`XChainClaimProofSig`, `XChainClaimAttestation`, `XChainCreateAccountProofSig`, `XChainCreateAccountAttestation`), their `EntryType` constants (`BridgeEntry`, `XChainOwnedClaimIDEntry`, `XChainOwnedCreateAccountClaimIDEntry`), and their `EmptyLedgerObject` cases because `xrpld` removed `XChainBridge` (XRPLF/rippled#8255).

#### xrpl/queries

- Added request and response fields to existing structs across `xrpl/queries/account`, `clio`, `ledger`, `nft`, `oracle`, `path`, `server`, `subscription`, and `transactions` (including embedding `common.BaseRequest` in `transactions.EntryRequest`). Existing non-empty unkeyed positional struct literals for these types no longer compile. Use keyed literals instead.
- Removed redundant custom `MarshalJSON` methods from `amm.InfoRequest`, `ledger.EntryRequest`, `server.DefinitionsRequest`, and `transactions.SimulateRequest`, so these request types no longer implement `json.Marshaler`. Call `json.Marshal(req)` instead of `req.MarshalJSON()`.
- In v1 and v2, `account_tx`, `nft_history`, and `tx` now decode numbers in dynamic transaction and metadata maps as `json.Number`. Existing type assertions to `float64` can panic. For `Sequence`, use `seq, ok := typecheck.ToUint32(tx["Sequence"])` and check `ok`.

#### xrpl/queries/account

- Changed `InfoResponse.QueueData` (v1 & v2) from `types.QueueData` to `*types.QueueData`, `QueueData.AuthChangeQueued` from `bool` to `*bool`, and `QueueData.MaxSpendDropsTotal` from `types.XRPCurrencyAmount` to `*types.XRPCurrencyAmount`, so absent fields remain distinct from zero/false and an empty `queue_data: {"txn_count": 0}` is preserved.
- Changed `Transaction.Meta` (v1 & v2) from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder` so expanded `account_tx` responses preserve synthetic fields (`NFTokenID`, `NFTokenIDs`, `OfferID`, `MPTIssuanceID`). Call `tx.Meta.AsTxObjMeta()` where a `transaction.TxObjMeta` or `transaction.TxMeta` is required.
- `Transaction` (v2) and `v1/types.AccountData` now implement `json.Unmarshaler`, and `v1.Transaction` now implements `json.Unmarshaler` and `json.Marshaler`. Anonymously embedding them (or pointers to them) in a wrapper struct promotes these methods; embed a defined type to keep standard sibling field encoding/decoding.
- `TransactionsRequest.Validate` (v1 & v2) now uses `types.ValidateTransactionsRequest` to reject empty `Account` (`ErrNoAccountID`, now aliased to `types.ErrNoAccountID`), reversed `LedgerIndexMin`/`LedgerIndexMax` bounds (`common.ErrInvalidLedgerRange`), conflicting point selector plus range (including `-1` bounds) on v2 (`common.ErrLedgerSelectorAndRange`), invalid `Delegate.DelegateFilter` values (`types.ErrInvalidDelegateFilter`), and malformed non-empty `Delegate.CounterParty` addresses (`types.ErrInvalidDelegateCounterParty`).

#### xrpl/queries/clio

- Renamed v2 `NFTHistoryTransactions.Tx` (`json:"tx,omitempty"`) to `TxJSON` (`json:"tx_json,omitempty"`) to match Clio's API v2 wire format, and changed `NFTHistoryTransactions.Meta` (v1 & v2) from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder`.
- Changed `NFTHistoryRequest.LedgerIndexMin` and `LedgerIndexMax` (v1 & v2) from `uint` to `int` so Clio's `-1` open-bound sentinel can be represented.
- Changed `NFTsByIssuerRequest.NftTaxon` and `NFTsByIssuerResponse.NFTokenTaxon` from `uint32` to `*uint32` so explicit taxon `0` is distinct from absent, and removed `omitempty` from `types.NFToken.URI`.
- Changed the JSON tag on `NFTInfoResponse.NFTokenSequence` (v1 & v2) and `types.NFToken.NFTokenSequence` from `nft_sequence` to `nft_serial`.
- `NFTHistoryTransactions` (v1 & v2) now implement `json.Unmarshaler` (and v1 `NFTHistoryTransactions` implements `json.Marshaler`). Anonymously embedding them promotes these methods; embed a defined type to keep standard sibling decoding.
- `NFTHistoryRequest.Validate` (v1 & v2) now rejects unsupported Clio ledger names `current`/`closed` and typed nil ledger pointers (`common.ErrUnsupportedClioLedgerSpecifier`), bounds below `-1` or reversed bounds (`common.ErrInvalidLedgerRange`), and combining any point ledger selector (including `common.Validated`) with a concrete range (`types.ErrNFTHistoryLedgerAndRange`, wrapping `common.ErrLedgerSelectorAndRange`). `NFTsByIssuerRequest.Validate` now rejects unsupported Clio ledger specifiers (`common.ErrUnsupportedClioLedgerSpecifier`).

#### xrpl/queries/ledger

- Removed the `Bridge`, `BridgeAccount`, `XChainOwnedClaimID`, and `XChainOwnedCreateAccountClaimID` selectors from `EntryRequest`, their selector types (`BridgeSelector`, `XChainOwnedClaimIDSelector`, `XChainOwnedClaimIDSelectorFields`, `XChainOwnedCreateAccountClaimIDSelector`, `XChainOwnedCreateAccountClaimIDSelectorFields`), and `ErrInvalidBridgeSelector`.
- Changed `Response.Ledger` (v1 & v2) from `BaseLedger` to `*BaseLedger` (omitted when the server returns a default `closed`/`open` pair instead of a selected ledger) and `Response.Validated` (v1 & v2) from `bool` to `*bool`.
- Changed v2 `DataResponse.LedgerIndex` from `string` to `common.LedgerIndex` to match xrpld's numeric `ledger_index`.
- Changed `BaseLedger.AccountState` (v1 & v2) from `[]ledger.FlatLedgerObject` to `[]any` and v1 `QueueData.Tx` from `transaction.FlatTransaction` to `any` so unexpanded string IDs and hashes decode without error, and removed v2 `QueueData.Tx` (API v2 emits item-level `hash`/`tx_json`/`tx_blob` instead).
- `v1/types.State` is now a type alias for `types.State` (`type State = ledgertypes.State`). Remove duplicate cases from type switches that distinguish them.
- `types.State` now implements `json.Unmarshaler` and `json.Marshaler` (rejecting empty string `"data": ""` with `types.ErrInvalidStateField`), using `json.Decoder.UseNumber` for dynamic ledger objects. Anonymously embedding `types.State` promotes these methods; embed a defined type to keep standard sibling encoding/decoding.

#### xrpl/queries/oracle

- Renamed `GetAggregatePriceRequest.TrimThreshold` (`json:"trim_threshold,omitempty"`) to `TimeThreshold` (`json:"time_threshold,omitempty"`) and changed its type from `uint32` to `*uint32` to match `xrpld` and XLS-47 while allowing explicit `0` to be sent (on Clio, `0` filters to the latest timestamp; on `xrpld`, `0` disables time filtering).
- `GetAggregatePriceRequest.Validate` now checks required `BaseAsset`/`QuoteAsset`, 1 to 200 valid `Oracles` entries (validating `OracleDocumentID` as a `uint32` integer or decimal string), and `Trim <= 25`.

#### xrpl/queries/path

- Removed `types.BookOfferCurrency`; `BookOffersRequest.TakerGets` and `TakerPays` (v1 & v2) now use `ledger.Asset`.
- Changed `BookOffersResponse.Validated` (v1 & v2) from `bool` to `*bool` with `omitempty` so omitted Clio fields remain distinct from explicit `false`.
- Changed `types.BookOffer.TakerPays`, `TakerGets`, `TakerPaysFunded`, and `TakerGetsFunded` from `any` to `types.CurrencyAmount`, implemented `BookOffer.UnmarshalJSON`, and added `AdditionalBooks` (`[]ledger.Book`, making `BookOffer` non-comparable in Go).
- Changed `BookOffersRequest.LedgerIndex` (v1 & v2) from `common.LedgerIndex` to `common.LedgerSpecifier`, and updated `BookOffersRequest.Validate` to reject conflicting MPT and currency/issuer selectors (`common.ErrConflictingBookAsset`), invalid book assets (`common.ErrInvalidBookAsset`), and identical book sides (`common.ErrIdenticalBookAssets`).
- Changed `FindResponse.Status` (v1 & v2) from `bool` to `string` to match xrpld's `"status": "success"` result field.
- Changed `types.RippleAlternative` to a type alias for `types.Alternative` (`type RippleAlternative = Alternative`) so convert-all `ripple_path_find` responses expose per-alternative `DestinationAmount`. Remove duplicate cases from type switches that distinguish them.
- Changed `FindCreateRequest.Paths` (v1 & v2) from `[]transaction.PathStep` to `[][]transaction.PathStep` so each path can contain multiple steps.
- Added the `Credentials` slice (`txtypes.CredentialIDs`) to `DepositAuthorizedRequest` and `DepositAuthorizedResponse` (v1 & v2). These structs are no longer comparable.

#### xrpl/queries/server

- Changed `FeatureResponse` from `map[string]types.FeatureStatus` to a struct (`Features`, `Majority *uint32`, `LedgerHash`, `LedgerIndex`, `Validated *bool`) implementing `json.Unmarshaler` and `json.Marshaler`. Decoding places 64-hex amendment entries in `Features`, accepts known envelope fields, and ignores unknown non-amendment keys; malformed envelope fields and invalid amendment values return `ErrInvalidFeatureResponse`. Encoding rejects non-64-hex amendment keys with `ErrInvalidFeatureResponse`.
- Changed `types.State.ValidatorListExpires` from `string` to `*uint32` to match xrpld's machine-readable `server_state` response, and removed `types.State.UnmarshalJSON`.

#### xrpl/queries/subscription

- `types.OrderBookStream` is now a type alias for `types.TransactionStream` (`type OrderBookStream = TransactionStream`). Remove duplicate `OrderBookStream` cases from type switches that already handle `TransactionStream`.
- Changed `Meta` on `types.TransactionStream` (and its alias `types.OrderBookStream`), `v1/types.TransactionStream`, and `v1/types.OrderBookStream` from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder` so stream notifications preserve synthetic metadata IDs.
- `types.TransactionStream` (and its alias `types.OrderBookStream`) now implements `json.Unmarshaler`. Numbers in the transaction map decode as `float64` for both `tx_json` and `transaction` payloads. Anonymously embedding `TransactionStream` or `OrderBookStream` (or pointers to them) in a wrapper struct promotes `UnmarshalJSON`, which prevents sibling fields from decoding and returns `*json.InvalidUnmarshalError` when an embedded pointer is `nil`. Embed a defined type (not a type alias), such as `type Fields types.TransactionStream`, to keep standard struct decoding for sibling fields.
- Changed `types.OrderBook.TakerGets`/`TakerPays` (v1 & v2) and `UnsubscribeOrderBook.TakerGets`/`TakerPays` (v1 & v2) from `types.IssuedCurrencyAmount` to `ledger.Asset` to support MPT book selectors, marked `types.OrderBook.Taker` with `omitempty`, removed `omitzero` from `UnsubscribeOrderBook.TakerGets`/`TakerPays`, and updated `Request.Validate` and `UnsubscribeRequest.Validate` (v1 & v2) to validate every book pair (`common.ErrConflictingBookAsset`, `common.ErrInvalidBookAsset`, `common.ErrIdenticalBookAssets`) with `books[i]` and side context.
- Changed `Response.Offers` (v1 & v2) from `[]ledger.Offer` to `[]pathtypes.BookOffer` to preserve the funded and owner-funds snapshot fields; `TakerGets`, `TakerPays`, `TakerGetsFunded`, and `TakerPaysFunded` are `types.CurrencyAmount`, while `OwnerFunds` remains a `string`.

#### xrpl/queries/transactions

- Removed v2 `EntryResponse.Metadata` in favor of `Meta` (`transaction.TxMetadataBuilder`, `json:"meta,omitzero"`), matching xrpld and Clio API v2 responses and `TxResponse.Meta`, and changed v1 `EntryResponse.Metadata` from `transaction.TxObjMeta` to `transaction.TxMetadataBuilder` (keeping `json:"metadata"`).
- Changed the JSON tag on v1 `TxResponse.CtID` from `ct_id` to `ctid`, implemented `UnmarshalJSON`/`MarshalJSON` on v1 `TxResponse` to place JSON transaction fields at the response root and binary payloads under string `"tx"`/`"meta"`, and implemented `UnmarshalJSON` on v2 `TxResponse`.
- `TxRequest.Validate` (v1 & v2) now rejects a nil receiver and requires exactly one of `Transaction` or `CTID` (`ErrInvalidTxRequest`). The hash must be `"0"` or 64 hexadecimal characters (`common.ErrInvalidTxHash`). A CTID must have 16 hexadecimal characters starting with `C` or `c` (`common.ErrInvalidCTID`). When both ledger bounds are positive, `max_ledger - min_ledger` must be between 0 and 1000 inclusive (`common.ErrInvalidLedgerRange`, `common.ErrExcessiveTxLedgerRange`).

#### xrpl/rpc, xrpl/websocket

- Removed `SetAPIVersion(int)` from `rpc.APIVersionRequest` (and therefore `rpc.XRPLRequest`) so it matches `websocket/interfaces.Request`, because `rpc.Client` now injects `api_version` into the serialized payload without mutating caller requests (`common.BaseRequest.SetAPIVersion` remains for concrete request types).
- Removed `ErrLastLedgerSequenceFieldMustBeAbsent` because inner `Batch` transactions may now include `LastLedgerSequence`, matching `xrpld`. Client `Autofill` and unsigned `SubmitTx` now enforce the same stateless `Batch` rules before issuing network requests (2 to 8 inner transactions, recognized non-`Batch` inner `TransactionType`, `TfInnerBatchTxn`, valid inner `Fee`/`SigningPubKey`/`LastLedgerSequence`, no `TxnSignature`/`Signers`, and inner `Payment` `DeliverMax` normalization), rejecting invalid batches before pricing or signing. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#batch-transactions).
- `rpc.XRPLResponseWarning` and `websocket.ResponseWarning` are now type aliases for `xrpl/queries/common.ResponseWarning` (shared with `xrpl/queries/subscription/types.ResponseWarning`). Remove duplicate cases from type switches that distinguish them.
- `SubmitTx`, `SubmitTxBlob`, `SubmitTxAndWait`, `SubmitTxBlobAndWait`, and `SubmitMultisigned` now reject a standalone `LoanSet` with a missing or structurally incomplete `CounterpartySignature` (`ErrLoanSetMissingCounterpartySignature`, including rejecting `SigningPubKey` alongside `Signers` under `fixCleanup3_5_0`) before network access, autofill, signing, or encoding, enforce canonical multisigner list rules (1..32 unique non-zero classic accounts in strict ascending `AccountID` order) on the transaction's top-level `Signers` and a standalone `LoanSet`'s `CounterpartySignature.Signers` (not `SponsorSignature.Signers` or `BatchSigners[].Signers`), and reject forbidden nested `CounterpartySignature`/`SponsorSignature` fields on inner `Batch` transactions.

#### xrpl/transaction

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

- `FromMnemonic(mnemonic, opts)` now takes `*MnemonicOptions` for a custom BIP32 derivation path or `MasterAddress` and returns `(Wallet, error)` by value instead of `(*Wallet, error)`. Pass `nil` for the defaults and use `&w` where a `*wallet.Wallet` is required.
- `FromMnemonic` applies NFKD normalization before validation and derivation, matching xrpl.js. Compatibility spaces such as non-breaking spaces now produce the same address as single ASCII spaces. Other noncanonical whitespace is rejected.
- `FromMnemonic` now uses 32-byte BIP32 hardened derivation via `github.com/bsv-blockchain/go-sdk` v1.7.12. If an intermediate hardened private key starts with a zero byte, a subsequent hardened derivation produces a different key than in v0.1.13 through v0.3.1; a normal (non-hardened) child derived after that key is unaffected. On the default path (`m/44'/144'/0'/0/0`), the affected intermediate steps are `m/44'` and `m/44'/144'`, so about 0.78% of mnemonics derive a different address.
- `FromSeed` (and the new wallet constructors that accept a `MasterAddress` override) now validate `MasterAddress` with `addresscodec.DecodeAddress`, rejecting invalid addresses with `ErrInvalidMasterAddress` (wrapping `addresscodec.ErrInvalidAddressFormat`), tagged X-addresses with `ErrInvalidMasterAddress` wrapping `ErrAddressHasTag`, and `ACCOUNT_ZERO` with `ErrMasterAddressZero` (wrapping `ErrInvalidMasterAddress` and `transaction.ErrZeroAccountID`).
- `SignMultiBatch` now matches `xrpld` by rejecting the outer `Batch` `Account` in every inner role (`Account`, `Delegate`, `Counterparty`, and `Sponsor`) with `ErrBatchOuterAccountSigner` (wrapping `ErrBatchAccountNotFound`), instead of producing a signer for `CombineBatchSigners` to discard. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#batch-transactions).
- `Wallet.Sign` and `Wallet.Multisign` now take `transaction.FlatTransaction` (matching `Wallet.MultisignAs` and `SignAsSponsor`), and reject transactions that already carry a non-empty `TxnSignature` or non-nil `Signers` with `ErrTransactionAlreadySigned`, matching xrpl.js. Empty or nil `TxnSignature` and nil `Signers` (including typed nil slices) are stripped on the signing copy. See the [migration guide](https://xrplf.github.io/xrpl-go/docs/upgrading-from-v0.3.x-to-v0.4.0#offline-re-signing) for migration steps.
- `CombineLoanSetCounterpartySigners` and `CombineLoanSetCounterpartySignersBlob` now require a structurally complete first-party signature (`ErrBrokerMustSignFirst`, a deliberate library policy matching `xrpl.js` and `xrpl-py` because top-level `SigningPubKey` is a signing field that would invalidate `CounterpartySignature` if filled later) and enforce canonical counterparty multisigner rules (1..32 unique non-zero classic accounts, no `TxnSignature`, no `SigningPubKey` alongside `Signers`, and no unexpected keys).
- `Wallet.Sign` and `Wallet.Multisign` now return an error for unknown fields (including `DeliverMax` on non-`Payment` transactions) instead of silently dropping them before encoding, matching `xrpld`.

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
- Added `types.ErrDuplicateField` and `types.ErrUnexpectedEndMarker` for strict binary `STObject` decoding.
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

- Removed the shared `examples/clients` package. The RPC and WebSocket examples now configure their own clients. The sponsor-signing example is split into `examples/sponsor-signing/rpc` and `examples/sponsor-signing/ws`. The `examples/queries/account-tx` example now funds a new account so that its history query has a transaction to return. The `examples/queries/vault-info` example now funds a new account and creates the vault that it queries.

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
- Added `UnmarshalJSON` decoding for `types.CurrencyAmount` fields on `AMM` (`LPTokenBalance`) and `AuctionSlot` (`Price`), and aligned `Check`, `Escrow`, `NFTokenOffer`, and `Offer` on consistent top-level `null` and field-prefixed error handling.
- Fixed `FlatLedgerObject.EntryType` to return `""` instead of panicking when `LedgerEntryType` is absent or not a string.

#### xrpl/queries

- Removed `omitempty` from `Validated` on `account.ChannelsResponse`, `account.ObjectsResponse`, `amm.InfoResponse`, `clio.AccountSponsoringResponse`, `clio.NFTHistoryResponse`, `path.DepositAuthorizedResponse`, and `vault.Response` so `validated: false` survives JSON round trips.

#### xrpl/queries/account

- Fixed v1 `account_tx` response decoding to accept binary string `"meta"` payloads into `MetaBlob` without failing JSON unmarshaling, marked optional v2 `Transaction` fields with `omitempty`/`omitzero` so binary-mode entries omit empty JSON fields, and cleared stale fields when decoding into a reused v2 `Transaction`.
- Fixed v1 `account_info` `AccountData` decoding through RPC and WebSocket `GetResult` so embedded `AccountRoot` fields are preserved alongside `signer_lists`, preserved empty requested `signer_lists: []` (`omitzero`), and marked `NoRippleCheckResponse.Transactions` (v1 & v2) with `omitzero` so unrequested lists are omitted while empty `[]` is preserved.

#### xrpl/queries/amm

- Generated `Info.UnmarshalJSON` via `currencyamountgen`, aligning `Info` on atomic receiver replacement, top-level `null` handling, and `Info.Amount:` / `Info.Amount2:` error prefixes.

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
- Added `UnmarshalJSON` decoding for `types.CurrencyAmount` fields on `AMMBid`, `AMMCreate`, `AMMDeposit`, `AMMWithdraw`, `CheckCash`, `CheckCreate`, `LoanBrokerCoverClawback`, `LoanBrokerCoverDeposit`, `LoanBrokerCoverWithdraw`, `LoanPay`, `NFTokenAcceptOffer`, `NFTokenCreateOffer`, `NFTokenMint`, `OfferCreate`, `Payment`, `TrustSet`, `VaultClawback`, `VaultDeposit`, and `VaultWithdraw`, and aligned `Clawback` and `EscrowCreate` on the same top-level `null` and field-prefixed error handling. As with Go `json.Unmarshaler` implementations in general, decoding a JSON object replaces the whole receiver on success (rather than merging omitted fields), does not inherit `json.Decoder.DisallowUnknownFields`, and promotes `UnmarshalJSON` if embedded anonymously in a wrapper struct.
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
