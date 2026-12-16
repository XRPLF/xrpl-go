# Upgrade from v0.3.x to v0.4.0

Use **Go 1.26.12 or later**. This guide covers applications moving from `v0.3.x` to `v0.4.0`. See the [core changes](/changelog/unreleased/core) and [confidential changes](/changelog/unreleased/confidential) for the full list.

**If you recover a wallet from a mnemonic, check its address before signing.** The same words can derive a different account. See [Wallet mnemonics](#wallet-mnemonics).

The release commands below require the `v0.4.0` and, for confidential helpers, `confidential/v0.2.0` tags. Before publication, use the [core development version](/docs/installation#add-the-sdk) or the [two-module workspace](/docs/confidential/installation#development-workspace).

## Update the module path

The module path changed from `github.com/Peersyst/xrpl-go` to `github.com/XRPLF/xrpl-go`, and the confidential module moved to `github.com/XRPLF/xrpl-go/confidential`. Go treats the new path as a different module, so `go get -u` does not move you to it. Versions up to `v0.3.1` remain available at the old path.

From your module's root directory, replace the old import path in your Go files, then fetch the new module and let `go mod tidy` remove the old requirement from `go.mod`:

```bash
grep -rl --exclude-dir=.git --exclude-dir=vendor --include='*.go' 'github.com/Peersyst/xrpl-go' . |
  while IFS= read -r f; do
    sed -i.bak 's#github.com/Peersyst/xrpl-go#github.com/XRPLF/xrpl-go#g' "$f" && rm -f -- "$f.bak"
  done
go get github.com/XRPLF/xrpl-go@v0.4.0
# If you also use confidential helpers:
# go get github.com/XRPLF/xrpl-go/confidential@v0.2.0
go mod tidy
```

If your application also uses a library that still imports `github.com/Peersyst/xrpl-go`, Go builds both modules. Their types are distinct, so you cannot pass a value from one module to a function of the other. Upgrade that library, or keep your own code on the old path until it moves. Because both modules share a single resolved version of `github.com/bsv-blockchain/go-sdk` (`v1.7.12`), calling `wallet.FromMnemonic` from `github.com/Peersyst/xrpl-go` in the same binary also uses the new NFKD and 32-byte BIP32 derivation. Do not use the old import in the same build to check legacy addresses; compare against the funded address independently and use `wallet.FromMnemonicLegacy` to recover.

## Update source code

Use keyed fields in struct literals. Several transaction, ledger, query, codec and WebSocket types gained fields. A positional literal can now fail to compile or initialize the wrong field.

### Amounts and transaction fields

| v0.3.x usage | Change for v0.4.0 |
| --- | --- |
| `amount.IsZero()` on a `types.CurrencyAmount` | Call `IsZeroAmount()`. Update custom implementations too. The new name keeps the numeric test separate from Go's `omitzero` handling. |
| `TrustSet.QualityIn` or `QualityOut` as `uint32` | Supply a pointer such as `new(uint32(100))`. Leave it nil for no change. Use `new(uint32(0))` to clear the quality. |
| `AMMClawback.Asset2` as a currency amount | Supply a required `ledger.Asset`, for example `ledger.Asset{Currency: "XRP"}`. `Asset` remains a `types.IssuedCurrency`. |
| `PathStep` with three positional fields | Use keyed fields. `MPTIssuanceID` now identifies an [MPT hop](/docs/xrpl/mpt#use-an-mpt-in-a-payment-path). |
| `LoanBrokerSet` with positional fields | Use keyed fields. The optional `DomainID` is a `*string`. On creation it requires a private broker. |

### Ledger entry types

Several ledger entry models changed to match the xrpld wire format:

- `NFToken` moved from `xrpl/transaction/types` to `xrpl/ledger-entry-types`, `NFTokenPage.NFTokens` changed from `[]types.NFToken` to `[]ledger.NFTokenWrapper` to match xrpld's `[{"NFToken": {"NFTokenID": ..., "URI": ...}}]` encoding, and `ledger.NFToken.NFTokenURI` now omits empty values.
- `FeeSettings.ReferenceFeeUnits`, `FeeSettings.ReserveBase`, and `FeeSettings.ReserveIncrement` changed from `uint32` to `*uint32` with `omitempty` so absent post-`XRPFees` fields are distinct from explicit `0`.
- `Loan.OverpaymentFee` changed from `*types.XRPLNumber` to `*uint32`, matching xrpld's `UInt32` JSON number encoding and `LoanSet.OverpaymentFee`.
- `PermissionedDomain.Fee` was removed because `Fee` is a transaction-only field not present on the ledger entry.
- `AMM.LedgerEntryType` changed from `string` to `ledger.EntryType`, matching all other ledger entry structs. Untyped string literals still compile; convert typed `string` variables with `ledger.EntryType(...)`.
- `DepositPreauthObj` now includes the slice-backed `AuthorizeCredentials` field (`types.AuthorizeCredentialList`), so `DepositPreauthObj` is no longer comparable in Go. Direct `==` comparisons fail to compile, and `any(a) == any(b)` panics at runtime.
- Required fields `AccountRoot.Balance`, `AMM.LedgerEntryType`, `Check.DestinationNode`, `NFTokenOffer.OwnerNode`, and `NFTokenOffer.NFTokenOfferNode` no longer carry `omitempty`, so marshaling zero-value structs now emits them (for example `"Balance":"0"`).

Update references as follows:

```go
// Before
page := ledger.NFTokenPage{
	NFTokens: []types.NFToken{
		{NFTokenID: id, NFTokenURI: uri},
	},
}
firstID := page.NFTokens[0].NFTokenID

legacyFees := ledger.FeeSettings{
	BaseFee:           "000000000000000A",
	ReferenceFeeUnits: 10,
	ReserveBase:       20000000,
	ReserveIncrement:  5000000,
}

fee := types.XRPLNumber("300")
loan := ledger.Loan{OverpaymentFee: &fee}

equal := preauthA == preauthB

// After
page := ledger.NFTokenPage{
	NFTokens: []ledger.NFTokenWrapper{
		{NFToken: ledger.NFToken{NFTokenID: id, NFTokenURI: uri}},
	},
}
firstID := page.NFTokens[0].NFToken.NFTokenID

legacyFees := ledger.FeeSettings{
	BaseFee:           "000000000000000A",
	ReferenceFeeUnits: new(uint32(10)),
	ReserveBase:       new(uint32(20000000)),
	ReserveIncrement:  new(uint32(5000000)),
}

fee := uint32(300)
loan := ledger.Loan{OverpaymentFee: &fee}

equal := reflect.DeepEqual(preauthA, preauthB)
```

### Binary codec definitions

`definitions.Definitions.Fields` changed from the unexported `fieldInstanceMap` type to `map[string]*definitions.FieldInstance`, and the `github.com/ugorji/go/codec` dependency was removed. As a result, `&defs.Fields` no longer implements `codec.Selfer` (`CodecEncodeSelf`/`CodecDecodeSelf`). Decode full definitions JSON documents with `definitions.LoadDefinitions(jsonBytes)` and pass the result to `binarycodec.NewCodec(defs)` instead.

Treat loaded definitions as read-only. Reverse lookups for transaction and ledger entry types use indexes built at load time. Load a fresh document for a different set of definitions.

If you implement `binary-codec/types.SerializedType`, update the decoder method to `ToJSON(parser interfaces.BinaryParser, ctx types.DecodeContext) (any, error)`. For fixed-width values and root objects, pass `types.DecodeContext{}`. For a variable-length field, pass `Length: &n`. A pointer to zero describes an empty value. A nil pointer means no prefix was read. `Vector256` returns `ErrNoLengthPrefix` in that case, while `Currency` always reads 20 bytes. Use `FieldName` for field-specific `UInt64` output. See the [binary codec guide](/docs/binary-codec).

### RPC queries

Several request and response models under `xrpl/queries` changed to match `xrpld` and Clio wire formats and preserve absent vs. zero values:

- **Optional scalar pointers**: `oracle.GetAggregatePriceRequest.TimeThreshold` (renamed from `TrimThreshold`), `clio.NFTsByIssuerRequest.NftTaxon`, `clio.NFTsByIssuerResponse.NFTokenTaxon`, `server.FeatureResponse.Majority`, and `server/types.State.ValidatorListExpires` are now `*uint32`. `account.InfoResponse.QueueData` (v1 & v2) is now `*accounttypes.QueueData`, with `*bool` `AuthChangeQueued` and `*types.XRPCurrencyAmount` `MaxSpendDropsTotal`. `ledger.Response.Validated` (v1 & v2) and `path.BookOffersResponse.Validated` (v1 & v2) are now `*bool`.
- **Ledger response shape**: `ledger.Response.Ledger` (v1 & v2) is now `*ledgertypes.BaseLedger`. When a query omits a ledger selector, `xrpld` returns `Closed` and `Open` (`*ledgertypes.LedgerSnapshot`) instead of `Ledger`.
- **Expanded transaction metadata**: `account.Transaction.Meta` (v1 & v2), `clio.NFTHistoryTransactions.Meta` (v1 & v2), `transactions/v1.EntryResponse.Metadata`, and stream `Meta` fields (`subscription/types.TransactionStream`, `v1/types.TransactionStream`, `v1/types.OrderBookStream`) now use `transaction.TxMetadataBuilder` (and v2 `transactions.EntryResponse.Metadata` was replaced by `Meta`). Call `.AsTxObjMeta()` where a `transaction.TxObjMeta` or `transaction.TxMeta` is required.
- **Unexpanded ledger and queue fields**: `ledger/types.BaseLedger.AccountState` (v1 & v2) changed from `[]ledgerentry.FlatLedgerObject` to `[]any` so string entry IDs decode when `expand` is false; v1 `ledger/v1/types.QueueData.Tx` changed to `any` and v2 `ledger/types.QueueData.Tx` was removed in favor of item-level `Hash`, `TxJSON`, and `TxBlob`.
- **Book selectors, offers, and credentials**: `path/types.BookOfferCurrency` was removed; `path.BookOffersRequest`, `subscription/types.OrderBook`, and `subscription.UnsubscribeOrderBook` (v1 & v2) now use `ledgerentry.Asset` (`xrpl/ledger-entry-types`) for `TakerGets`/`TakerPays`, and `subscription.Response.Offers` (v1 & v2) changed from `[]ledgerentry.Offer` to `[]pathtypes.BookOffer` with typed `types.CurrencyAmount` fields. `path.DepositAuthorizedRequest.Credentials` and `DepositAuthorizedResponse.Credentials` (v1 & v2) use `types.CredentialIDs`.
- **Server feature and path-find responses**: `server.FeatureResponse` is now a struct (`Features`, `Majority *uint32`, `LedgerHash`, `LedgerIndex`, `Validated *bool`) instead of `map[string]types.FeatureStatus`. `path.FindResponse.Status` (v1 & v2) changed from `bool` to `string` (`"success"`).
- **Removed redundant `MarshalJSON` methods**: `amm.InfoRequest`, `ledger.EntryRequest`, `server.DefinitionsRequest`, and `transactions.SimulateRequest` no longer implement `json.Marshaler`; use `json.Marshal(req)` directly.
- **`rpc.APIVersionRequest` / `rpc.XRPLRequest` no longer require `SetAPIVersion(int)`**: `rpc.Client` injects `api_version` during serialization without mutating the request, matching `websocket/interfaces.Request`. Concrete requests embedding `common.BaseRequest` keep `SetAPIVersion`, while code calling `SetAPIVersion` through `rpc.APIVersionRequest` or `rpc.XRPLRequest` interface values should remove those calls.
- **Stateless `Validate()` rules**: `account.TransactionsRequest`, `clio.NFTHistoryRequest`, `clio.NFTsByIssuerRequest`, `oracle.GetAggregatePriceRequest`, `path.BookOffersRequest`, `path.DepositAuthorizedRequest`, `subscription.Request`, `subscription.UnsubscribeRequest`, and `transactions.TxRequest` now reject malformed selectors, invalid range bounds, invalid book pairs, invalid CTIDs/hashes, and out-of-range parameters before sending requests.

### JSON responses and type switches

- In `account_tx`, `nft_history` and `tx`, numbers in dynamic maps can be `json.Number`. WebSocket transaction streams still decode numbers as `float64`. Replace `tx["Sequence"].(float64)` with `seq, ok := typecheck.ToUint32(tx["Sequence"])` from `pkg/typecheck` and check `ok`.
- In Clio v2 NFT history, read `TxJSON` instead of `Tx`. The v1 and v2 history bounds are now `int` so you can use `-1`. `NFTokenSequence` uses the JSON key `nft_serial`. For v1 `tx`, the CTID key is `ctid`. JSON transaction fields are at the response root. Binary `tx` and `meta` fields are strings.
- In v2 `ledger_data`, `LedgerIndex` is a `common.LedgerIndex`. Inspect `State.LedgerObject` for JSON and `State.Data` for binary. See [ledger response shapes](/docs/xrpl/ledger-entry-types).
- In `path_find`, set `FindCreateRequest.Paths` to `[][]transaction.PathStep`, one slice per path. Book offers use `types.CurrencyAmount` for amounts, including the funded amounts.
- Remove duplicate type-switch cases for aliases. `RippleAlternative` aliases `Alternative`, v2 `OrderBookStream` aliases `TransactionStream`, v1 ledger `State` aliases v2 `State`, and both clients' warning types alias `common.ResponseWarning`.
- `websocket.ClientResponse` now implements `json.Unmarshaler`. If a wrapper embeds it anonymously, the promoted method can skip the wrapper's other fields. Define `type Fields websocket.ClientResponse` and embed `Fields` to keep standard struct decoding. A type alias would keep the method.

### Query examples

The examples assume `issuer` is a string. Import `ledgerentry` from `xrpl/ledger-entry-types`, `ledger` from `xrpl/queries/ledger` and `types` from `xrpl/transaction/types`. The old book currency accepted a string. The new asset takes a `types.Address`.

```go
// Before
aggReq := &oracle.GetAggregatePriceRequest{
	BaseAsset:     "XRP",
	QuoteAsset:    "USD",
	Oracles:       []oracletypes.Oracle{{Account: oracleAddr, OracleDocumentID: uint32(1)}},
	TrimThreshold: 60,
}

ledgerResp, err := client.GetLedger(&ledger.Request{LedgerIndex: common.Validated})
if err != nil {
	return err
}
if ledgerResp.Validated {
	fmt.Println(ledgerResp.Ledger.LedgerHash)
}

var meta transaction.TxMeta = accountTxEntry.Meta

featureResp := server.FeatureResponse{}
status := featureResp[amendmentID]

bookReq := &path.BookOffersRequest{
	TakerGets: pathtypes.BookOfferCurrency{Currency: "XRP"},
	TakerPays: pathtypes.BookOfferCurrency{Currency: "USD", Issuer: issuer},
}

// After
aggReq := &oracle.GetAggregatePriceRequest{
	BaseAsset:     "XRP",
	QuoteAsset:    "USD",
	Oracles:       []oracletypes.Oracle{{Account: oracleAddr, OracleDocumentID: uint32(1)}},
	TimeThreshold: new(uint32(60)), // nil omits this field. new(uint32(0)) sends zero.
}

ledgerResp, err := client.GetLedger(&ledger.Request{LedgerIndex: common.Validated})
if err != nil {
	return err
}
if ledgerResp.Validated != nil && *ledgerResp.Validated && ledgerResp.Ledger != nil {
	fmt.Println(ledgerResp.Ledger.LedgerHash)
}

var meta transaction.TxMeta = accountTxEntry.Meta.AsTxObjMeta()
if accountTxEntry.Meta.NFTokenID != nil {
	fmt.Println(*accountTxEntry.Meta.NFTokenID)
}

featureResp := server.FeatureResponse{}
status := featureResp.Features[amendmentID]

bookReq := &path.BookOffersRequest{
	TakerGets: ledgerentry.Asset{Currency: "XRP"},
	TakerPays: ledgerentry.Asset{Currency: "USD", Issuer: types.Address(issuer)},
}
```

## Review runtime behavior

### Balance changes JSON output

The JSON tag on `transaction.Balance.Value` changed from `json:"amount"` to `json:"value"`, matching xrpl.js `getBalanceChanges` output. Update code that marshals or unmarshals `transaction.Balance` JSON directly.

Before:

```json
{"amount": "100", "currency": "USD", "issuer": "r..."}
```

After:

```json
{"value": "100", "currency": "USD", "issuer": "r..."}
```

### Wallet constructors and signing signatures

- **`wallet.FromMnemonic` signature and return value**: `FromMnemonic` now accepts `(mnemonic string, opts *MnemonicOptions)` and returns `(Wallet, error)` by value, matching `New`, `FromSeed`, `FromSecret`, `FromEntropy`, `FromSecretNumbers`, and `FromSecretNumberBlocks`. `FromMnemonicLegacy` also returns `(Wallet, error)`. Pass `nil` as the second argument for the default BIP32 path (`m/44'/144'/0'/0/0`), and pass `&w` to functions or structs that expect `*wallet.Wallet` (such as `FundWallet` or `SubmitOptions.Wallet`).
- **`Wallet.Sign` and `Wallet.Multisign` parameter type**: both methods now take `transaction.FlatTransaction` (matching `Wallet.MultisignAs` and `SignAsSponsor`). Callers passing a `map[string]any` or `transaction.FlatTransaction` directly do not need changes; update any custom interface or function type that explicitly referenced `func(map[string]any) (string, string, error)`.
- **Strict `MasterAddress` validation**: `FromSeed`, `FromEntropy`, `FromMnemonic`, `FromSecretNumbers`, and `FromSecretNumberBlocks` now validate `MasterAddress` with `addresscodec.DecodeAddress`. Invalid addresses return `wallet.ErrInvalidMasterAddress` (wrapping `addresscodec.ErrInvalidAddressFormat`), tagged X-addresses return `wallet.ErrInvalidMasterAddress` wrapping `wallet.ErrAddressHasTag`, and `ACCOUNT_ZERO` returns `wallet.ErrMasterAddressZero` (wrapping `wallet.ErrInvalidMasterAddress` and `transaction.ErrZeroAccountID`).

### Batch RawTransactions

`RawTransaction` moved from `xrpl/transaction/types` to `xrpl/transaction`, and `Batch.RawTransactions` changed from `[]types.RawTransaction` to `[]transaction.RawTransaction`. Its `RawTransaction` field now holds a `transaction.FlattenableTx` instead of `map[string]any`.

Replace `types.RawTransaction` with `transaction.RawTransaction` and pass concrete transaction pointers directly instead of calling `.Flatten()`. Concrete inner structs must set `BaseTx.TransactionType` to match their type (for example `transaction.PaymentTx`):

```go
payment1 := &transaction.Payment{
	BaseTx: transaction.BaseTx{
		Account:         sender,
		TransactionType: transaction.PaymentTx,
		Flags:           types.TfInnerBatchTxn,
	},
	Amount:      types.XRPCurrencyAmount(5000000),
	Destination: receiver,
}

payment2 := *payment1
payment2.Amount = types.XRPCurrencyAmount(2_000_000)

batchTx := &transaction.Batch{
	BaseTx: transaction.BaseTx{
		Account:         sender,
		TransactionType: transaction.BatchTx,
		Flags:           transaction.TfAllOrNothing,
	},
	RawTransactions: []transaction.RawTransaction{
		{RawTransaction: payment1},
		{RawTransaction: &payment2},
	},
}
```

With concrete transaction pointers, `batchTx.Validate()` now runs both the inner Batch envelope and sponsorship rules and each inner transaction's own `Validate()` method, and rejects an omitted or mismatched `BaseTx.TransactionType` with `ErrInvalidTransactionType`. `transaction.FlatTransaction` also implements `FlattenableTx` as an escape hatch for pre-flattened or unmodeled transactions (or callers relying on `Flatten()` to supply `TransactionType`), where `Validate()` checks the inner Batch envelope, a valid non-zero `Account`, a recognized `TransactionType` (name or numeric code in `definitions.json`), and sponsorship rules only. `Batch.Flatten()` builds a new outer map for `Autofill` and submission; `Autofill` replaces `RawTransactions` with deep copies so neither concrete inner structs nor caller-held `FlatTransaction` maps are mutated by `Autofill` (though direct mutations to inner maps on the returned `FlatTransaction` alias caller-held `FlatTransaction` inners). When combining multi-account signatures with `wallet.CombineBatchSigners` after `Autofill` fills inner fields such as `Sequence`, build each `transaction.Batch` fragment from the exact autofilled inner `FlatTransaction` maps (or update the concrete inner structs with the same autofilled values) so the combined blob matches the signed inner payloads.

See [Build a Batch](/docs/xrpl/transaction#build-a-batch) for the full preparation and signing order.

### Wallet mnemonics

Two changes in `v0.4.0` can cause `wallet.FromMnemonic` to derive a different address than `v0.1.13` through `v0.3.1` without returning an error:

1. **Unicode NFKD normalization and whitespace**: `FromMnemonic` now applies NFKD normalization before validation and derivation, like xrpl.js. Released versions `v0.1.0` through `v0.3.1` validated the words but derived the wallet from the original string. If your original mnemonic has one space between each word and no surrounding whitespace, and any of those spaces are non-ASCII spaces that Unicode NFKD maps to ASCII spaces (such as non-breaking spaces), `FromMnemonic` now derives the address of the same words separated by single ASCII spaces instead of the original address. A newline, tab, repeated space, or leading or trailing space now returns an error.
2. **Strict 32-byte BIP32 hardened derivation**: `v0.4.0` upgrades `github.com/bsv-blockchain/go-sdk` to `v1.7.12` so `FromMnemonic` pads intermediate hardened private keys to 32 bytes as required by BIP32 and matching xrpl.js. Versions `v0.1.13` through `v0.3.1` omitted a leading `0x00` byte on an intermediate hardened key; when such a key was followed by another hardened derivation, the next key differed. On the default path (`m/44'/144'/0'/0/0`), the affected intermediate steps are `m/44'` and `m/44'/144'`, so roughly 0.78% of mnemonics derived a non-standard address, even when separated by single ASCII spaces with no surrounding whitespace.

Compare the derived address with your funded address before you use the wallet in `v0.4.0`:

```go
cleaned := strings.Join(strings.Fields(originalMnemonic), " ")
cleanedWallet, err := wallet.FromMnemonic(cleaned, nil)
if err != nil {
	return err
}
fmt.Println("Cleaned-mnemonic address:", cleanedWallet.ClassicAddress)
```

Import `fmt`, `strings`, and `github.com/XRPLF/xrpl-go/xrpl/wallet` for this example. If the addresses differ, the new wallet does not control the funded address by default. Keep the exact original string, including all whitespace. Never share the mnemonic or private keys.

If funds are on the old address (whether from non-canonical whitespace or the pre-`v0.4.0` BIP32 leading-zero derivation bug), use `wallet.FromMnemonicLegacy` with the exact original string. It reproduces the `FromMnemonic` behavior of `v0.1.13` through `v0.3.1` (raw-string PBKDF2 without NFKD normalization and `ChildNonStandard` BIP32 derivation), so you can sign the migration transactions in the same program:

```go
original, err := os.ReadFile("mnemonic.txt") // exact original bytes, including any final newline
if err != nil {
	return err
}
oldWallet, err := wallet.FromMnemonicLegacy(string(original))
if err != nil {
	return err
}
fmt.Println("Old address:", oldWallet.ClassicAddress)
```

Also import `os` for this example.

Confirm the old address matches the funded address. Then use `oldWallet` to send the funds to the cleaned-mnemonic address with a `Payment`, or close the old account with `AccountDelete` if its ledger requirements permit. Alternatively, use `SetRegularKey` signed by `oldWallet` to authorize the cleaned-mnemonic wallet as the old account's regular key. Check the transaction result before discarding any recovery material. Test the process with non-production funds first. Keep the mnemonic and any private key private.

`FromMnemonicLegacy` is deprecated and exists only for this migration. It is available in all `v0.4.x` releases and can be removed in `v0.5.0` or any later release, so complete the migration before you upgrade to `v0.5.0`.

#### Wallets created with v0.1.0 through v0.1.12

For a small share of mnemonics, `v0.1.0` through `v0.1.12` derive a different address than later versions, even without whitespace. `FromMnemonicLegacy` reproduces `v0.1.13` through `v0.3.1` only. If its address does not match the funded address and the wallet was created with `v0.1.12` or earlier, recover it in a separate program pinned to `v0.1.12`:

```sh
mkdir mnemonic-recovery && cd mnemonic-recovery
go mod init mnemonic-recovery
go get github.com/Peersyst/xrpl-go/xrpl/wallet@v0.1.12
```

`v0.1.12` is published only at the previous module path, so this program imports `github.com/Peersyst/xrpl-go/xrpl/wallet`.

In that program, call `wallet.FromMnemonic(string(original))` with the same exact original string, confirm the address, and sign the same migration transactions.

### Strict binary codec encoding and decoding

`binary-codec` now matches `xrpld` more strictly during encoding and decoding:

- **Unknown `STObject` fields rejected at every depth**: `binarycodec.Encode`, `EncodeBytes`, `EncodeForSigning`, `EncodeForSigningBytes`, `EncodeForSigningCounterparty`, `EncodeForSigningSponsor`, `EncodeForMultisigning`, `EncodeForMultisigningCounterparty`, `EncodeForMultisigningSponsor`, `types.STObject.FromJSON`, and wallet signing (`Wallet.Sign` and `Wallet.Multisign`) now return an error for any unknown field inside `STObject` and `STArray` containers at every nesting depth instead of silently dropping unknown top-level fields. This includes typos (such as `accout`), `DeliverMax` on non-`Payment` transactions, and RPC response envelope fields (such as `date`, `ledger_index`, `inLedger`, `validated`, `meta`, `metaData`, `ctid`, or `owner_funds`). Remove RPC wrapper fields before passing a transaction map to `binary-codec` or `Wallet.Sign` (or use `xrpl/hash` helpers such as `hash.SignTx`, `hash.TxSigning`, and `hash.TxTree`, which strip known RPC response fields on a private copy).
- **Stricter issued currency codes**: `types.EncodeIssuedCurrencyCode`, `types.Currency.FromJSON`, and `PathSet` now accept only 3-character standard ASCII codes or 40-character hexadecimal codes. Legacy 42-character `0x`-prefixed currency codes and the all-zero 40-character XRP hex code (`0000000000000000000000000000000000000000`) in issued-currency positions now return `*types.InvalidCodeError` (wrapping `types.ErrInvalidCurrency`). Strip any leading `0x` prefix before encoding.
- **Stricter binary decoding**: `binarycodec.Decode`, `DecodeBytes`, and `types.STObject.ToJSON` now reject duplicate fields within an object (`types.ErrDuplicateField`) and unexpected top-level `ObjectEndMarker` or `ArrayEndMarker` bytes (`types.ErrUnexpectedEndMarker`).

For `TransactionType` and `LedgerEntryType` use a recognized name or numeric code from the corresponding definitions table. A name from the other table, an unknown code or a negative sentinel fails encoding. A cleared 16-byte `Hash128` such as `EmailHash` now decodes to `""`.

### Offline re-signing

`Wallet.Sign` and `Wallet.Multisign` now reject transactions that already carry a non-empty `TxnSignature` or a non-nil `Signers` value (including a non-nil empty slice such as `[]any{}`), returning `wallet.ErrTransactionAlreadySigned` to match xrpl.js. Empty or nil `TxnSignature` and nil `Signers` (including typed nil slices) are stripped on the signing copy.

To change the fee before submitting, start from the unsigned map. If you only have the locally signed `previousBlob`, decode it first. An RPC response such as `TxJSON` can include fields such as `ledger_index` that the codec rejects. Check [the original transaction's status](/docs/xrpl/submission#look-up-a-transaction) if it might already have been submitted.

For an ordinary payment, import `binarycodec` from `github.com/XRPLF/xrpl-go/binary-codec` and supply `newFee` as a string in drops.

```go
tx, err := binarycodec.Decode(previousBlob)
if err != nil {
	return err
}
delete(tx, "TxnSignature")
delete(tx, "Signers")
tx["Fee"] = newFee
blob, hash, err := w.Sign(tx)
if err != nil {
	return err
}
```

Regenerate any other signatures that depend on the changed fields. For example, a standalone loan needs a new counterparty signature.

### Transaction validation errors

`ErrInvalidAccount` is now returned only for `BaseTx.Account`. Update any `errors.Is(err, ErrInvalidAccount)` check for these fields to match the field-specific sentinel instead:

| Transaction field | New error |
| --- | --- |
| `LoanSet.Counterparty` | `ErrLoanSetCounterpartyInvalid` |
| `MPTokenAuthorize.Holder`, `MPTokenIssuanceSet.Holder` | `ErrInvalidHolder` |
| `AMMBid.AuthAccounts[].AuthAccount.Account` | `ErrAMMInvalidAuthAccount` |
| `SignerListSet.SignerEntries[].SignerEntry.Account` | `ErrInvalidSignerAccount` |

Additional changes to check before signing are listed below.

| Input | Current validation |
| --- | --- |
| `OracleSet` | Use Unix seconds for `LastUpdateTime`, at least `946684800`. Replace `errors.As` checks for the removed `ErrOracleProviderLength` with `errors.Is(err, transaction.ErrOracleProviderInvalid)`. |
| `AccountSet.Domain` and `DIDSet` data fields | Supply even-length hex for at most 256 bytes. A nonempty `EmailHash` needs 32 hex characters. A nonempty `MessageKey` needs a 33-byte hex public key. |
| Credential lists | Use even-length credential hex and valid, nonzero issuers without tags. `DepositPreauth` accepts up to 8 entries, `PermissionedDomainSet` up to 10. |
| Permissioned domains | Use a nonzero 64-character hexadecimal `DomainID` to update or delete a domain. |
| AMM liquidity | Use positive issued amounts for supplied LP tokens. `AMMDeposit.TradingFee` cannot exceed 1000 and a nonzero fee requires `TfTwoAssetIfEmpty`. |
| MPT amounts | `IsMPTCurrency` requires a 48-character hexadecimal issuance ID. It accepts a value or a non-nil pointer. |
| Flat transaction types | `TxType()` resolves a recognized name or numeric code and returns `""` otherwise. `RequireTransactionType()` and autofill reject unknown types with `ErrTransactionTypeMissing`. |

### Batch transactions

`rpc.ErrLastLedgerSequenceFieldMustBeAbsent` and `websocket.ErrLastLedgerSequenceFieldMustBeAbsent` have been removed because inner `Batch` transactions may now carry `LastLedgerSequence`, matching `xrpld`. Remove any `errors.Is` checks against those sentinels; callers checking for an invalid inner `LastLedgerSequence` (any value that is not a whole numeric value in the `uint32` range) should match `errors.Is(err, types.ErrBatchInnerTransactionInvalid)` (client autofill wraps it with the `RawTransactions[i]` index, and the same sentinel covers other invalid inner fields). Client `Autofill` and unsigned `SubmitTx` also enforce the stateless `Batch` inner rules before making network requests: 2 to 8 inner transactions, a recognized non-`Batch` inner `TransactionType`, `TfInnerBatchTxn`, valid inner `Fee` (absent or `"0"`), and inner `Payment` `DeliverMax` normalization.

`wallet.SignMultiBatch` now matches `xrpld` by rejecting the outer `Batch` `Account` in every inner role (`Account`, `Delegate`, `Counterparty`, and `Sponsor`) with `wallet.ErrBatchOuterAccountSigner` (which wraps `wallet.ErrBatchAccountNotFound`). Do not call `SignMultiBatch` for the submitting outer account; sign the outer `Batch` transaction directly after combining the other `BatchSigners`. `SignMultiBatch` also rejects nil transactions, self-multisigned `BatchSigner` entries (`wallet.ErrBatchMultisignSelf`), missing `TfInnerBatchTxn` flags, invalid inner sponsor fields, and tagged or zero-account `BatchAccount`/`MultisignAccount` values.

Pseudo-transactions (`EnableAmendment`, `SetFee`, `UNLModify`, by name or numeric code) inside `Batch.RawTransactions` now return `types.ErrBatchPseudoTransaction` (wrapping `types.ErrBatchInnerTransactionInvalid`) during `Batch.Validate` and `RawTransaction.Validate`, before account, transaction-type, and sponsorship checks. In v0.3.1, an unsponsored pseudo-transaction could pass validation. For a sponsored pseudo-transaction identified by name, `Batch.Validate` returned `ErrPseudoTransactionSponsorship`. Match `types.ErrBatchPseudoTransaction` instead.

### Pseudo-transaction submission guard

Both `xrpl/rpc` and `xrpl/websocket` now reject consensus-generated pseudo-transactions (`EnableAmendment`, `SetFee`, `UNLModify`, by name or numeric code `100`/`101`/`102`, including inside `Batch` inner transactions) locally with `ErrPseudoTransactionNotSubmittable` across `SubmitTx`, `SubmitTxAndWait`, `SubmitTxBlob`, `SubmitTxBlobAndWait`, `SubmitMultisigned`, `Autofill`, and `AutofillMultisigned`. Binary decoding and hashing of historical pseudo-transactions are unaffected.

### UInt8 string encoding

Field-aware `UInt8` encoding now resolves string enum values only for `TransactionResult` (against `TRANSACTION_RESULTS`). Passing a string to any other `UInt8` field (such as `TickSize` or `UNLModifyDisabling`) now returns an error wrapping `binary-codec/types.ErrInvalidUInt8Type`. Pass numeric values for non-enum `UInt8` fields.

### Lending, Vault, and `STNumber` runtime behavior

See [Sign a loan agreement](/docs/xrpl/transaction#sign-a-loan-agreement) for the first-party and counterparty signing order.

- **Uniform non-nil pointer semantics in `Flatten()` and `Validate()`**: `LoanSet`, `LoanBrokerSet`, `VaultCreate`, and `VaultSet` now follow one rule for optional string, number, and data pointers (`nil` omits the field; any non-nil pointer, including `""` and explicit `0`, is emitted by `Flatten()` and validated by `Validate()`, matching `json.Marshal` and `xrpld`). Leave pointer fields `nil` when you want to omit them, because emitted empty or zero values change the serialized and signed bytes. Explicit `""` is rejected on `LoanSet` fee fields, `LoanBrokerSet.LoanBrokerID`, `LoanBrokerSet.DebtMaximum`, `LoanBrokerSet.DomainID`, `LoanBrokerCoverClawback.LoanBrokerID`, `VaultCreate` (`Data`, `AssetsMaximum`, `MPTokenMetadata`, `DomainID`), and `VaultSet` (`Data`, `AssetsMaximum`, `DomainID`); `LoanSet.Data` still permits explicit `""` and `LoanBrokerSet.Data` still permits `""` to clear metadata on update. `VaultSet.Validate()` also now rejects all-zero `VaultID`, odd-length `Data`, and empty updates (`ErrVaultSetEmptyUpdate`).
- **Standalone `LoanSet` submission guard and `fixCleanup3_5_0` checks**: `rpc` and `websocket` `SubmitTx`, `SubmitTxBlob`, `SubmitTxAndWait`, `SubmitTxBlobAndWait`, and `SubmitMultisigned` now reject a standalone `LoanSet` without a structurally complete `CounterpartySignature` locally with `ErrLoanSetMissingCounterpartySignature` (before network calls, autofill, signing, or encoding) instead of submitting and receiving `temBAD_SIGNER` from xrpld. Multisigned `CounterpartySignature` objects must omit `SigningPubKey` (rejecting `{"SigningPubKey": "", "Signers": [...]}` per `fixCleanup3_5_0`). If your transaction map contains an empty or partial simulation placeholder, delete it (`delete(tx, "CounterpartySignature")`) before calling `wallet.SignLoanSetByCounterparty`. Inner `Batch` `LoanSet` transactions remain exempt from requiring `CounterpartySignature` (and reject forbidden nested signature fields). Under `fixCleanup3_5_0`, `VaultCreate.Validate()` also rejects `AssetsMaximum` values outside the representable range of `Asset`, and `LoanSet.Validate()` rejects `OverpaymentInterestRate + OverpaymentFee >= 100000` when `TfLoanOverpayment` is set (`ErrLoanSetOverpaymentRateSumTooHigh`).
- **Lossless `STNumber` encoding and validation**: `binary-codec/types.Number.FromJSON` and `STNumber` transaction validators (`LoanSet`, `LoanBrokerSet`, `VaultCreate`, `VaultSet`) now enforce `STNumber` grammar, exponent bounds, and lossless wire normalization (rejecting non-canonical strings such as leading zeros, whitespace, `.5`, and `1.`, out-of-range exponents, values that would silently round, and negative `AssetsMaximum`), wrapping the underlying parse error so callers can inspect the cause. Note that lossless literals with extra trailing zeros (such as `"9900000000000000000000"`) still normalize to valid wire bytes in Go even where `xrpld`'s raw JSON parser rejects them.
- **Canonical multisigner list and first-party signing checks**: `CombineLoanSetCounterpartySigners` and `CombineLoanSetCounterpartySignersBlob` now require a structurally complete first-party signature (`ErrBrokerMustSignFirst`, matching `xrpl.js` and `xrpl-py` because top-level `SigningPubKey` is a signing field that would invalidate `CounterpartySignature` if filled later). `CombineLoanSetCounterpartySigners`, `SubmitTx`, `SubmitTxBlob`, and `SubmitMultisigned` also enforce xrpld's signer list rules (1 to 32 unique, non-zero classic accounts in strict ascending decoded `AccountID` byte order, with no conflicting `TxnSignature`, no `SigningPubKey` alongside `Signers` in `CounterpartySignature`, and no unexpected fields).

## XChainBridge removal

`xrpld` removed the `XChainBridge` amendment in `XRPLF/rippled#8255`, and it was never enabled on Mainnet or Testnet. `v0.4.0` removes all `XChainBridge` support across `binary-codec`, `xrpl/transaction`, `xrpl/transaction/types`, `xrpl/ledger-entry-types`, and `xrpl/queries/ledger`.

- Remove any application code that constructs or decodes XChain transactions (`XChainCreateBridge`, `XChainModifyBridge`, `XChainCreateClaimID`, `XChainCommit`, `XChainClaim`, `XChainAccountCreateCommit`, `XChainAddClaimAttestation`, `XChainAddAccountCreateAttestation`), XChain ledger entries (`Bridge`, `XChainOwnedClaimID`, `XChainOwnedCreateAccountClaimID`), `ledger_entry` XChain selectors, or `binary-codec/types.XChainBridge`.
- Encoding or decoding XChain transactions or ledger entries with `binary-codec` now returns an error (including historical `tx_blob` and `meta_blob` responses from networks that previously enabled `XChainBridge`). The `tecXCHAIN_*` and `temXCHAIN_*` result codes remain in `definitions.json` because `xrpld` keeps result code values stable.
- `binary-codec/types.UInt16.FromJSON` now accepts numeric values in `[0, 65535]` only. Callers that previously passed transaction or ledger entry type names directly to `UInt16.FromJSON` should use `definitions.Get().ResolveTransactionType`, `definitions.Get().ResolveLedgerEntryType`, or `binarycodec.Encode` instead.
- Private networks that enabled `XChainBridge` on `xrpld 3.5.0` or older should stay on `github.com/Peersyst/xrpl-go@v0.3.1`.
