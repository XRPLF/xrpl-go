# Hashes

Use `xrpl/hash` for three offline tasks: calculating transaction hashes and signing digests, verifying ledger and SHAMap tree hashes, and deriving ledger-entry indexes.

**The `SignTx` and `SignTxBlob` names refer to hashing signed transactions. They do not create or verify signatures.** Use [wallets](/docs/xrpl/wallet) for signing.

## Transaction hashes and signing digests

`hash.SignTxBlob(blob)` returns the transaction hash (`TXN\0`) as an uppercase hex string. `hash.SignTx(flat)` accepts a decoded transaction map, normalizes API v2 `Payment` `DeliverMax` to `Amount` and strips known RPC response envelope fields on a private copy, and does not modify the caller's map. Wallet signing already returns the hash, so you usually do not need to calculate it again.

`hash.TxSigning(flat)` computes the single-signing digest (SHA-512Half of `STX\0` plus the canonical signing fields), excluding non-signing fields such as `TxnSignature` and `Signers` and normalizing `DeliverMax` on a private copy. The secp256k1 algorithm signs this 32-byte digest. Ed25519 signs the raw, unhashed prefixed bytes returned by `binarycodec.EncodeForSigningBytes`.

`SignTx` and `SignTxBlob` check the signing structure:

- Single-signed transactions need `SigningPubKey` and `TxnSignature`.
- Multisigned transactions need `Signers` and an explicitly empty top-level `SigningPubKey`.
- Partial, empty, or mixed signing structures return an error.
- Inner Batch transactions are hashable in canonical unsigned form: empty `SigningPubKey`, no `TxnSignature`, and no `Signers`.
- Consensus-generated `EnableAmendment`, `SetFee`, and `UNLModify` pseudo-transactions can be hashed without account signatures.

These checks do not establish cryptographic validity, signer authorization, or quorum.

## Ledger and SHAMap tree hashes

Use these helpers to recompute and verify closed ledger hashes offline from expanded `ledger` RPC responses (both API v1 and API v2):

- `hash.TxTree(transactions)` computes the transaction SHAMap root hash (`SND\0` leaf prefix, `MIN\0` inner-node prefix) from expanded transactions and their metadata (`metaData` in API v1 or `meta` in API v2), normalizing `Payment` `DeliverMax` and stripping known RPC envelope and synthetic metadata fields on private copies.
- `hash.StateTree(accountState)` computes the account-state SHAMap root hash (`MLN\0` leaf prefix, `MIN\0` inner-node prefix) from expanded ledger entries keyed by their 64-character hex `index`, stripping synthetic RPC ledger-entry fields such as `mpt_issuance_id` (added by `xrpld` on `MPTokenIssuance` entries) on private copies.
- `hash.LedgerHeader(header)` hashes a `LedgerHeaderData` header (`LWR\0`) without expanded trees. `LedgerIndex` unmarshals from either an API v2 integer or an API v1 decimal string. Compare the returned hash against a trusted ledger hash to verify authenticity.
- `hash.Ledger(ledgerData)` recomputes both `TxTree` and `StateTree`, verifies them against `TransactionHash` and `AccountHash` in the header, and returns the ledger header hash (compare it against a trusted ledger hash to verify the ledger).

Pass the JSON object inside the response's `ledger` field, without the response envelope. Use `json.Unmarshal(data, &header)` with `var header hash.LedgerHeaderData` for an unexpanded ledger. The full `hash.LedgerData` form needs both `transactions` and `accountState` as arrays of objects, even when empty. A page of entries or a list of IDs cannot reproduce the full state root.

## Derive a ledger-entry index

This offline example derives an MPT issuance ID from an issuer and creation sequence, then derives the index of a holder's MPToken entry. The values are illustrative. Computing an index does not prove the entry exists.

```go
package main

import (
	"fmt"
	"log"

	"github.com/XRPLF/xrpl-go/xrpl/hash"
)

func main() {
	issuanceID, err := hash.MPTID(1, "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh")
	if err != nil {
		log.Fatal(err)
	}
	index, err := hash.MPToken(issuanceID, "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Issuance ID:", issuanceID)
	fmt.Println("Holder entry index:", index)
}
```

Pass `index` as `ledgerquery.EntryRequest.Index` to `GetLedgerEntry`. See [Ledger data](/docs/xrpl/ledger-entry-types) for the complete read and decode flow.

`MPTID` produces a 48-character issuance ID, not a ledger-entry index. Use `MPTokenIssuance(issuanceID)` for the issuance entry index or `MPToken(issuanceID, holder)` for the holder entry index. That holder entry carries the confidential balance fields that the [confidential builders](/docs/confidential/builders) read. Other ledger-entry index helpers include `AccountRoot`, `SignerList`, `Offer`, `Trustline`, `Escrow`, `Vault`, `LoanBroker`, `Loan`, and `PaymentChannel`.

Use the [Go API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/hash) for the helper arguments and the [XRPL ledger-entry reference](https://xrpl.org/docs/references/protocol/ledger-data/ledger-entry-types) for protocol definitions.
