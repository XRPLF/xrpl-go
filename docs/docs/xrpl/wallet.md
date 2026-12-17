# Wallets and signing

Use `xrpl/wallet` to create or recover signing keys and sign transactions locally. Creating a wallet creates keys and an address. It does **not** create or fund an account on the ledger.

[Go API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/wallet) · [XRPL cryptographic keys](https://xrpl.org/docs/concepts/accounts/cryptographic-keys)

## Create or recover a wallet

| Source | Constructor |
| --- | --- |
| Fresh random keys | `wallet.New(crypto.ED25519())` or `wallet.New(crypto.SECP256K1())` |
| Existing family seed | `wallet.FromSeed(seed, "")` |
| Existing family seed, short form | `wallet.FromSecret(seed)` |
| Raw 16-byte entropy | `wallet.FromEntropy(entropy, nil)` |
| XLS-12 secret numbers (string) | `wallet.FromSecretNumbers(secretNumbers, nil)` |
| XLS-12 secret numbers (8 blocks) | `wallet.FromSecretNumberBlocks(blocks, nil)` |
| BIP39 mnemonic | `wallet.FromMnemonic(mnemonic, nil)` |
| Regular key for another account | `wallet.FromSeed(seed, masterAddress)` |

Import `crypto` from `github.com/XRPLF/xrpl-go/pkg/crypto`. The constructors return a `wallet.Wallet` value and an error. Pass `&w` when a client needs a pointer, for example in `SubmitOptions.Wallet`.

- **Family seeds and entropy.** `wallet.IsValidSecret` checks a family seed. `FromEntropy` defaults to Ed25519. Use `EntropyOptions.Algorithm` to select secp256k1.
- **Secret numbers.** Both constructors default to secp256k1. For an Ed25519 wallet, pass `&wallet.SecretNumbersOptions{Algorithm: crypto.ED25519()}`. Check the original address when moving between libraries with different defaults.
- **Mnemonics.** `FromMnemonic` derives a secp256k1 key and leaves `Seed` empty. `MnemonicOptions.DerivationPath` defaults to `m/44'/144'/0'/0/0`. After Unicode NFKD normalization, use one ASCII space between words and no surrounding whitespace.
- **Regular keys.** `MasterAddress` accepts a nonzero classic address or untagged X-address. The account must already [authorize the regular key](https://xrpl.org/docs/concepts/accounts/cryptographic-keys#regular-key-pair). The option only changes the account the wallet represents.

**Upgrading from v0.3.1 or earlier?** The same mnemonic can derive a different address because normalization and BIP32 derivation changed. Compare the address with the one you funded before signing. See [mnemonic recovery](/docs/upgrading-from-v0.3.x-to-v0.4.0#wallet-mnemonics) for when to use `FromMnemonicLegacy`.

Use `w.GetXAddress(nil, true)` for a test-network X-address without a tag. Pass `new(uint32(0))` as the first argument to include an explicit zero tag.

:::warning

Seeds, private keys, and mnemonics control the account. Never print, log, commit, or send real credentials to telemetry. Store recovery material securely before funding a wallet. Signing functionality has not been independently audited.

:::

To compare the keys and addresses from a mnemonic and a family seed, run `GOWORK=off go run ./examples/wallet` from a checkout. The [wallet demo](https://github.com/XRPLF/xrpl-go/tree/main/examples/wallet) prints its credentials. Never fund those addresses. The random wallet and both copies recovered from its seed have the same address. The mnemonic wallet has an empty `Seed`.

## Sign offline

This example creates a temporary wallet and signs a demonstration Payment with explicit network fields. It runs offline and does not submit anything. The sequence, fee, and expiry are illustrative, not values to reuse on a live ledger.

Save it as `main.go` in an application with the SDK installed, then run `go run .`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

func main() {
	w, err := wallet.New(crypto.ED25519())
	if err != nil {
		log.Fatal(err)
	}
	payment := transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:            w.GetAddress(),
			TransactionType:    transaction.PaymentTx,
			Sequence:           1,
			Fee:                types.XRPCurrencyAmount(12),
			LastLedgerSequence: 100,
		},
		Destination: "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		Amount:      types.XRPCurrencyAmount(1_000_000),
	}
	if _, err := payment.Validate(); err != nil {
		log.Fatal(err)
	}
	blob, hash, err := w.Sign(payment.Flatten())
	if err != nil {
		log.Fatal(err)
	}
	valid, err := w.VerifyTransaction(blob)
	if err != nil {
		log.Fatal(err)
	}
	if !valid {
		log.Fatal("signature did not verify")
	}
	fmt.Println("Address:", w.GetAddress())
	fmt.Println("Transaction hash:", hash)
	fmt.Println("Signed blob length:", len(blob))
}
```

`Sign` takes a flat map and returns the **signed transaction blob and transaction hash**, not a standalone signature. It signs an internal copy without changing the input map. A successful signature does not establish ledger authorization or transaction validity.

`Sign` and `Multisign` reject nil maps, standalone inner Batch transactions and transactions with a nonempty `TxnSignature` or non-nil `Signers`, even an empty array. Start each signature from the same unsigned map. For a Payment, the wallet normalizes `DeliverMax` to `Amount` on its copy and rejects conflicting values. Remove RPC metadata before signing.

`Sign` requires `Account`. If you set `Delegate`, use a non-empty string identifying a different account. A null value returns `transaction.ErrInvalidDelegate`. Set the wallet's `ClassicAddress` to a valid address. As a client-side safeguard, it must match `Delegate` when present or `Account` otherwise, or `Sign` returns `ErrSignerAccountMismatch`. To sign with a regular key, create the wallet with that account as its master address, for example `wallet.FromSeed(seed, masterAddress)`.

To verify a single-signed transaction blob offline, use `wallet.VerifySignature(blob)` (against the embedded `SigningPubKey`) or `w.VerifyTransaction(blob)` (also requiring `SigningPubKey` to match `w.PublicKey`). A `true` result covers only the top-level account signature and does not verify ledger authorization or sponsor, counterparty, or Batch signatures.

For a real transaction, prepare network fields before offline signing, or use a client's autofill first. See [Transactions](/docs/xrpl/transaction) for a complete funded Testnet flow. Submit the final blob unchanged.

## Multisigning

Each signer calls `w.Multisign(flat)` on the same prepared transaction. When signing on behalf of another account (for example, with a regular key), call `w.MultisignAs(flat, signerAccount)` with a classic address or an untagged X-address. Both return that signer's blob and transaction hash. Combine the independent blobs with `xrpl.Multisign()` before submission. Do not successively modify the transaction between signatures.

Configure the account's signer list and quorum on the ledger first. Autofill the fee for the planned signer count before collecting signatures. See the [complete Go multisigning example](https://github.com/XRPLF/xrpl-go/tree/main/examples/multisigning/rpc) and the [XRPL multisigning guide](https://xrpl.org/docs/concepts/accounts/multi-signing).

## Additional signatures

- [Sponsorship](/docs/xrpl/sponsorship) covers co-signed and pre-funded transactions. Prepare the sponsor fields before the account signs.
- [Batch authorization](/docs/xrpl/transaction#authorize-other-accounts) covers inner accounts and the outer submitter. On success, `SignMultiBatch` replaces `BatchSigners` with one entry. For multiple signatures, sign separate copies of the prepared transaction and merge them with `CombineBatchSigners`. The submitter signs the outer transaction last.
- [LoanSet signing](/docs/xrpl/transaction#sign-a-loan-agreement) covers the first-party and counterparty signatures.

## Authorize a payment-channel claim

`wallet.AuthorizeChannel(channelID, amount, w)` returns a claim signature. `wallet.VerifyPaymentChannelClaim(channelID, amount, signature, publicKey)` verifies a claim signature offline against the channel's hex-encoded public key. `amount` is in drops (unlike `xrpl.js`'s `verifyPaymentChannelClaim`, which takes XRP). Neither function creates a channel, submits a claim, or signs a Payment transaction.

This offline demonstration uses a temporary wallet and an illustrative channel ID. A real claim requires the signing key authorized for that channel:

```go
package main

import (
	"fmt"
	"log"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

func main() {
	w, err := wallet.New(crypto.ED25519())
	if err != nil {
		log.Fatal(err)
	}
	channelID := "5DB01B7FFED6B67E6B0414DED11E051D2EE2B7619CE0EAA6286D67A3A4D5BDB3"
	signature, err := wallet.AuthorizeChannel(channelID, "1000000", w)
	if err != nil {
		log.Fatal(err)
	}
	valid, err := wallet.VerifyPaymentChannelClaim(channelID, "1000000", signature, w.PublicKey)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Claim signature:", signature)
	fmt.Println("Signature valid:", valid)
}
```

For settlement and channel rules, see [XRPL payment channels](https://xrpl.org/docs/concepts/payment-types/payment-channels).
