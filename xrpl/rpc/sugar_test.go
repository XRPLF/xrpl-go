package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/clio"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/rpc/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/stretchr/testify/require"
)

func setupSequencedRPCClient(t *testing.T, responses []string) (*Client, *[]map[string]any) {
	t.Helper()
	var captured []map[string]any
	mc := &testutil.JSONRPCMockClient{}
	idx := 0
	mc.DoFunc = func(req *http.Request) (*http.Response, error) {
		var envelope struct {
			Method string           `json:"method"`
			Params []map[string]any `json:"params"`
		}
		require.NoError(t, json.NewDecoder(req.Body).Decode(&envelope))
		entry := map[string]any{"command": envelope.Method}
		if len(envelope.Params) == 1 {
			maps.Copy(entry, envelope.Params[0])
		}
		captured = append(captured, entry)

		body := `{"result":{}}`
		if idx < len(responses) {
			body = responses[idx]
		}
		idx++
		return testutil.MockResponse(body, http.StatusOK, mc)(req)
	}

	cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
	require.NoError(t, err)
	return NewClient(cfg), &captured
}

func TestClient_Pagination(t *testing.T) {
	t.Run("HasNextPage and RequestNextPage preserve caller request", func(t *testing.T) {
		client, captured := setupSequencedRPCClient(t, []string{
			`{"result":{"account":"rAcc","lines":[{"account":"rIss1","currency":"USD","balance":"10"}],"marker":{"ledger":100,"seq":1}}}`,
			`{"result":{"account":"rAcc","lines":[{"account":"rIss2","currency":"EUR","balance":"20"}]}}`,
		})

		req := &account.LinesRequest{Account: "rAcc"}
		page1, err := client.RequestContext(context.Background(), req)
		require.NoError(t, err)
		require.True(t, HasNextPage(page1))

		page2, err := client.RequestNextPage(context.Background(), req, page1)
		require.NoError(t, err)
		require.False(t, HasNextPage(page2))
		require.Nil(t, req.Marker, "RequestNextPage must not mutate caller request Marker")
		require.Zero(t, req.BaseRequest.APIVersion(), "RequestNextPage must not mutate caller request BaseRequest.Version")

		require.Len(t, *captured, 2)
		require.NotContains(t, (*captured)[0], "marker")
		require.EqualValues(t, 2, (*captured)[0]["api_version"])
		require.EqualValues(t, 2, (*captured)[1]["api_version"])
		require.Equal(t, map[string]any{"ledger": float64(100), "seq": float64(1)}, (*captured)[1]["marker"])

		_, err = client.RequestNextPage(context.Background(), req, page2)
		require.ErrorIs(t, err, ErrNoNextPage)
	})

	t.Run("RequestAll collects multiple pages without mutating request and is safe concurrently", func(t *testing.T) {
		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			var envelope struct {
				Params []map[string]any `json:"params"`
			}
			_ = json.NewDecoder(req.Body).Decode(&envelope)
			var marker any
			if len(envelope.Params) == 1 {
				marker = envelope.Params[0]["marker"]
			}
			var body string
			switch marker {
			case nil:
				body = `{"result":{"issuer":"rIss","nfts":[{"nft_id":"A"}],"marker":"m1"}}`
			case "m1":
				body = `{"result":{"issuer":"rIss","nfts":[{"nft_id":"B"}],"marker":"m2"}}`
			default:
				body = `{"result":{"issuer":"rIss","nfts":[{"nft_id":"C"}]}}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		}
		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)
		client := NewClient(cfg)

		sharedReq := &clio.NFTsByIssuerRequest{Issuer: "rIss"}
		var wg sync.WaitGroup
		errs := make(chan error, 4)
		for range 4 {
			wg.Go(func() {
				pages, err := client.RequestAll(context.Background(), sharedReq, nil)
				if err != nil {
					errs <- err
					return
				}
				if len(pages) != 3 {
					errs <- fmt.Errorf("expected 3 pages, got %d", len(pages))
				}
			})
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
		require.Nil(t, sharedReq.Marker)
		require.Zero(t, sharedReq.BaseRequest.APIVersion())
	})

	t.Run("typed-nil requests return ErrInvalidRequestPayload without network calls", func(t *testing.T) {
		called := false
		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(*http.Request) (*http.Response, error) {
			called = true
			return nil, fmt.Errorf("unexpected HTTP call")
		}
		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)
		client := NewClient(cfg)

		var (
			nilLines    *account.LinesRequest
			nilChannels *account.ChannelsRequest
		)
		_, err = client.Request(nil)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.Request(nilLines)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.Request(nilChannels)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.GetNFTInfo(nil)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.RequestAll(context.Background(), nilLines, nil)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.RequestNextPage(context.Background(), nilLines, &Response{Result: map[string]any{"marker": "m1"}})
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.GetTransaction(nil)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.GetTransactionEntry(nil)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		_, err = client.GetAccountTransactions(nil)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
		require.False(t, called)
	})

	t.Run("RequestAll omits absent initial markers on wire and detects reordered raw JSON marker loops", func(t *testing.T) {
		var nilStr *string
		for _, absent := range []any{nilStr, "", json.RawMessage("null"), json.RawMessage(`""`)} {
			client, captured := setupSequencedRPCClient(t, []string{
				`{"result":{"account":"rAcc","lines":[]}}`,
			})
			pages, err := client.RequestAll(context.Background(), &account.LinesRequest{Account: "rAcc", Marker: absent}, nil)
			require.NoError(t, err)
			require.Len(t, pages, 1)
			require.Len(t, *captured, 1)
			require.NotContains(t, (*captured)[0], "marker")
		}

		client, captured := setupSequencedRPCClient(t, []string{
			`{"result":{"account":"rAcc","lines":[],"marker":{"ledger":1,"seq":2}}}`,
			`{"result":{"account":"rAcc","lines":[]}}`,
		})
		_, err := client.RequestAll(context.Background(), &account.LinesRequest{
			Account: "rAcc",
			Marker:  json.RawMessage(`{"seq":2,"ledger":1}`),
		}, nil)
		require.ErrorIs(t, err, ErrPaginationLoop)
		require.Len(t, *captured, 1)
	})

	t.Run("RequestNextPage unwraps marshal errors for unsupported nested markers", func(t *testing.T) {
		client, _ := setupSequencedRPCClient(t, nil)
		_, err := client.RequestNextPage(
			context.Background(),
			&account.LinesRequest{Account: "rAcc"},
			&Response{Result: map[string]any{"marker": map[string]any{"bad": func() {}}}},
		)
		var unsupportedErr *json.UnsupportedTypeError
		require.ErrorAs(t, err, &unsupportedErr)
	})

	t.Run("RequestAll pins ledger_index from first page and returns collected pages on loop", func(t *testing.T) {
		client, captured := setupSequencedRPCClient(t, []string{
			`{"result":{"account":"rAcc","ledger_index":4200,"lines":[],"marker":"m1"}}`,
			`{"result":{"account":"rAcc","ledger_index":4200,"lines":[]}}`,
		})
		req := &account.LinesRequest{Account: "rAcc", LedgerIndex: common.Validated}
		pages, err := client.RequestAll(context.Background(), req, nil)
		require.NoError(t, err)
		require.Len(t, pages, 2)
		require.Equal(t, common.Validated, req.LedgerIndex, "RequestAll must not mutate caller LedgerIndex")
		require.Equal(t, "validated", (*captured)[0]["ledger_index"])
		require.EqualValues(t, 4200, (*captured)[1]["ledger_index"])

		loopClient, _ := setupSequencedRPCClient(t, []string{
			`{"result":{"account":"rAcc","lines":[],"marker":"dup"}}`,
			`{"result":{"account":"rAcc","lines":[],"marker":"dup"}}`,
		})
		partialPages, err := loopClient.RequestAll(context.Background(), &account.LinesRequest{Account: "rAcc"}, nil)
		require.ErrorIs(t, err, ErrPaginationLoop)
		require.Len(t, partialPages, 2)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = loopClient.RequestAll(ctx, &account.LinesRequest{Account: "rAcc"}, nil)
		require.ErrorIs(t, err, context.Canceled)
	})
}

func TestClient_GetBalances(t *testing.T) {
	t.Run("XRP and multi-page trustlines", func(t *testing.T) {
		client, captured := setupSequencedRPCClient(t, []string{
			`{"result":{"account_data":{"Account":"rAcc","Balance":"5000000"}}}`,
			`{"result":{"account":"rAcc","lines":[{"account":"rIss1","currency":"USD","balance":"12.5"}],"marker":"p2"}}`,
			`{"result":{"account":"rAcc","lines":[{"account":"rIss2","currency":"EUR","balance":"7"}]}}`,
		})

		balances, err := client.GetBalances(context.Background(), "rAcc", nil)
		require.NoError(t, err)
		require.Equal(t, []Balance{
			{Currency: "XRP", Value: "5"},
			{Currency: "USD", Value: "12.5", Issuer: "rIss1"},
			{Currency: "EUR", Value: "7", Issuer: "rIss2"},
		}, balances)
		require.Len(t, *captured, 3)
		require.Equal(t, "account_info", (*captured)[0]["command"])
		require.Equal(t, "account_lines", (*captured)[1]["command"])
		require.Equal(t, "p2", (*captured)[2]["marker"])
	})

	t.Run("peer filter skips account_info", func(t *testing.T) {
		client, captured := setupSequencedRPCClient(t, []string{
			`{"result":{"account":"rAcc","lines":[{"account":"rPeer","currency":"USD","balance":"99"}]}}`,
		})

		balances, err := client.GetBalances(context.Background(), "rAcc", &GetBalancesOptions{
			Peer: "rPeer",
		})
		require.NoError(t, err)
		require.Equal(t, []Balance{
			{Currency: "USD", Value: "99", Issuer: "rPeer"},
		}, balances)
		require.Len(t, *captured, 1)
		require.Equal(t, "account_lines", (*captured)[0]["command"])
		require.Equal(t, "rPeer", (*captured)[0]["peer"])
	})
}

func TestClient_GetOrderbook(t *testing.T) {
	client, captured := setupSequencedRPCClient(t, []string{
		`{"result":{"offers":[{"Sequence":1,"Flags":0,"quality":"2"},{"Sequence":2,"Flags":131072,"quality":"3"}]}}`,
		`{"result":{"offers":[{"Sequence":3,"Flags":0,"quality":"0.25"},{"Sequence":4,"Flags":0,"quality":"0.4"}]}}`,
	})

	xrp := ledger.Asset{Currency: "XRP"}
	usd := ledger.Asset{Currency: "USD", Issuer: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"}
	domain := "0000000000000000000000000000000000000000000000000000000000000001"

	book, err := client.GetOrderbook(context.Background(), xrp, usd, &GetOrderbookOptions{
		Limit:  1,
		Domain: &domain,
	})
	require.NoError(t, err)
	require.Len(t, *captured, 2)
	require.Equal(t, domain, (*captured)[0]["domain"])
	require.Equal(t, domain, (*captured)[1]["domain"])
	require.EqualValues(t, 1, (*captured)[0]["limit"])
	require.EqualValues(t, 1, (*captured)[1]["limit"])

	require.Len(t, book.Buy, 1)
	require.Equal(t, uint32(1), book.Buy[0].Sequence)
	require.Len(t, book.Sell, 1)
	require.Equal(t, uint32(3), book.Sell[0].Sequence)
}

func TestClient_PartialPaymentWarnings(t *testing.T) {
	tests := []struct {
		name      string
		req       XRPLRequest
		body      string
		wantWarn  bool
		wantCount int
	}{
		{
			name:      "tx partial payment attaches warning 2001",
			req:       &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000001"},
			body:      `{"result":{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"DeliverMax":"1000"},"meta":{"TransactionResult":"tesSUCCESS","delivered_amount":"500"}}}`,
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name:      "tx equal delivered_amount has no warning",
			req:       &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000002"},
			body:      `{"result":{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"DeliverMax":"1000"},"meta":{"TransactionResult":"tesSUCCESS","delivered_amount":"1000"}}}`,
			wantWarn:  false,
			wantCount: 0,
		},
		{
			name:      "tx failed payment has no warning",
			req:       &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000003"},
			body:      `{"result":{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"DeliverMax":"1000"},"meta":{"TransactionResult":"tecPATH_PARTIAL","delivered_amount":"0"}}}`,
			wantWarn:  false,
			wantCount: 0,
		},
		{
			name:      "account_tx partial payment attaches warning 2001",
			req:       &account.TransactionsRequest{Account: "rAcc"},
			body:      `{"result":{"account":"rAcc","transactions":[{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"Amount":"1000"},"meta":{"TransactionResult":"tesSUCCESS","delivered_amount":"unavailable"}}]}}`,
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name:      "transaction_entry v2 meta partial payment attaches warning 2001",
			req:       &transactions.EntryRequest{TxHash: "0000000000000000000000000000000000000000000000000000000000000004", LedgerIndex: common.Validated},
			body:      `{"result":{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"DeliverMax":"1000"},"meta":{"TransactionResult":"tesSUCCESS","delivered_amount":"250"}}}`,
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name:      "transaction_entry v1 metadata partial payment attaches warning 2001",
			req:       &transactions.EntryRequest{TxHash: "0000000000000000000000000000000000000000000000000000000000000004", LedgerIndex: common.Validated},
			body:      `{"result":{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"Amount":"1000"},"metadata":{"TransactionResult":"tesSUCCESS","delivered_amount":"250"}}}`,
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name:      "existing warning 2001 is not duplicated",
			req:       &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000005"},
			body:      `{"warnings":[{"id":2001,"message":"This response contains a Partial Payment"}],"result":{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"Amount":"1000"},"meta":{"TransactionResult":"tesSUCCESS","delivered_amount":"250"}}}`,
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name:      "Clio warning 2001 does not suppress partial payment warning",
			req:       &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000006"},
			body:      `{"warnings":[{"id":2001,"message":"This is a clio server. clio only serves validated data."}],"result":{"validated":true,"tx_json":{"TransactionType":"Payment","Flags":131072,"Amount":"1000"},"meta":{"TransactionResult":"tesSUCCESS","delivered_amount":"250"}}}`,
			wantWarn:  true,
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := setupSequencedRPCClient(t, []string{tt.body})
			raw, err := client.Request(tt.req)
			require.NoError(t, err)
			resp, ok := raw.(*Response)
			require.True(t, ok)
			require.Len(t, resp.Warnings, tt.wantCount)
			if tt.wantWarn {
				last := resp.Warnings[len(resp.Warnings)-1]
				require.Equal(t, PartialPaymentWarningID, last.ID)
				require.Equal(t, PartialPaymentWarningMessage, last.Message)
			}
		})
	}

	tx := transaction.FlatTransaction{
		"TransactionType": "Payment",
		"Flags":           transaction.TfPartialPayment,
		"Amount":          "1000",
	}
	meta := map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "100"}
	require.True(t, HasPartialPayment(tx, meta))
	warn := DetectPartialPaymentWarning(tx, meta)
	require.NotNil(t, warn)
	require.Equal(t, PartialPaymentWarningID, warn.ID)
	require.Nil(t, DetectPartialPaymentWarning(tx, map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "1000"}))
}

func TestClient_FundWalletWithOptions(t *testing.T) {
	prevMaxAttempts := fundWalletMaxAttempts
	prevPollInterval := fundWalletPollInterval
	fundWalletMaxAttempts = 3
	fundWalletPollInterval = time.Millisecond
	t.Cleanup(func() {
		fundWalletMaxAttempts = prevMaxAttempts
		fundWalletPollInterval = prevPollInterval
	})

	t.Run("auto-generates wallet with custom faucet host and returns XRP balance", func(t *testing.T) {
		var (
			faucetPath string
			faucetReq  map[string]string
			decodeErr  error
		)
		faucetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			faucetPath = r.URL.Path
			decodeErr = json.NewDecoder(r.Body).Decode(&faucetReq)
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(faucetSrv.Close)

		client, _ := setupSequencedRPCClient(t, []string{
			`{"result":{"error":"actNotFound","status":"error"}}`,
			`{"result":{"account_data":{"Balance":"1000000000"}}}`,
		})

		res, err := client.FundWalletWithOptions(context.Background(), nil, &FundWalletOptions{
			Amount:         "1000",
			FaucetHost:     strings.TrimPrefix(faucetSrv.URL, "http://"),
			FaucetProtocol: "http",
			UsageContext:   "rpc-test",
			HTTPClient:     faucetSrv.Client(),
		})
		require.NoError(t, err)
		require.NoError(t, decodeErr)
		require.Equal(t, "/accounts", faucetPath)
		require.NotNil(t, res)
		require.NotNil(t, res.Wallet)
		require.NotEmpty(t, res.Wallet.ClassicAddress)
		require.Equal(t, "1000", res.Balance)
		require.Equal(t, res.Wallet.ClassicAddress.String(), faucetReq["destination"])
		require.Equal(t, "1000", faucetReq["xrpAmount"])
		require.Equal(t, "rpc-test", faucetReq["usageContext"])
	})

	t.Run("rejects non-nil wallet with empty classic address", func(t *testing.T) {
		client, _ := setupSequencedRPCClient(t, nil)
		res, err := client.FundWalletWithOptions(context.Background(), &wallet.Wallet{}, nil)
		require.ErrorIs(t, err, ErrCannotFundWalletWithoutClassicAddress)
		require.Nil(t, res)
	})

	t.Run("existing wallet increases balance via provider", func(t *testing.T) {
		mc := &testutil.JSONRPCMockClient{}
		calls := 0
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				return testutil.MockResponse(`{"result":{"account_data":{"Balance":"2000000"}}}`, http.StatusOK, mc)(req)
			}
			return testutil.MockResponse(`{"result":{"account_data":{"Balance":"52000000"}}}`, http.StatusOK, mc)(req)
		}
		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithFaucetProvider(&mockFaucetProvider{}))
		require.NoError(t, err)
		client := NewClient(cfg)

		w := &wallet.Wallet{ClassicAddress: types.Address("rExisting")}
		res, err := client.FundWalletWithOptions(context.Background(), w, nil)
		require.NoError(t, err)
		require.Equal(t, w, res.Wallet)
		require.Equal(t, "52", res.Balance)
	})

	t.Run("fresh client lazily discovers network_id 1 and derives testnet faucet host", func(t *testing.T) {
		client, captured := setupSequencedRPCClient(t, []string{
			`{"result":{"info":{"network_id":1,"build_version":"2.3.0"}}}`,
			`{"result":{"account_data":{"Balance":"100000000"}}}`,
		})

		var faucetURL string
		interceptClient := &http.Client{
			Transport: rpcRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				faucetURL = req.URL.String()
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{}`)),
					Header:     make(http.Header),
				}, nil
			}),
		}

		res, err := client.FundWalletWithOptions(context.Background(), nil, &FundWalletOptions{
			HTTPClient: interceptClient,
		})
		require.NoError(t, err)
		require.Equal(t, "https://faucet.altnet.rippletest.net/accounts", faucetURL)
		require.Equal(t, "100", res.Balance)
		require.Equal(t, "server_info", (*captured)[0]["command"])
	})

	t.Run("fresh client on mainnet returns ErrFaucetProviderRequired after discovery", func(t *testing.T) {
		client, _ := setupSequencedRPCClient(t, []string{
			`{"result":{"info":{"network_id":0,"build_version":"2.3.0"}}}`,
		})
		res, err := client.FundWalletWithOptions(context.Background(), nil, nil)
		require.ErrorIs(t, err, ErrFaucetProviderRequired)
		require.Nil(t, res)
	})

	t.Run("fresh client with failed server_info discovery wraps ErrFaucetProviderRequired", func(t *testing.T) {
		client, _ := setupSequencedRPCClient(t, []string{
			`{"result":{"info":{"network_id":21337}}}`,
		})
		res, err := client.FundWalletWithOptions(context.Background(), nil, nil)
		require.ErrorIs(t, err, ErrFaucetProviderRequired)
		require.ErrorIs(t, err, ErrBuildVersionUnavailable)
		require.Nil(t, res)
	})

	t.Run("untrusted WithNetworkIdentity still discovers and rejects mismatched server", func(t *testing.T) {
		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			return testutil.MockResponse(`{"result":{"info":{"network_id":0,"build_version":"2.3.0"}}}`, http.StatusOK, mc)(req)
		}
		faucetCalled := false
		faucetHTTP := &http.Client{
			Transport: rpcRoundTripFunc(func(*http.Request) (*http.Response, error) {
				faucetCalled = true
				return nil, fmt.Errorf("unexpected faucet HTTP call")
			}),
		}
		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithNetworkIdentity(1, ""))
		require.NoError(t, err)
		client := NewClient(cfg)

		res, err := client.FundWalletWithOptions(context.Background(), nil, &FundWalletOptions{
			HTTPClient: faucetHTTP,
		})
		require.ErrorIs(t, err, ErrFaucetProviderRequired)
		require.ErrorIs(t, err, ErrNetworkIDOverrideMismatch)
		require.False(t, faucetCalled)
		require.Nil(t, res)
	})

	t.Run("legacy faucet provider rejects custom options including FaucetHost without network calls", func(t *testing.T) {
		rpcCalled := false
		mc := &testutil.JSONRPCMockClient{
			DoFunc: func(*http.Request) (*http.Response, error) {
				rpcCalled = true
				return nil, fmt.Errorf("unexpected RPC call")
			},
		}
		faucetCalled := false
		faucetHTTP := &http.Client{
			Transport: rpcRoundTripFunc(func(*http.Request) (*http.Response, error) {
				faucetCalled = true
				return nil, fmt.Errorf("unexpected faucet HTTP call")
			}),
		}
		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithFaucetProvider(&mockFaucetProvider{}))
		require.NoError(t, err)
		client := NewClient(cfg)

		for _, opts := range []*FundWalletOptions{
			{Amount: "100"},
			{FaucetHost: "override.example.com", Amount: "100", HTTPClient: faucetHTTP},
		} {
			res, err := client.FundWalletWithOptions(context.Background(), &wallet.Wallet{ClassicAddress: types.Address("rExisting")}, opts)
			require.ErrorIs(t, err, ErrUnsupportedFaucetOptions)
			require.Nil(t, res)
		}
		require.False(t, rpcCalled)
		require.False(t, faucetCalled)
	})

	t.Run("invalid built-in faucet options fail before discovery or ledger reads", func(t *testing.T) {
		rpcCalled := false
		mc := &testutil.JSONRPCMockClient{
			DoFunc: func(*http.Request) (*http.Response, error) {
				rpcCalled = true
				return nil, fmt.Errorf("unexpected RPC call")
			},
		}
		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)
		client := NewClient(cfg)

		res, err := client.FundWalletWithOptions(context.Background(), nil, &FundWalletOptions{
			FaucetProtocol: "ftp",
		})
		require.ErrorIs(t, err, faucet.ErrInvalidFaucetProtocol)
		require.Nil(t, res)

		res, err = client.FundWalletWithOptions(context.Background(), &wallet.Wallet{ClassicAddress: types.Address("rExisting")}, &FundWalletOptions{
			FaucetHost: "https://invalid.example",
		})
		require.ErrorIs(t, err, faucet.ErrInvalidFaucetHost)
		require.Nil(t, res)
		require.False(t, rpcCalled)
	})
}

type rpcRoundTripFunc func(*http.Request) (*http.Response, error)

func (f rpcRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
