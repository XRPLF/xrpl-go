# Test funding

A faucet provides test XRP on Testnet or Devnet. Choose the provider for the same network as your client. Test XRP has no monetary value, and faucets do not fund Mainnet accounts.

## Create and fund a test wallet

This example creates a temporary Ed25519 wallet and waits for its Testnet balance to increase. It prints only the public address and the balance in XRP. It needs network access and a working faucet. Do not use the wallet for funds you need to keep.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/rpc"
)

func main() {
	cfg, err := rpc.NewClientConfig("https://s.altnet.rippletest.net:51234/")
	if err != nil {
		log.Fatal(err)
	}
	client := rpc.NewClient(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	result, err := client.FundWalletWithOptions(ctx, nil, nil)
	if err != nil {
		log.Print(err)
		return
	}
	fmt.Println(result.Wallet.GetAddress(), result.Balance, "XRP")
}
```

Pass `&w` instead of the first `nil` to fund an existing wallet. With no provider or `FaucetHost`, `FundWalletWithOptions` selects the faucet from the network ID for Testnet (1) or Devnet (2). RPC discovers the ID on demand. WebSocket uses the identity from `Connect` and returns `ErrNotConnected` if disconnected. Other networks need an explicit provider or host.

Both clients poll the validated ledger for a balance increase. If the polling window ends without one, they return `ErrFundWalletBalanceNotUpdated`. A faucet can rate-limit a request, and public test networks can reset.

## Choose a provider

- `client.FundWallet(&w)` requires `WithFaucetProvider`. Use `faucet.NewTestnetFaucetProvider()` or `faucet.NewDevnetFaucetProvider()` for the corresponding network. A missing provider returns `ErrFaucetProviderRequired`.
- `client.FundWalletWithOptions` accepts `*rpc.FundWalletOptions` or `*websocket.FundWalletOptions`. Set `Amount` in XRP, `UsageContext` or a custom `HTTPClient` as needed. For a custom endpoint, specify a bare `FaucetHost` such as `"localhost:8000"`. `FaucetProtocol` defaults to `"https"` and `FaucetPath` to `"/accounts"`.
- A configured provider takes precedence. Implement `FaucetProviderWithOptions` from [xrpl/common](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/common) to support cancellation and overrides. A provider with only `FundWallet` cannot cancel a request in progress and returns `ErrUnsupportedFaucetOptions` for custom options.

Direct calls to `faucet.Fund` or a provider send the funding request without polling the ledger.

See the [Go faucet API](https://pkg.go.dev/github.com/XRPLF/xrpl-go/xrpl/faucet), [XRPL test networks](https://xrpl.org/resources/dev-tools/xrp-faucets), and [Transactions](/docs/xrpl/transaction) for the next step.
