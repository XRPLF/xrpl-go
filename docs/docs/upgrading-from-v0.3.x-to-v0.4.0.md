# Upgrade from v0.3.x to v0.4.0

This guide covers the source and behavior changes that are most likely to affect applications that upgrade from `v0.3.x` to `v0.4.0`. See the [changelog](https://github.com/XRPLF/xrpl-go/blob/main/CHANGELOG.md) for the complete list.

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

If your application also uses a library that still imports `github.com/Peersyst/xrpl-go`, Go builds both modules. Their types are distinct, so you cannot pass a value from one module to a function of the other. Upgrade that library, or keep your own code on the old path until it moves.

## Review runtime behavior

### Wallet constructors and signing signatures

- **`wallet.FromMnemonic` signature and return value**: `FromMnemonic` now accepts `(mnemonic string, opts *MnemonicOptions)` and returns `(Wallet, error)` by value, matching `New`, `FromSeed`, `FromSecret`, `FromEntropy`, `FromSecretNumbers`, and `FromSecretNumberBlocks`. `FromMnemonicLegacy` also returns `(Wallet, error)`. Pass `nil` as the second argument for the default BIP32 path (`m/44'/144'/0'/0/0`), and pass `&w` to functions or structs that expect `*wallet.Wallet` (such as `FundWallet` or `SubmitOptions.Wallet`).
- **`Wallet.Sign` and `Wallet.Multisign` parameter type**: both methods now take `transaction.FlatTransaction` (matching `Wallet.MultisignAs` and `SignAsSponsor`). Callers passing a `map[string]any` or `transaction.FlatTransaction` directly do not need changes; update any custom interface or function type that explicitly referenced `func(map[string]any) (string, string, error)`.
- **Strict `MasterAddress` validation**: `FromSeed`, `FromEntropy`, `FromMnemonic`, `FromSecretNumbers`, and `FromSecretNumberBlocks` now validate `MasterAddress` with `addresscodec.DecodeAddress`. Invalid addresses return `wallet.ErrInvalidMasterAddress` (wrapping `addresscodec.ErrInvalidAddressFormat`), tagged X-addresses return `wallet.ErrAddressHasTag`, and `ACCOUNT_ZERO` returns `wallet.ErrMasterAddressZero` (wrapping `wallet.ErrInvalidMasterAddress` and `transaction.ErrZeroAccountID`).

### Wallet mnemonics

If your original mnemonic has one space between each word and no surrounding whitespace, and any of those spaces are non-ASCII spaces that Unicode NFKD maps to ASCII spaces, such as non-breaking spaces, `wallet.FromMnemonic` now derives the address of the same words separated by single ASCII spaces, not the original address. It returns no error. Compare the derived address with your funded address before you use the wallet.

`FromMnemonic` now applies NFKD normalization before validation and derivation, like xrpl.js. Released versions `v0.1.0` through `v0.3.1` validated the words but derived the wallet from the original string. A newline, tab, repeated space, or leading or trailing space now returns an error. A mnemonic with single ASCII spaces between words and no leading or trailing whitespace is not affected by this change.

To check whether you are affected, compare your funded address with the address derived by the new version from your cleaned mnemonic:

```go
cleaned := strings.Join(strings.Fields(originalMnemonic), " ")
cleanedWallet, err := wallet.FromMnemonic(cleaned, nil)
if err != nil {
	return err
}
fmt.Println("Cleaned-mnemonic address:", cleanedWallet.ClassicAddress)
```

Import `fmt`, `strings`, and `github.com/XRPLF/xrpl-go/xrpl/wallet` for this example. If the addresses differ, the cleaned-mnemonic wallet does not control the funded address by default. Keep the exact original string, including all whitespace. Never share the mnemonic or private keys.

If funds are on the old address, use `wallet.FromMnemonicLegacy` with the exact original string. It derives the wallet with the `FromMnemonic` behavior of `v0.1.13` through `v0.3.1`, so you can sign the migration transactions in the same program:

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
