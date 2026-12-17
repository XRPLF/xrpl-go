# Transactions

Use `xrpl/transaction` to construct typed transactions. Use a client to prepare network fields, a wallet to sign locally, and the client to submit the signed blob.

```text
construct -> validate -> flatten -> autofill -> sign -> submit -> check result
```

[Go transaction types](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/transaction) · [XRPL transaction reference](https://xrpl.org/docs/references/protocol/transactions)

## Send test XRP

This complete example creates and funds two temporary Testnet wallets, then sends 1 XRP between them. It needs network access and faucet availability. It does not print or save credentials. **Do not use it with production funds.**

After [installing the SDK](/docs/installation), save it as `main.go`, then run `go mod tidy` and `go run .`:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	"github.com/XRPLF/xrpl-go/xrpl/rpc"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := rpc.NewClientConfig(
		"https://s.altnet.rippletest.net:51234/",
		rpc.WithFaucetProvider(faucet.NewTestnetFaucetProvider()),
	)
	if err != nil {
		return err
	}
	client := rpc.NewClient(cfg)

	sender, err := wallet.New(crypto.ED25519())
	if err != nil {
		return err
	}
	receiver, err := wallet.New(crypto.ED25519())
	if err != nil {
		return err
	}
	for _, w := range []*wallet.Wallet{&sender, &receiver} {
		if err := client.FundWallet(w); err != nil {
			return err
		}
	}

	payment := transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         sender.GetAddress(),
			TransactionType: transaction.PaymentTx,
		},
		Destination: receiver.GetAddress(),
		Amount:      types.XRPCurrencyAmount(1_000_000),
	}
	if _, err := payment.Validate(); err != nil {
		return err
	}
	flat := payment.Flatten()
	if err := client.Autofill(&flat); err != nil {
		return err
	}
	blob, hash, err := sender.Sign(flat)
	if err != nil {
		return err
	}
	fmt.Println("Transaction hash:", hash)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	response, err := client.SubmitTxBlobAndWaitContext(ctx, blob, false)
	if err != nil {
		return err
	}
	if response.Meta.TransactionResult != "tesSUCCESS" {
		return fmt.Errorf("transaction result: %s", response.Meta.TransactionResult)
	}
	fmt.Println("Payment validated successfully")
	return nil
}
```

The amount is in **drops**, not XRP. See [Currency amounts](/docs/xrpl/currency) for exact conversions. The context above bounds submission and monitoring, not the earlier faucet or autofill calls.

## What each step does

| Step | Responsibility |
| --- | --- |
| Construct | Set transaction-specific fields, `BaseTx.Account`, and `BaseTx.TransactionType` |
| Validate | Check local field rules, not ledger authorization or available funds |
| Flatten | Produce the `FlatTransaction` map used by clients and signing |
| Autofill | Fill missing network fields and normalize supported input forms |
| Sign | Produce a signed blob and its transaction hash without a network call |
| Submit and wait | Send the blob and monitor for validation or expiry |
| Check result | Distinguish a successful transaction from a validated failure |

`Validate()` requires `BaseTx.TransactionType` on the struct and returns `transaction.ErrInvalidTransactionType` when it is empty. `Flatten()` writes the type into the flat map for concrete transaction structs either way, so it is not a replacement for validation. Do not change or autofill a transaction after signing it.

The [RPC](https://github.com/XRPLF/xrpl-go/tree/main/examples/autofill/rpc) and [WebSocket](https://github.com/XRPLF/xrpl-go/tree/main/examples/autofill/ws) autofill examples print the fields before and after preparation, including the fee for two multisigners. They do not submit a transaction.

Both clients also offer `SubmitTxAndWaitContext` with a wallet and explicit `Autofill: true`. See [Submission and finality](/docs/xrpl/submission) for this convenience path, retry behavior, cancellation, and recovery after an uncertain outcome.

## Choose a transaction type

Use the [Go API reference](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/transaction) to find the struct. Use the [XRPL transaction reference](https://xrpl.org/docs/references/protocol/transactions/types) for the meaning of fields, flags, and transaction results.

A transaction type being present in the SDK does not mean its amendment is enabled on your target network.

- [Wallets and signing](/docs/xrpl/wallet): account signatures, multisigning, and payment-channel claims.
- [Sponsorship](/docs/xrpl/sponsorship): sponsor fields, signatures, and optional preflight.
- [MPT operations and metadata](/docs/xrpl/mpt): Go-specific MPT construction and metadata encoding.
- [Confidential builders](/docs/confidential/builders): transactions with encrypted fields and proofs.

## Build a Batch

A `transaction.Batch` contains 2 to 8 inner transactions. Choose one execution mode on the outer transaction. `TfAllOrNothing` applies the whole group atomically, `TfOnlyOne` allows at most one success, `TfUntilFailure` stops on the first failure and `TfIndependent` runs each transaction independently. `Batch.Validate` checks the count and the entries. It does not choose a mode for you.

This fragment uses the funded wallets and client from [Send test XRP](#send-test-xrp). Both payments use the outer account, so only `sender` signs.

```go
batch := transaction.Batch{
	BaseTx: transaction.BaseTx{
		Account:         sender.GetAddress(),
		TransactionType: transaction.BatchTx,
		Flags:           transaction.TfAllOrNothing,
	},
}
for _, amount := range []types.XRPCurrencyAmount{1_000_000, 2_000_000} {
	payment := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         sender.GetAddress(),
			TransactionType: transaction.PaymentTx,
			Flags:           types.TfInnerBatchTxn,
		},
		Destination: receiver.GetAddress(),
		Amount:      amount,
	}
	batch.RawTransactions = append(batch.RawTransactions,
		transaction.RawTransaction{RawTransaction: payment})
}
if _, err := batch.Validate(); err != nil {
	return err
}
flat := batch.Flatten()
if err := client.Autofill(&flat); err != nil {
	return err
}
blob, hash, err := sender.Sign(flat)
if err != nil {
	return err
}
```

Pass a concrete transaction pointer to `RawTransaction` so validation includes its transaction-specific rules. For a `FlatTransaction`, the wrapper checks the inner envelope, account and sponsorship fields. `Inner()` can return the original map. Changes to that map also change the wrapped transaction.

Set `types.TfInnerBatchTxn` on each inner transaction. Its typed `Flatten()` supplies `Fee: "0"` and `SigningPubKey: ""`. Omit inner signatures. An inner `LastLedgerSequence` is optional. Batches cannot contain other Batches or pseudo-transactions. Autofill the **outer map** and use that same prepared data for all signatures.

### Authorize other accounts

For each inner transaction, identify its `Delegate` if present, otherwise its `Account`. Include any `Counterparty` and any [co-signing sponsor](/docs/xrpl/sponsorship#sponsor-signing). Exclude the outer account in every role. It signs the outer transaction last.

1. Call `AutofillMultisigned` with the [planned signature count](/docs/xrpl/submission#autofill-missing-fields).
2. Call `wallet.SignMultiBatch(otherWallet, &flat, nil)` for one additional account. This **replaces** `BatchSigners` with one entry. Use independent copies of the prepared transaction for multiple signatures.
3. For several fragments, pass the corresponding prepared `[]transaction.Batch` to `wallet.CombineBatchSigners`. It checks the supplied signatures and sorts signers by account ID. The server checks authorization and quorum. Decode the returned blob with `binarycodec.Decode` before the outer account signs.
4. Sign and submit the outer transaction. Check the validated results of the inner transactions as well. Their metadata links back to the outer hash through `ParentBatchID`.

See the [multi-account RPC example](https://github.com/XRPLF/xrpl-go/tree/main/examples/batch/rpc) and the [confidential Batch guide](/docs/confidential/batch).

## Sign a loan agreement

For a standalone `LoanSet`, the account signs first. The counterparty signs that result on networks with `fixCleanup3_4_0`. This fragment assumes a configured `client`, an existing `brokerID`, and two `wallet.Wallet` values, `firstParty` and `counterparty`.

```go
other := counterparty.GetAddress()
loan := transaction.LoanSet{
	BaseTx: transaction.BaseTx{
		Account:         firstParty.GetAddress(),
		TransactionType: transaction.LoanSetTx,
	},
	LoanBrokerID:       brokerID,
	PrincipalRequested: types.XRPLNumber("100000"),
	Counterparty:       &other,
}
if _, err := loan.Validate(); err != nil {
	return err
}
flat := loan.Flatten()
if err := client.Autofill(&flat); err != nil {
	return err
}
firstBlob, _, err := firstParty.Sign(flat)
if err != nil {
	return err
}
_, blob, hash, err := wallet.SignLoanSetByCounterpartyBlob(counterparty, firstBlob, nil)
if err != nil {
	return err
}
```

[Submit the final blob](/docs/xrpl/submission) and track its hash. The map variant, `SignLoanSetByCounterparty`, writes `CounterpartySignature` into the account-signed map. Remove any simulation placeholder before signing. For counterparty multisigning, sign independent copies of the first-party result and call `CombineLoanSetCounterpartySigners` or `CombineLoanSetCounterpartySignersBlob`. The combiner checks the structure and transaction match. The server verifies the signatures and ledger permissions.

For an inner `LoanSet`, specify `Counterparty` and omit `CounterpartySignature`. The counterparty authorizes the [Batch](#authorize-other-accounts).

## Read transaction metadata

For a validated JSON response, use `response.Meta.AsTxObjMeta()` to access the affected ledger entries. For example, after the payment above, the sender's XRP change also includes the transaction fee.

```go
meta := response.Meta.AsTxObjMeta()
changes, err := transaction.GetBalanceChanges(&meta)
if err != nil {
	return err
}
for _, change := range changes {
	for _, balance := range change.Balances {
		fmt.Println(change.Account, balance.Value, balance.Currency, balance.Issuer)
	}
}
```

`GetBalanceChanges` returns nonzero XRP and trust line changes grouped by account. XRP values are signed decimal strings in XRP. The helper does not report MPT balances. To find the amount a payment delivered, [read the delivery fields](/docs/xrpl/submission#check-the-delivered-amount).

Check the error before using the changes. XRP balances must be whole, non-negative drops within the XRP supply limit. For trust lines, [`GetBalanceChanges`](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/transaction#GetBalanceChanges) checks decimal syntax and parser limits. It does not enforce the protocol's precision and exponent limits for issued amounts.

For a successful `NFTokenMint`, the server can supply `response.Meta.AsNFTokenMintMetadata().NFTokenID`. If this pointer is nil, `transaction.GetNFTokenID(&meta)` can find the newly added token by comparing the affected NFT pages. For binary metadata use `transaction.GetNFTokenIDFromBlob(metaBlob)`. `transaction.ParseNFTokenID(id)` extracts the issuer, flags, transfer fee, unscrambled taxon and sequence. See the [mint and burn example](https://github.com/XRPLF/xrpl-go/tree/main/examples/nft/nft-burn/rpc).

## Credential IDs

`types.CredentialIDs.IsValid()` requires 1 to 8 distinct, nonzero, 256-bit hexadecimal IDs. Each ID must contain exactly 64 hex characters. Hex letter case does not affect uniqueness. All transaction types with `CredentialIDs` use this validator and return `transaction.ErrInvalidCredentialIDs` when validation fails.

Leave an optional `CredentialIDs` field nil to omit it. An explicitly empty list fails transaction validation. The validator checks only the list format, not credential existence, ownership, expiry, or authorization. It rejects zero IDs offline, without checking whether the target network has enabled `fixCleanup3_4_0`.
