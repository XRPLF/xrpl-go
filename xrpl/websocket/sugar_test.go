package websocket

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/faucet"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/clio"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket/interfaces"
	"github.com/XRPLF/xrpl-go/xrpl/websocket/testutil"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func setupSequencedWSClient(t *testing.T, responses []map[string]any, cfgMods ...func(ClientConfig) ClientConfig) (*Client, func() []map[string]any) {
	t.Helper()
	var (
		mu       sync.Mutex
		captured []map[string]any
	)
	ws := &testutil.MockWebSocketServer{}
	server := ws.TestWebSocketServer(func(conn *websocket.Conn) {
		idx := 0
		for {
			var req map[string]any
			if err := conn.ReadJSON(&req); err != nil {
				return
			}
			mu.Lock()
			captured = append(captured, req)
			mu.Unlock()

			resp := map[string]any{"status": "success", "type": "response", "result": map[string]any{}}
			if idx < len(responses) {
				resp = make(map[string]any, len(responses[idx])+1)
				maps.Copy(resp, responses[idx])
			}
			idx++
			resp["id"] = req["id"]
			if err := conn.WriteJSON(resp); err != nil {
				return
			}
		}
	})

	url, err := testutil.ConvertHTTPToWS(server.URL)
	require.NoError(t, err)
	cfg := NewClientConfig().WithHost(url).WithTimeout(time.Second)
	for _, mod := range cfgMods {
		cfg = mod(cfg)
	}
	cl := NewClient(cfg)
	setTrustedTestNetworkIdentity(cl, 0)
	t.Cleanup(func() {
		cl.Disconnect()
		server.Close()
	})
	require.NoError(t, cl.Connect())

	return cl, func() []map[string]any {
		mu.Lock()
		defer mu.Unlock()
		out := make([]map[string]any, len(captured))
		copy(out, captured)
		return out
	}
}

func TestClient_Pagination(t *testing.T) {
	t.Run("HasNextPage and RequestNextPage preserve caller request", func(t *testing.T) {
		cl, captured := setupSequencedWSClient(t, []map[string]any{
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{}, "marker": map[string]any{"ledger": 100, "seq": 1}}},
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{}}},
		})

		req := &account.LinesRequest{Account: "rAcc"}
		page1, err := cl.RequestContext(context.Background(), req)
		require.NoError(t, err)
		require.True(t, HasNextPage(page1))

		page2, err := cl.RequestNextPage(context.Background(), req, page1)
		require.NoError(t, err)
		require.False(t, HasNextPage(page2))
		require.Nil(t, req.Marker)

		reqs := captured()
		require.Len(t, reqs, 2)
		require.NotContains(t, reqs[0], "marker")
		require.Equal(t, map[string]any{"ledger": float64(100), "seq": float64(1)}, reqs[1]["marker"])

		_, err = cl.RequestNextPage(context.Background(), req, page2)
		require.ErrorIs(t, err, ErrNoNextPage)
	})

	t.Run("RequestAll collects multiple pages and stops cleanly", func(t *testing.T) {
		cl, captured := setupSequencedWSClient(t, []map[string]any{
			{"status": "success", "type": "response", "result": map[string]any{"issuer": "rIss", "nfts": []any{}, "marker": "m1"}},
			{"status": "success", "type": "response", "result": map[string]any{"issuer": "rIss", "nfts": []any{}, "marker": "m2"}},
			{"status": "success", "type": "response", "result": map[string]any{"issuer": "rIss", "nfts": []any{}}},
		})

		req := &clio.NFTsByIssuerRequest{Issuer: "rIss"}
		pages, err := cl.RequestAll(context.Background(), req, nil)
		require.NoError(t, err)
		require.Len(t, pages, 3)
		require.Nil(t, req.Marker)
		reqs := captured()
		require.Equal(t, "m1", reqs[1]["marker"])
		require.Equal(t, "m2", reqs[2]["marker"])
	})

	t.Run("RequestAll pins ledger_index from first page and returns collected pages on loop", func(t *testing.T) {
		cl, captured := setupSequencedWSClient(t, []map[string]any{
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "ledger_index": 4200, "lines": []any{}, "marker": "m1"}},
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "ledger_index": 4200, "lines": []any{}}},
		})
		req := &account.LinesRequest{Account: "rAcc", LedgerIndex: common.Validated}
		pages, err := cl.RequestAll(context.Background(), req, nil)
		require.NoError(t, err)
		require.Len(t, pages, 2)
		require.Equal(t, common.Validated, req.LedgerIndex)
		reqs := captured()
		require.Equal(t, "validated", reqs[0]["ledger_index"])
		require.EqualValues(t, 4200, reqs[1]["ledger_index"])

		loopCl, _ := setupSequencedWSClient(t, []map[string]any{
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{}, "marker": "dup"}},
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{}, "marker": "dup"}},
		})
		partialPages, err := loopCl.RequestAll(context.Background(), &account.LinesRequest{Account: "rAcc"}, nil)
		require.ErrorIs(t, err, ErrPaginationLoop)
		require.Len(t, partialPages, 2)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = loopCl.RequestAll(ctx, &account.LinesRequest{Account: "rAcc"}, nil)
		require.ErrorIs(t, err, context.Canceled)
	})

	t.Run("RequestAll omits absent initial markers on wire and detects reordered raw JSON marker loops", func(t *testing.T) {
		var nilStr *string
		for _, absent := range []any{nilStr, "", json.RawMessage("null"), json.RawMessage(`""`)} {
			cl, captured := setupSequencedWSClient(t, []map[string]any{
				{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{}}},
			})
			pages, err := cl.RequestAll(context.Background(), &account.LinesRequest{Account: "rAcc", Marker: absent}, nil)
			require.NoError(t, err)
			require.Len(t, pages, 1)
			reqs := captured()
			require.Len(t, reqs, 1)
			require.NotContains(t, reqs[0], "marker")
		}

		cl, captured := setupSequencedWSClient(t, []map[string]any{
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{}, "marker": map[string]any{"ledger": 1, "seq": 2}}},
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{}}},
		})
		_, err := cl.RequestAll(context.Background(), &account.LinesRequest{
			Account: "rAcc",
			Marker:  json.RawMessage(`{"seq":2,"ledger":1}`),
		}, nil)
		require.ErrorIs(t, err, ErrPaginationLoop)
		require.Len(t, captured(), 1)
	})
}

func TestClient_GetBalances(t *testing.T) {
	t.Run("XRP and multi-page trustlines", func(t *testing.T) {
		cl, captured := setupSequencedWSClient(t, []map[string]any{
			{"status": "success", "type": "response", "result": map[string]any{"account_data": map[string]any{"Account": "rAcc", "Balance": "5000000"}}},
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{map[string]any{"account": "rIss1", "currency": "USD", "balance": "12.5"}}, "marker": "p2"}},
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{map[string]any{"account": "rIss2", "currency": "EUR", "balance": "7"}}}},
		})

		balances, err := cl.GetBalances(context.Background(), "rAcc", nil)
		require.NoError(t, err)
		require.Equal(t, []Balance{
			{Currency: "XRP", Value: "5"},
			{Currency: "USD", Value: "12.5", Issuer: "rIss1"},
			{Currency: "EUR", Value: "7", Issuer: "rIss2"},
		}, balances)
		reqs := captured()
		require.Len(t, reqs, 3)
		require.Equal(t, "account_info", reqs[0]["command"])
		require.Equal(t, "account_lines", reqs[1]["command"])
		require.Equal(t, "p2", reqs[2]["marker"])
	})

	t.Run("peer filter skips account_info", func(t *testing.T) {
		cl, captured := setupSequencedWSClient(t, []map[string]any{
			{"status": "success", "type": "response", "result": map[string]any{"account": "rAcc", "lines": []any{map[string]any{"account": "rPeer", "currency": "USD", "balance": "99"}}}},
		})

		balances, err := cl.GetBalances(context.Background(), "rAcc", &GetBalancesOptions{Peer: "rPeer"})
		require.NoError(t, err)
		require.Equal(t, []Balance{{Currency: "USD", Value: "99", Issuer: "rPeer"}}, balances)
		reqs := captured()
		require.Len(t, reqs, 1)
		require.Equal(t, "account_lines", reqs[0]["command"])
		require.Equal(t, "rPeer", reqs[0]["peer"])
	})
}

func TestClient_GetOrderbook(t *testing.T) {
	cl, captured := setupSequencedWSClient(t, []map[string]any{
		{"status": "success", "type": "response", "result": map[string]any{"offers": []any{
			map[string]any{"Sequence": 1, "Flags": 0, "quality": "2"},
			map[string]any{"Sequence": 2, "Flags": ledger.LsfSell, "quality": "3"},
		}}},
		{"status": "success", "type": "response", "result": map[string]any{"offers": []any{
			map[string]any{"Sequence": 3, "Flags": 0, "quality": "0.25"},
			map[string]any{"Sequence": 4, "Flags": 0, "quality": "0.4"},
		}}},
	})

	xrp := ledger.Asset{Currency: "XRP"}
	usd := ledger.Asset{Currency: "USD", Issuer: "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"}
	domain := "0000000000000000000000000000000000000000000000000000000000000001"

	book, err := cl.GetOrderbook(context.Background(), xrp, usd, &GetOrderbookOptions{
		Limit:  1,
		Domain: &domain,
	})
	require.NoError(t, err)
	reqs := captured()
	require.Len(t, reqs, 2)
	require.Equal(t, domain, reqs[0]["domain"])
	require.Equal(t, domain, reqs[1]["domain"])
	require.EqualValues(t, 1, reqs[0]["limit"])
	require.EqualValues(t, 1, reqs[1]["limit"])

	require.Len(t, book.Buy, 1)
	require.Equal(t, uint32(1), book.Buy[0].Sequence)
	require.Len(t, book.Sell, 1)
	require.Equal(t, uint32(3), book.Sell[0].Sequence)
}

func TestClient_PartialPaymentWarnings(t *testing.T) {
	tests := []struct {
		name      string
		req       interfaces.Request
		response  map[string]any
		wantWarn  bool
		wantCount int
	}{
		{
			name: "tx partial payment attaches warning 2001",
			req:  &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000001"},
			response: map[string]any{
				"status": "success", "type": "response",
				"result": map[string]any{
					"validated": true,
					"tx_json":   map[string]any{"TransactionType": "Payment", "Flags": transaction.TfPartialPayment, "DeliverMax": "1000"},
					"meta":      map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "500"},
				},
			},
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name: "tx equal delivered_amount has no warning",
			req:  &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000002"},
			response: map[string]any{
				"status": "success", "type": "response",
				"result": map[string]any{
					"validated": true,
					"tx_json":   map[string]any{"TransactionType": "Payment", "Flags": transaction.TfPartialPayment, "DeliverMax": "1000"},
					"meta":      map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "1000"},
				},
			},
			wantWarn:  false,
			wantCount: 0,
		},
		{
			name: "account_tx partial payment attaches warning 2001",
			req:  &account.TransactionsRequest{Account: "rAcc"},
			response: map[string]any{
				"status": "success", "type": "response",
				"result": map[string]any{
					"account": "rAcc",
					"transactions": []any{map[string]any{
						"validated": true,
						"tx_json":   map[string]any{"TransactionType": "Payment", "Flags": transaction.TfPartialPayment, "Amount": "1000"},
						"meta":      map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "unavailable"},
					}},
				},
			},
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name: "transaction_entry v2 meta partial payment attaches warning 2001",
			req:  &transactions.EntryRequest{TxHash: "0000000000000000000000000000000000000000000000000000000000000003", LedgerIndex: common.Validated},
			response: map[string]any{
				"status": "success", "type": "response",
				"result": map[string]any{
					"validated": true,
					"tx_json":   map[string]any{"TransactionType": "Payment", "Flags": transaction.TfPartialPayment, "DeliverMax": "1000"},
					"meta":      map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "250"},
				},
			},
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name: "transaction_entry v1 metadata partial payment attaches warning 2001",
			req:  &transactions.EntryRequest{TxHash: "0000000000000000000000000000000000000000000000000000000000000003", LedgerIndex: common.Validated},
			response: map[string]any{
				"status": "success", "type": "response",
				"result": map[string]any{
					"validated": true,
					"tx_json":   map[string]any{"TransactionType": "Payment", "Flags": transaction.TfPartialPayment, "Amount": "1000"},
					"metadata":  map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "250"},
				},
			},
			wantWarn:  true,
			wantCount: 1,
		},
		{
			name: "Clio warning 2001 does not suppress partial payment warning",
			req:  &transactions.TxRequest{Transaction: "0000000000000000000000000000000000000000000000000000000000000004"},
			response: map[string]any{
				"status": "success", "type": "response",
				"warnings": []any{map[string]any{"id": 2001, "message": "This is a clio server. clio only serves validated data."}},
				"result": map[string]any{
					"validated": true,
					"tx_json":   map[string]any{"TransactionType": "Payment", "Flags": transaction.TfPartialPayment, "Amount": "1000"},
					"meta":      map[string]any{"TransactionResult": "tesSUCCESS", "delivered_amount": "250"},
				},
			},
			wantWarn:  true,
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl, _ := setupSequencedWSClient(t, []map[string]any{tt.response})
			resp, err := cl.Request(tt.req)
			require.NoError(t, err)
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

func TestClient_TypedNilRequests(t *testing.T) {
	cl := NewClient(*NewClientConfig())
	var (
		nilLines    *account.LinesRequest
		nilChannels *account.ChannelsRequest
	)
	_, err := cl.Request(nil)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.Request(nilLines)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.Request(nilChannels)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.GetNFTInfo(nil)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.RequestAll(context.Background(), nilLines, nil)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.RequestNextPage(context.Background(), nilLines, &ClientResponse{Result: map[string]any{"marker": "m1"}})
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.GetTransaction(nil)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.GetTransactionEntry(nil)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
	_, err = cl.GetAccountTransactions(nil)
	require.ErrorIs(t, err, ErrInvalidRequestPayload)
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

		cl, _ := setupSequencedWSClient(t, []map[string]any{
			{"status": "error", "type": "response", "error": actNotFound},
			{"status": "success", "type": "response", "result": map[string]any{"account_data": map[string]any{"Balance": "1000000000"}}},
		})

		res, err := cl.FundWalletWithOptions(context.Background(), nil, &FundWalletOptions{
			Amount:         "1000",
			FaucetHost:     strings.TrimPrefix(faucetSrv.URL, "http://"),
			FaucetProtocol: "http",
			UsageContext:   "ws-test",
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
		require.Equal(t, "ws-test", faucetReq["usageContext"])
	})

	t.Run("existing wallet increases balance via provider", func(t *testing.T) {
		cl, _ := setupSequencedWSClient(
			t,
			[]map[string]any{
				{"status": "success", "type": "response", "result": map[string]any{"account_data": map[string]any{"Balance": "2000000"}}},
				{"status": "success", "type": "response", "result": map[string]any{"account_data": map[string]any{"Balance": "52000000"}}},
			},
			func(c ClientConfig) ClientConfig {
				return c.WithFaucetProvider(&mockFaucetProvider{})
			},
		)

		w := &wallet.Wallet{ClassicAddress: types.Address("rExisting")}
		res, err := cl.FundWalletWithOptions(context.Background(), w, nil)
		require.NoError(t, err)
		require.Equal(t, w, res.Wallet)
		require.Equal(t, "52", res.Balance)
	})

	t.Run("disconnected client returns ErrNotConnected without calling faucet", func(t *testing.T) {
		var faucetCalls atomic.Int32
		faucetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			faucetCalls.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(faucetSrv.Close)

		cl := NewClient(NewClientConfig().WithHost("ws://127.0.0.1:1"))
		res, err := cl.FundWalletWithOptions(context.Background(), nil, &FundWalletOptions{
			FaucetHost:     strings.TrimPrefix(faucetSrv.URL, "http://"),
			FaucetProtocol: "http",
			HTTPClient:     faucetSrv.Client(),
		})
		require.ErrorIs(t, err, ErrNotConnected)
		require.Nil(t, res)
		require.Zero(t, faucetCalls.Load())
	})

	t.Run("legacy faucet provider rejects custom options including FaucetHost without network calls", func(t *testing.T) {
		cl, captured := setupSequencedWSClient(t, nil, func(c ClientConfig) ClientConfig {
			return c.WithFaucetProvider(&mockFaucetProvider{})
		})
		for _, opts := range []*FundWalletOptions{
			{Amount: "100"},
			{FaucetHost: "override.example.com", Amount: "100"},
		} {
			res, err := cl.FundWalletWithOptions(context.Background(), &wallet.Wallet{ClassicAddress: types.Address("rExisting")}, opts)
			require.ErrorIs(t, err, ErrUnsupportedFaucetOptions)
			require.Nil(t, res)
		}
		require.Empty(t, captured())
	})

	t.Run("invalid built-in faucet options fail before ledger reads", func(t *testing.T) {
		cl, captured := setupSequencedWSClient(t, nil)
		res, err := cl.FundWalletWithOptions(context.Background(), &wallet.Wallet{ClassicAddress: types.Address("rExisting")}, &FundWalletOptions{
			FaucetHost: "https://invalid.example",
		})
		require.ErrorIs(t, err, faucet.ErrInvalidFaucetHost)
		require.Nil(t, res)
		require.Empty(t, captured())
	})
}
