# XRPL Go examples

Use Go 1.26.12 or later. Run each program from the repository root. Start with the [offline wallet demo](wallet/main.go).

```bash
GOWORK=off go run ./examples/wallet
```

The demo prints a public mnemonic, keys, addresses, and seeds so you can compare a new wallet with the wallets recovered by `FromSeed` and `FromSecret`. The mnemonic wallet has no family seed. Both local signature checks should print `true`.

**Never use real credentials or send real funds to these addresses.** Some examples use public test keys.

## Network examples

The first three programs only read ledger data. The rest request test funds or submit transactions. Use a test network with the required amendments. Public faucets can rate-limit requests. After a network reset, replace any sample account used for lookups with a funded address.

Use the directory that contains `main.go`. For example, to read a ledger over JSON-RPC or WebSocket, run one of these commands.

```bash
GOWORK=off go run ./examples/ledger/rpc
GOWORK=off go run ./examples/ledger/ws
```

| Task | Default network | JSON-RPC | WebSocket |
| --- | --- | --- | --- |
| Read a validated ledger and the open ledger | Testnet | [rpc](ledger/rpc/main.go) | [ws](ledger/ws/main.go) |
| Compare autofill for one signature and two multisigners | Testnet | [rpc](autofill/rpc/main.go) | [ws](autofill/ws/main.go) |
| Listen for ledgers and transactions, then unsubscribe | Testnet | - | [ws](subscription/ws/main.go) |
| Fund a test wallet with `FundWalletWithOptions` | Testnet | [rpc](faucet/rpc/main.go) | [ws](faucet/ws/main.go) |
| Send XRP with separate steps and with `SubmitTxAndWait` | Testnet | [rpc](send-xrp/rpc/main.go) | [ws](send-xrp/ws/main.go) |
| Attach hex-encoded memos to an XRP payment | Testnet | [rpc](send-payment/rpc/main.go) | - |
| Send an XRP payment without memos | Testnet | - | [ws](send-payment/ws/main.go) |
| Page through account history and read balance changes | Testnet | [rpc](queries/account-tx/rpc/main.go) | [ws](queries/account-tx/ws/main.go) |
| Compare the requested and delivered amounts | Testnet | [rpc](partial-payment/rpc/main.go) | [ws](partial-payment/ws/main.go) |
| Find a payment path through an offer | Testnet | [rpc](paths/rpc/main.go) | [ws](paths/ws/main.go) |
| Create a Check and cash it | Testnet | [rpc](checks/rpc/main.go) | [ws](checks/ws/main.go) |
| Set a regular key and use it to sign a payment | Testnet | [rpc](set-regular-key/rpc/main.go) | [ws](set-regular-key/ws/main.go) |
| Set a signer list and combine signatures | Testnet | [rpc](multisigning/rpc/main.go) | [ws](multisigning/ws/main.go) |
| Create Tickets and use a Ticket instead of a sequence | Testnet | [rpc](use-tickets/rpc/main.go) | [ws](use-tickets/ws/main.go) |
| Authorize a delegate to send a payment | Devnet | [rpc](delegate-set/rpc/main.go) | [ws](delegate-set/ws/main.go) |
| Compare single-signed, multisigned, and pre-funded sponsorship | Devnet | [rpc](sponsor-signing/rpc/main.go) | [ws](sponsor-signing/ws/main.go) |
| Group payments and check the inner results | Devnet | [rpc](batch/rpc/main.go) | [ws](batch/ws/main.go) |
| Issue tokens and test a global freeze | Testnet | [rpc](token-issuance/rpc/main.go) | [ws](token-issuance/ws/main.go) |
| Claw back issued tokens | Testnet | [rpc](clawback/rpc/main.go) | [ws](clawback/ws/main.go) |
| Test transfers before, during, and after a deep freeze | Devnet | [rpc](deep-freeze/rpc/main.go) | [ws](deep-freeze/ws/main.go) |
| Escrow issued tokens until the ledger reaches the finish time | Devnet | [rpc](token-escrow/rpc/main.go) | [ws](token-escrow/ws/main.go) |
| Create an MPT issuance and read its ID | Testnet | [rpc](mptoken/rpc/main.go) | [ws](mptoken/ws/main.go) |
| Issue, accept, and delete a credential | Devnet | [rpc](credential/rpc/main.go) | [ws](credential/ws/main.go) |
| Test credential-based deposit authorization | Devnet | [rpc](deposit-preauth/rpc/main.go) | [ws](deposit-preauth/ws/main.go) |
| Trade in a permissioned domain | Devnet | - | [ws](permissioned-dex/ws/main.go) |
| Set and delete a price oracle | Testnet | [rpc](oracle/rpc/main.go) | [ws](oracle/ws/main.go) |
| Create a vault and query its state | Devnet | [rpc](queries/vault-info/rpc/main.go) | [ws](queries/vault-info/ws/main.go) |
| Create, fund, update, withdraw from, and delete a vault | Devnet | [rpc](vault/rpc/main.go) | [ws](vault/ws/main.go) |
| Mint an NFT and accept an offer | Devnet | [rpc](nft/nft-accept/rpc/main.go) | [ws](nft/nft-accept/ws/main.go) |
| Parse a minted NFT ID and burn the NFT | Devnet | [rpc](nft/nft-burn/rpc/main.go) | [ws](nft/nft-burn/ws/main.go) |
| Cancel NFT offers | Devnet | [rpc](nft/nft-cancel/rpc/main.go) | [ws](nft/nft-cancel/ws/main.go) |
| Update an NFT URI | Devnet | [rpc](nft/nft-modify/rpc/main.go) | [ws](nft/nft-modify/ws/main.go) |

For payment results, check `Validated` and `Meta.TransactionResult`. The freeze and deposit authorization examples deliberately attempt blocked transfers. A successful partial payment can deliver less than the requested amount. See [submission and finality](../docs/docs/xrpl/submission.md).

## Confidential MPTs

The [optional module](../confidential/README.md) has its own setup and native dependencies. Start with the [offline example](../confidential/examples/offline/main.go). The [RPC](../confidential/examples/rpc/main.go) and [WebSocket](../confidential/examples/ws/main.go) examples use Devnet.
