package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	account "github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	requests "github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/rpc/testutil"
	rpctypes "github.com/XRPLF/xrpl-go/xrpl/rpc/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient(t *testing.T) {
	t.Run("Set config with valid port + ip", func(t *testing.T) {
		cfg, _ := NewClientConfig("url")

		jsonRpcClient := NewClient(cfg)

		assert.Same(t, cfg, jsonRpcClient.cfg)
		networkID, buildVersion := jsonRpcClient.NetworkIdentity()
		assert.Nil(t, networkID)
		assert.Empty(t, buildVersion)
		assert.False(t, jsonRpcClient.identity.ready)
		assert.Nil(t, jsonRpcClient.identity.discovering)
	})
}

func TestClient_Request(t *testing.T) {
	t.Run("SendRequest - Check headers and URL", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}
		var capturedRequest *http.Request

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			capturedRequest = req
			return testutil.MockResponse(`{}`, 200, mc)(req)
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, err = jsonRpcClient.Request(req)

		assert.NotNil(t, capturedRequest)
		require.NoError(t, err)
		assert.Equal(t, "POST", capturedRequest.Method)
		assert.Equal(t, "http://testnode/", capturedRequest.URL.String())
		assert.Equal(t, "application/json", capturedRequest.Header.Get("Content-Type"))
	})

	t.Run("SendRequest - successful response", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account:            "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
			DestinationAccount: "rnZvsWuLem5Ha46AZs61jLWR9R5esinkG3",
			LedgerIndex:        common.Validated,
		}

		response := `{
			"result": {
			  "account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			  "channels": [
				{
					"account":             "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
					"amount":              "1000",
					"balance":             "0",
					"channel_id":          "C7F634794B79DB40E87179A9D1BF05D05797AE7E92DF8E93FD6656E8C4BE3AE7",
					"destination_account": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
					"public_key":          "aBR7mdD75Ycs8DRhMgQ4EMUEmBArF8SEh1hfjrT2V9DQTLNbJVqw",
					"public_key_hex":      "03CFD18E689434F032A4E84C63E2A3A6472D684EAF4FD52CA67742F3E24BAE81B2",
					"settle_delay":        60
				}
			  ],
			  "ledger_hash": "1EDBBA3C793863366DF5B31C2174B6B5E6DF6DB89A7212B86838489148E2A581",
			  "ledger_index": 71766314,
			  "validated": true
			},
			"warning": "none",
			"warnings":
			[{
				"id": 1,
				"message": "message"
			}]
		  }`

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = testutil.MockResponse(response, 200, mc)

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		xrplResponse, err := jsonRpcClient.Request(req)

		expectedXrplResponse := &Response{
			Result: AnyJSON{
				"account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"channels": []any{
					map[string]any{
						"account":             "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
						"amount":              "1000",
						"balance":             "0",
						"channel_id":          "C7F634794B79DB40E87179A9D1BF05D05797AE7E92DF8E93FD6656E8C4BE3AE7",
						"destination_account": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
						"public_key":          "aBR7mdD75Ycs8DRhMgQ4EMUEmBArF8SEh1hfjrT2V9DQTLNbJVqw",
						"public_key_hex":      "03CFD18E689434F032A4E84C63E2A3A6472D684EAF4FD52CA67742F3E24BAE81B2",
						"settle_delay":        json.Number("60"),
					},
				},
				"ledger_hash":  "1EDBBA3C793863366DF5B31C2174B6B5E6DF6DB89A7212B86838489148E2A581",
				"ledger_index": json.Number("71766314"),
				"validated":    true,
			},
			Warning: "none",
			Warnings: []XRPLResponseWarning{
				{
					ID:      1,
					Message: "message",
				},
			},
		}

		var channelsResponse account.ChannelsResponse
		_ = xrplResponse.GetResult(&channelsResponse)

		expected := &account.ChannelsResponse{
			Account:     "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			LedgerIndex: 71766314,
			LedgerHash:  "1EDBBA3C793863366DF5B31C2174B6B5E6DF6DB89A7212B86838489148E2A581",
		}

		require.NoError(t, err)

		assert.Equal(t, expectedXrplResponse, xrplResponse)

		assert.Equal(t, expected.Account, channelsResponse.Account)
		assert.Equal(t, expected.LedgerIndex, channelsResponse.LedgerIndex)
		assert.Equal(t, expected.LedgerHash, channelsResponse.LedgerHash)
	})

	t.Run("SendRequest - error response", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}
		response := `{
			"result": {
				"error": "ledgerIndexMalformed",
				"request": {
					"account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
					"command": "account_info",
					"ledger_index": "-",
					"strict": true
				},
				"status": "error"
			}
		}`

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = testutil.MockResponse(response, 200, mc)

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, err = jsonRpcClient.Request(req)

		assert.EqualError(t, err, "ledgerIndexMalformed")
	})

	t.Run("SendRequest - response over max size", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = testutil.MockResponse("RandomRandomRandom", 200, mc)

		cfg, err := NewClientConfig(
			"http://testnode/",
			WithHTTPClient(mc),
			WithMaxResponseSize(10),
		)
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, err = jsonRpcClient.Request(req)

		assert.ErrorIs(t, err, ErrResponseTooLarge)
	})

	t.Run("SendRequest - 503 response", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}
		response := `Service Unavailable`

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			mc.RequestCount++
			return testutil.MockResponse(response, 503, mc)(req)
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithRetryDelay(0))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, err = jsonRpcClient.Request(req)

		// Check that 3 extra requests were made
		assert.Equal(t, 4, mc.RequestCount)
		assert.EqualError(t, err, "Server is overloaded, rate limit exceeded")
	})

	t.Run("SendRequest - 503 response successfully resolves", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}
		sucessResponse := `{
			"result": {
			  "account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			  "ledger_hash": "27F530E5C93ED5C13994812787C1ED073C822BAEC7597964608F2C049C2ACD2D",
			  "ledger_index": 71766343
				}
			}`

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			if mc.RequestCount < 3 {
				// Return 503 response for the first three requests
				mc.RequestCount++
				return testutil.MockResponse(`Service Unavailable`, 503, mc)(req)
			}
			// Return 200 response for the fourth request
			return testutil.MockResponse(sucessResponse, 200, mc)(req)
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithRetryDelay(0))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		xrplResponse, err := jsonRpcClient.Request(req)

		var channelsResponse account.ChannelsResponse
		_ = xrplResponse.GetResult(&channelsResponse)

		expected := &account.ChannelsResponse{
			Account:     "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			LedgerIndex: 71766343,
			LedgerHash:  "27F530E5C93ED5C13994812787C1ED073C822BAEC7597964608F2C049C2ACD2D",
		}

		// Check that only 2 extra requests were made
		assert.Equal(t, 3, mc.RequestCount)

		require.NoError(t, err)
		assert.Equal(t, expected.Account, channelsResponse.Account)
		assert.Equal(t, expected.LedgerIndex, channelsResponse.LedgerIndex)
		assert.Equal(t, expected.LedgerHash, channelsResponse.LedgerHash)
	})

	t.Run("SendRequest - returns ClientError when HTTPClient returns (nil, nil)", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(_ *http.Request) (*http.Response, error) {
			return nil, nil
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, err = jsonRpcClient.Request(req)

		var cerr *ClientError
		require.ErrorAs(t, err, &cerr)
		assert.Equal(t, "nil response from server", cerr.ErrorString)
	})

	t.Run("SendRequest - request body is rebuilt on every retry", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}

		var bodiesSeen [][]byte
		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(req.Body)
			bodiesSeen = append(bodiesSeen, b)
			mc.RequestCount++
			return testutil.MockResponse(`Service Unavailable`, 503, mc)(req)
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithRetryDelay(0))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, _ = jsonRpcClient.Request(req)

		require.Equal(t, 4, mc.RequestCount)
		require.Len(t, bodiesSeen, 4)
		require.NotEmpty(t, bodiesSeen[0], "first attempt body should be non-empty")
		for i := 1; i < len(bodiesSeen); i++ {
			assert.Equal(t, bodiesSeen[0], bodiesSeen[i], "attempt %d should resend the same body", i+1)
		}
	})

	t.Run("SendRequest - 503 response bodies are closed between retries", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}

		var closes int
		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(_ *http.Request) (*http.Response, error) {
			mc.RequestCount++
			return &http.Response{
				StatusCode: 503,
				Body: &countingReadCloser{
					Reader:    bytes.NewReader([]byte(`Service Unavailable`)),
					closeFunc: func() { closes++ },
				},
			}, nil
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithRetryDelay(0))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, _ = jsonRpcClient.Request(req)

		assert.Equal(t, 4, mc.RequestCount)
		assert.Equal(t, 4, closes, "Body.Close should be called once per 503 attempt")
	})

	t.Run("SendRequest - timeout", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}

		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithTimeout(time.Millisecond))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		_, err = jsonRpcClient.Request(req)

		require.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("SendRequest - RequestContext cancel during retry backoff", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			req := &account.ChannelsRequest{
				Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
			}

			mc := &testutil.JSONRPCMockClient{}
			mc.DoFunc = func(req *http.Request) (*http.Response, error) {
				mc.RequestCount++
				return testutil.MockResponse(`Service Unavailable`, 503, mc)(req)
			}

			cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithRetryDelay(time.Hour))
			require.NoError(t, err)

			jsonRpcClient := NewClient(cfg)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			done := make(chan error, 1)
			go func() {
				_, err := jsonRpcClient.RequestContext(ctx, req)
				done <- err
			}()

			synctest.Wait()
			require.Equal(t, 1, mc.RequestCount)

			canceledAt := time.Now()
			cancel()
			require.ErrorIs(t, <-done, context.Canceled)
			require.Equal(t, canceledAt, time.Now(), "cancellation must interrupt the retry backoff")
			require.Equal(t, 1, mc.RequestCount, "cancellation must not start another HTTP attempt")
		})
	})

	t.Run("SendRequest - RequestContext cancel while reading response body", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account: "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
		}

		responseReturned := make(chan struct{})
		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(req *http.Request) (*http.Response, error) {
			body, bodyWriter := io.Pipe()
			go func() {
				<-req.Context().Done()
				_ = bodyWriter.CloseWithError(errors.New("body read failed"))
			}()
			close(responseReturned)
			return &http.Response{StatusCode: 200, Body: body}, nil
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc), WithTimeout(time.Minute))
		require.NoError(t, err)

		jsonRpcClient := NewClient(cfg)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		done := make(chan error, 1)
		go func() {
			_, err := jsonRpcClient.RequestContext(ctx, req)
			done <- err
		}()

		select {
		case <-responseReturned:
		case err := <-done:
			t.Fatalf("request returned before the response body was read: %v", err)
		case <-time.After(time.Second):
			t.Fatal("HTTP attempt did not start")
		}
		cancel()

		select {
		case err := <-done:
			require.ErrorIs(t, err, context.Canceled)
		case <-time.After(time.Second):
			t.Fatal("request did not return after cancellation")
		}
	})
	t.Run("SendRequest - rejects nil, typed nil, and non-object requests before I/O", func(t *testing.T) {
		mc := &testutil.JSONRPCMockClient{}
		mc.DoFunc = func(*http.Request) (*http.Response, error) {
			t.Fatal("unexpected HTTP call for invalid request payload")
			return nil, nil
		}

		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
		require.NoError(t, err)
		jsonRpcClient := NewClient(cfg)

		var typedNil *account.ChannelsRequest
		tests := []struct {
			name string
			req  XRPLRequest
		}{
			{name: "nil interface", req: nil},
			{name: "typed nil request", req: typedNil},
			{name: "non-object JSON payload", req: &scalarJSONRequest{}},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				_, err := jsonRpcClient.Request(tc.req)
				require.ErrorIs(t, err, ErrInvalidRequestPayload)

				_, err = jsonRpcClient.RequestContext(context.Background(), tc.req)
				require.ErrorIs(t, err, ErrInvalidRequestPayload)
			})
		}
	})
}

type scalarJSONRequest struct {
	common.BaseRequest
}

func (scalarJSONRequest) Method() string               { return "bad" }
func (scalarJSONRequest) Validate() error              { return nil }
func (scalarJSONRequest) MarshalJSON() ([]byte, error) { return []byte("42"), nil }

func TestClient_SubmitTxBlob(t *testing.T) {
	// We'll run two sets of subtests: one for SubmitTxBlob and one for SubmitTx.
	tests := []struct {
		name         string
		mockResponse string
		txBlob       string
		expectError  error
		expectResult *requests.SubmitResponse
	}{
		{
			name: "success",
			mockResponse: `{
					"result": {
						"engine_result": "tesSUCCESS",
						"engine_result_code": 0,
						"engine_result_message": "The transaction was applied.",
						"tx_blob": "1200002280000000240000000361D4838D7EA4C6800000000000000000000000000055534400000000004B4E9C06F24296074F7BC48F92A97916C6DC5EA968400000000000000A732103AB40A0490F9B7ED8DF29D246BF2D6269820A0EE7742ACDD457BEA7C7D0931EDB74473045022100D184EB4AE5956FF600E7536EE459345C7BBCF097A84CC61A93B9AF7197EDB98702201CEA8009B7BEEBAA2AACC0359B41C427C1C5B550A4CA4B80CF2174AF2D6D5DCE81144B4E9C06F24296074F7BC48F92A97916C6DC5EA983143E9D4A2B8AA0780F682D136F7A56D6724EF53754"
					},
					"status": "success",
					"type": "response"
				}`,
			txBlob:      "1200002280000000240000000361D4838D7EA4C6800000000000000000000000000055534400000000004B4E9C06F24296074F7BC48F92A97916C6DC5EA968400000000000000A732103AB40A0490F9B7ED8DF29D246BF2D6269820A0EE7742ACDD457BEA7C7D0931EDB74473045022100D184EB4AE5956FF600E7536EE459345C7BBCF097A84CC61A93B9AF7197EDB98702201CEA8009B7BEEBAA2AACC0359B41C427C1C5B550A4CA4B80CF2174AF2D6D5DCE81144B4E9C06F24296074F7BC48F92A97916C6DC5EA983143E9D4A2B8AA0780F682D136F7A56D6724EF53754",
			expectError: nil,
			expectResult: &requests.SubmitResponse{
				EngineResult:        "tesSUCCESS",
				EngineResultCode:    0,
				EngineResultMessage: "The transaction was applied.",
			},
		},
		{
			name:        "missing signature",
			txBlob:      "1200002280000000240000000361D4838D7EA4C6800000000000000000000000000055534400000000004B4E9C06F24296074F7BC48F92A97916C6DC5EA968400000000000000A70",
			expectError: errors.New("ReadField error: parser out of bounds"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup the mock HTTP client.
			mc := &testutil.JSONRPCMockClient{}
			if tt.mockResponse != "" {
				mc.DoFunc = testutil.MockResponse(tt.mockResponse, 200, mc)
			}

			cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
			require.NoError(t, err)

			jsonRpcClient := NewClient(cfg)

			response, err := jsonRpcClient.SubmitTxBlob(tt.txBlob, false)
			if tt.expectError != nil {
				require.Error(t, err)
				assert.Equal(t, tt.expectError.Error(), err.Error())
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expectResult.EngineResult, response.EngineResult)
			assert.Equal(t, tt.expectResult.EngineResultCode, response.EngineResultCode)
			assert.Equal(t, tt.expectResult.EngineResultMessage, response.EngineResultMessage)
		})
	}
}

func TestClient_SubmitTx(t *testing.T) {
	tests := []struct {
		name         string
		mockResponse string
		tx           map[string]any
		opts         *rpctypes.SubmitOptions
		expectError  error
		expectResult *requests.SubmitResponse
	}{
		{
			name: "pass - tx already signed",
			mockResponse: `{
		"result": {
			"engine_result": "tesSUCCESS",
			"engine_result_code": 0,
			"engine_result_message": "The transaction was applied.",
			"tx_blob": "dummyBlob"
		},
		"status": "success",
		"type": "response"
	}`,
			tx: map[string]any{
				"Account":         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"Destination":     "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
				"Fee":             "10",
				"TransactionType": "Payment",
				"SigningPubKey":   "03AB40A0490F9B7ED8DF29D246BF2D6269820A0EE7742ACDD457BEA7C7D0931EDB",
				"TxnSignature":    "3045022100D184EB4AE5956FF600E7536EE459345C7BBCF097A84CC61A93B9AF7197EDB98702201CEA8009B7BEEBAA2AACC0359B41C427C1C5B550A4CA4B80CF2174AF2D6D5DCE",
				"Sequence":        uint32(359),
			},
			opts: &rpctypes.SubmitOptions{
				Autofill: false,
				FailHard: false,
			},
			expectError: nil,
			expectResult: &requests.SubmitResponse{
				EngineResult:        "tesSUCCESS",
				EngineResultCode:    0,
				EngineResultMessage: "The transaction was applied.",
			},
		},
		{
			name: "fail - no wallet provided for unsigned tx",
			tx: map[string]any{
				"Account":         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"Destination":     "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
				"Fee":             "10",
				"TransactionType": "Payment",
				"Sequence":        uint32(359),
			},
			opts:        &rpctypes.SubmitOptions{},
			expectError: ErrMissingWallet,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := &testutil.JSONRPCMockClient{}
			if tt.mockResponse != "" {
				mc.DoFunc = testutil.MockResponse(tt.mockResponse, 200, mc)
			}

			cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
			require.NoError(t, err)
			jsonRpcClient := NewClient(cfg)

			response, err := jsonRpcClient.SubmitTx(tt.tx, tt.opts)
			if tt.expectError != nil {
				require.Error(t, err)
				assert.Equal(t, tt.expectError.Error(), err.Error())
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expectResult.EngineResult, response.EngineResult)
			assert.Equal(t, tt.expectResult.EngineResultCode, response.EngineResultCode)
			assert.Equal(t, tt.expectResult.EngineResultMessage, response.EngineResultMessage)
		})
	}
}

func TestClient_SubmitMultisigned(t *testing.T) {
	tests := []struct {
		name         string
		mockResponse string
		txBlob       string
		expectError  error
		expectResult *requests.SubmitResponse
	}{
		{
			name: "fail - single-signed blob is not multisigned",
			mockResponse: `{
				"result": {
					"engine_result": "tesSUCCESS",
					"engine_result_code": 0,
					"engine_result_message": "The transaction was applied.",
					"tx_blob": "1200002280000000240000000361D4838D7EA4C6800000000000000000000000000055534400000000004B4E9C06F24296074F7BC48F92A97916C6DC5EA968400000000000000A732103AB40A0490F9B7ED8DF29D246BF2D6269820A0EE7742ACDD457BEA7C7D0931EDB74473045022100D184EB4AE5956FF600E7536EE459345C7BBCF097A84CC61A93B9AF7197EDB98702201CEA8009B7BEEBAA2AACC0359B41C427C1C5B550A4CA4B80CF2174AF2D6D5DCE81144B4E9C06F24296074F7BC48F92A97916C6DC5EA983143E9D4A2B8AA0780F682D136F7A56D6724EF53754",
					"tx_json": {
						"Account": "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93",
						"Fee": "10",
						"Flags": 2147483648,
						"Sequence": 4,
						"SigningPubKey": "",
						"TransactionType": "Payment",
						"TxnSignature": "3045022100D184EB4AE5956FF600E7536EE459345C7BBCF097A84CC61A93B9AF7197EDB98702201CEA8009B7BEEBAA2AACC0359B41C427C1C5B550A4CA4B80CF2174AF2D6D5DCE",
						"hash": "4D5D90890F8D49519E4151938601EF3D0B30B16CD6A519D9C99102C9FA77F7E0"
					}
				},
				"status": "success",
				"type": "response"
			}`,
			txBlob:      "1200002280000000240000000361D4838D7EA4C6800000000000000000000000000055534400000000004B4E9C06F24296074F7BC48F92A97916C6DC5EA968400000000000000A732103AB40A0490F9B7ED8DF29D246BF2D6269820A0EE7742ACDD457BEA7C7D0931EDB74473045022100D184EB4AE5956FF600E7536EE459345C7BBCF097A84CC61A93B9AF7197EDB98702201CEA8009B7BEEBAA2AACC0359B41C427C1C5B550A4CA4B80CF2174AF2D6D5DCE81144B4E9C06F24296074F7BC48F92A97916C6DC5EA983143E9D4A2B8AA0780F682D136F7A56D6724EF53754",
			expectError: ErrSignerDataIsEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := &testutil.JSONRPCMockClient{}
			if tt.mockResponse != "" {
				mc.DoFunc = testutil.MockResponse(tt.mockResponse, 200, mc)
			}

			cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mc))
			require.NoError(t, err)

			jsonRpcClient := NewClient(cfg)

			response, err := jsonRpcClient.SubmitMultisigned(tt.txBlob, false)

			if tt.expectError != nil {
				require.Error(t, err)
				require.Equal(t, tt.expectError.Error(), err.Error())
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expectResult.EngineResult, response.EngineResult)
			require.Equal(t, tt.expectResult.EngineResultCode, response.EngineResultCode)
			require.Equal(t, tt.expectResult.EngineResultMessage, response.EngineResultMessage)
		})
	}
}

func TestClient_Autofill(t *testing.T) {
	tests := []struct {
		name        string
		tx          transaction.FlatTransaction
		expectedTx  transaction.FlatTransaction
		expectedErr error
	}{
		{
			name: "fail - missing TransactionType",
			tx: transaction.FlatTransaction{
				"Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
			},
			expectedErr: transaction.ErrTransactionTypeMissing,
		},
		{
			name: "fail - invalid Flags type",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "AccountSet",
				"Flags":           "abc",
			},
			expectedErr: transaction.ErrInvalidFlagsValue,
		},
		{
			name: "pass - missing Flags defaults to uint32(0)",
			tx: transaction.FlatTransaction{
				"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType":    "AccountSet",
				"Sequence":           uint32(42),
				"Fee":                "10",
				"LastLedgerSequence": uint32(100),
			},
			expectedTx: transaction.FlatTransaction{
				"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType":    "AccountSet",
				"Flags":              uint32(0),
				"Sequence":           uint32(42),
				"Fee":                "10",
				"LastLedgerSequence": uint32(100),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl := setupTestRPCClientForAutofill(t, nil)
			err := cl.Autofill(&tt.tx)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expectedTx, tt.tx)
		})
	}
}

func TestClient_AutofillChecksAccountDeleteBlockersForStringAddress(t *testing.T) {
	const (
		classicAddress  = "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"
		xAddress        = "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ"
		blockerResponse = `{"result":{"account_objects":[{}]}}`
	)

	tests := []struct {
		name    string
		account any
	}{
		{name: "plain string", account: classicAddress},
		{name: "named X-address", account: types.Address(xAddress)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := transaction.FlatTransaction{
				"Account":            tt.account,
				"TransactionType":    transaction.AccountDeleteTx.String(),
				"Sequence":           uint32(1),
				"Fee":                "10",
				"LastLedgerSequence": uint32(100),
			}
			cl := setupTestRPCClientForAutofill(t, []string{blockerResponse})

			err := cl.Autofill(&tx)

			require.ErrorIs(t, err, ErrAccountCannotBeDeleted)
			require.Equal(t, tt.account, tx["Account"])
		})
	}
}

func TestClientCalculateFeeForNamedTransactionType(t *testing.T) {
	cl := setupTestRPCClientForAutofill(t, []string{
		`{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1}}}`,
		`{"result":{"state":{"validated_ledger":{"reserve_inc":2000000}}}}`,
	})
	tx := transaction.FlatTransaction{"TransactionType": transaction.AccountDeleteTx}

	require.NoError(t, cl.calculateFeePerTransactionType(context.Background(), &tx, 0))
	require.Equal(t, "2000000", tx["Fee"])
}

func TestClient_autofillRawTransactions(t *testing.T) {
	companionInner := func(networkID uint32) map[string]any {
		inner := map[string]any{
			"TransactionType": "Payment",
			"Account":         "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
			"Destination":     "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
			"Amount":          "1000000",
			"Flags":           uint32(types.TfInnerBatchTxn),
			"TicketSequence":  uint32(99),
		}
		if networkID > 1024 {
			inner["NetworkID"] = networkID
		}
		return map[string]any{"RawTransaction": inner}
	}
	companionInnerAutofilled := func(networkID uint32) map[string]any {
		wrapper := companionInner(networkID)
		inner := wrapper["RawTransaction"].(map[string]any)
		inner["Fee"] = "0"
		inner["SigningPubKey"] = ""
		return wrapper
	}

	tests := []struct {
		name          string
		tx            transaction.FlatTransaction
		mockResponses []string
		networkID     uint32
		expectedTx    transaction.FlatTransaction
		expectedErr   error
	}{
		{
			name: "pass - valid Batch autofill with ticketed companion",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{
				`{
					"result": {
						"account_data": {
							"Sequence": 42
						}
					}
				}`,
			},
			networkID: 0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Fee":             "0",
							"SigningPubKey":   "",
							"Sequence":        uint32(43), // 42 + 1 since same account
						},
					},
					companionInnerAutofilled(0),
				},
			},
			expectedErr: nil,
		},
		{
			name: "pass - multiple transactions with different accounts",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
						},
					},
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Destination":     "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Amount":          "2000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
						},
					},
				},
			},
			mockResponses: []string{
				`{
					"result": {
						"account_data": {
							"Sequence": 42
						}
					}
				}`,
				`{
					"result": {
						"account_data": {
							"Sequence": 100
						}
					}
				}`,
			},
			networkID: 0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Fee":             "0",
							"SigningPubKey":   "",
							"Sequence":        uint32(43), // 42 + 1 since same account
						},
					},
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Destination":     "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Amount":          "2000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Fee":             "0",
							"SigningPubKey":   "",
							"Sequence":        uint32(100), // Different account, use actual sequence
						},
					},
				},
			},
			expectedErr: nil,
		},
		{
			name: "pass - transaction with TicketSequence - no Sequence needed",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"TicketSequence":  uint32(100),
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{}, // No API calls needed
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"TicketSequence":  uint32(100),
							"Fee":             "0",
							"SigningPubKey":   "",
						},
					},
					companionInnerAutofilled(0),
				},
			},
			expectedErr: nil,
		},
		// Error cases
		{
			name: "pass - inner NetworkID matches client NetworkID and outer NetworkID",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(2000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"NetworkID":       uint32(2000),
							"TicketSequence":  uint32(7),
						},
					},
					companionInner(2000),
				},
			},
			mockResponses: []string{
				`{
					"result": {
						"info": {
							"build_version": "1.12.0"
						}
					}
				}`,
			},
			networkID: uint32(2000),
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(2000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"NetworkID":       uint32(2000),
							"TicketSequence":  uint32(7),
							"Fee":             "0",
							"SigningPubKey":   "",
						},
					},
					companionInnerAutofilled(2000),
				},
			},
			expectedErr: nil,
		},
		{
			name: "fail - inner NetworkID does not match client NetworkID",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(2000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"NetworkID":       uint32(2001),
						},
					},
				},
			},
			mockResponses: []string{},
			networkID:     uint32(2000),
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(2000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":     "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":          "1000000",
							"NetworkID":       uint32(2001),
						},
					},
				},
			},
			expectedErr: ErrNetworkIDFieldMismatch,
		},
		{
			name: "fail - inner NetworkID is not a uint32",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"NetworkID":       "2000",
						},
					},
				},
			},
			mockResponses: []string{},
			networkID:     uint32(2000),
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"NetworkID":       "2000",
						},
					},
				},
			},
			expectedErr: ErrNetworkIDFieldIsNotAUint32,
		},
		{
			name: "fail - outer NetworkID does not match client NetworkID",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(3000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"NetworkID":       uint32(2000),
						},
					},
				},
			},
			mockResponses: []string{},
			networkID:     uint32(2000),
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(3000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"NetworkID":       uint32(2000),
						},
					},
				},
			},
			expectedErr: ErrNetworkIDFieldMismatch,
		},
		{
			name: "fail - outer NetworkID does not match default client NetworkID",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(2000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"TicketSequence":  uint32(7),
						},
					},
				},
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       uint32(2000),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"TicketSequence":  uint32(7),
						},
					},
				},
			},
			expectedErr: ErrNetworkIDFieldMismatch,
		},
		{
			name: "fail - outer NetworkID is not a uint32",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       "2000",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"NetworkID":       uint32(2000),
						},
					},
				},
			},
			mockResponses: []string{},
			networkID:     uint32(2000),
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"NetworkID":       "2000",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"NetworkID":       uint32(2000),
						},
					},
				},
			},
			expectedErr: ErrNetworkIDFieldIsNotAUint32,
		},
		{
			name: "fail - RawTransactions field not an array",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": "not_an_array",
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": "not_an_array",
			},
			expectedErr: ErrRawTransactionsFieldIsNotAnArray,
		},
		{
			name: "fail - RawTransaction field not an object",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": "not_an_object",
					},
				},
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": "not_an_object",
					},
				},
			},
			expectedErr: ErrRawTransactionFieldIsNotAnObject,
		},
		{
			name: "pass - preserves inner LastLedgerSequence",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType":    "Payment",
							"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":        "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":             "1000000",
							"Flags":              uint32(types.TfInnerBatchTxn),
							"LastLedgerSequence": uint32(1000),
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{
				`{
					"result": {
						"account_data": {
							"Sequence": 42
						}
					}
				}`,
			},
			networkID: 0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType":    "Payment",
							"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Destination":        "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Amount":             "1000000",
							"Flags":              uint32(types.TfInnerBatchTxn),
							"Fee":                "0",
							"SigningPubKey":      "",
							"Sequence":           uint32(43),
							"LastLedgerSequence": uint32(1000),
						},
					},
					companionInnerAutofilled(0),
				},
			},
			expectedErr: nil,
		},
		{
			name: "fail - Fee field set to non-zero value - error",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Fee":             "10",
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Fee":             "10",
						},
					},
					companionInner(0),
				},
			},
			expectedErr: types.ErrBatchInnerTransactionInvalid,
		},
		{
			name: "fail - SigningPubKey field set to non-empty value - error",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"SigningPubKey":   "03ABC123",
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"SigningPubKey":   "03ABC123",
						},
					},
					companionInner(0),
				},
			},
			expectedErr: ErrSigningPubKeyFieldMustBeEmpty,
		},
		{
			name: "fail - TxnSignature field present - error",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"TxnSignature":    "304502",
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"TxnSignature":    "304502",
						},
					},
					companionInner(0),
				},
			},
			expectedErr: ErrTxnSignatureFieldMustBeEmpty,
		},
		{
			name: "fail - Signers field present - error",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Signers":         []any{},
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Signers":         []any{},
						},
					},
					companionInner(0),
				},
			},
			expectedErr: ErrSignersFieldMustBeEmpty,
		},
		{
			name: "fail - Account field not a string - error",
			tx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         12345, // Invalid: not a string
							"Flags":           uint32(types.TfInnerBatchTxn),
						},
					},
					companionInner(0),
				},
			},
			mockResponses: []string{},
			networkID:     0,
			expectedTx: transaction.FlatTransaction{
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"TransactionType": "Batch",
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         12345,
							"Flags":           uint32(types.TfInnerBatchTxn),
						},
					},
					companionInner(0),
				},
			},
			expectedErr: ErrAccountFieldIsNotAString,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl := setupTestRPCClientForAutofill(t, tt.mockResponses)

			// Apply the policy once before this direct raw-transaction helper test.
			setTestNetworkIdentity(cl, new(tt.networkID), "1.12.0")
			identity, err := cl.networkIdentity()
			if err == nil {
				err = clientinternal.ApplyNetworkIDPolicy(tt.tx, identity)
			}
			if err == nil {
				err = cl.autofillRawTransactions(context.Background(), &tt.tx)
			}

			if tt.expectedErr != nil {
				require.Error(t, err)

				// Check error type and message
				switch expectedErr := tt.expectedErr.(type) {
				case *ClientError:
					if clientErr, ok := err.(*ClientError); ok {
						require.Equal(t, expectedErr.ErrorString, clientErr.ErrorString)
					} else {
						t.Errorf("Expected ClientError, but got %T", err)
					}
				default:
					require.ErrorIs(t, err, tt.expectedErr)
				}
				require.Equal(t, tt.expectedTx, tt.tx)
				return
			}

			require.NoError(t, err)

			// Compare the resulting transaction
			if !reflect.DeepEqual(tt.expectedTx, tt.tx) {
				t.Errorf("Expected tx %+v, but got %+v", tt.expectedTx, tt.tx)

				// Detailed comparison for debugging
				if rawTxs, ok := tt.tx["RawTransactions"].([]map[string]any); ok {
					expectedRawTxs := tt.expectedTx["RawTransactions"].([]map[string]any)
					for i, rawTx := range rawTxs {
						if i < len(expectedRawTxs) {
							t.Logf("RawTransaction[%d] expected: %+v", i, expectedRawTxs[i]["RawTransaction"])
							t.Logf("RawTransaction[%d] actual:   %+v", i, rawTx["RawTransaction"])
						}
					}
				}
			}
		})
	}
}

// Helper function to setup test RPC client for autofill tests
func setupTestRPCClientForAutofill(t *testing.T, mockResponses []string) *Client {
	client, _ := setupTestRPCClientForAutofillWithRequestCount(t, mockResponses)
	return client
}

func setupTestRPCClientForAutofillWithRequestCount(t *testing.T, mockResponses []string) (*Client, func() int) {
	mc := &testutil.JSONRPCMockClient{}
	responseIndex := 0
	requestCount := 0

	mc.DoFunc = func(req *http.Request) (*http.Response, error) {
		requestCount++
		if responseIndex < len(mockResponses) {
			response := mockResponses[responseIndex]
			responseIndex++
			return testutil.MockResponse(response, 200, mc)(req)
		}
		// Default empty response if no more responses configured
		return testutil.MockResponse(`{"result": {}}`, 200, mc)(req)
	}

	cfg, err := NewClientConfig(
		"http://testnode/",
		WithHTTPClient(mc),
		WithNetworkIdentity(0, "1.12.0"),
	)
	require.NoError(t, err)
	return NewClient(cfg), func() int { return requestCount }
}

// mockFaucetProvider is a test double for common.FaucetProvider.
type mockFaucetProvider struct {
	err error
}

func (m *mockFaucetProvider) FundWallet(_ types.Address) error {
	return m.err
}

func TestClient_FundWallet(t *testing.T) {
	const testAddr = "rG1QQv2nh2gr7RCZ1P8YYcBUKCCN633jCn"
	prevMaxAttempts := fundWalletMaxAttempts
	prevPollInterval := fundWalletPollInterval
	fundWalletMaxAttempts = 3
	fundWalletPollInterval = time.Millisecond
	t.Cleanup(func() {
		fundWalletMaxAttempts = prevMaxAttempts
		fundWalletPollInterval = prevPollInterval
	})

	accountInfoResponse := func(balance string) string {
		return `{
			"result": {
				"account_data": {
					"Account": "` + testAddr + `",
					"Balance": "` + balance + `",
					"Flags": 0,
					"LedgerEntryType": "AccountRoot",
					"OwnerCount": 0
				}
			}
		}`
	}

	actNotFoundResponse := `{
		"result": {
			"error": "` + actNotFound + `",
			"status": "error"
		}
	}`
	ledgerIndexMalformedResponse := `{
		"result": {
			"error": "ledgerIndexMalformed",
			"status": "error"
		}
	}`

	tests := []struct {
		name        string
		address     types.Address
		faucetErr   error
		responses   []string
		expectedErr error
	}{
		{
			name:      "pass - new account funded successfully",
			address:   testAddr,
			faucetErr: nil,
			responses: []string{
				actNotFoundResponse,
				accountInfoResponse("1000000000"),
			},
			expectedErr: nil,
		},
		{
			name:      "pass - existing account balance increases",
			address:   testAddr,
			faucetErr: nil,
			responses: []string{
				accountInfoResponse("1000"),
				accountInfoResponse("1000"),
				accountInfoResponse("2000"),
			},
			expectedErr: nil,
		},
		{
			name:      "fail - balance never updates",
			address:   testAddr,
			faucetErr: nil,
			responses: []string{
				accountInfoResponse("1000"),
				accountInfoResponse("1000"),
				accountInfoResponse("1000"),
				accountInfoResponse("1000"),
			},
			expectedErr: ErrFundWalletBalanceNotUpdated,
		},
		{
			name:      "fail - polling balance error returns immediately",
			address:   testAddr,
			faucetErr: nil,
			responses: []string{
				accountInfoResponse("1000"),
				ledgerIndexMalformedResponse,
			},
			expectedErr: errors.New("ledgerIndexMalformed"),
		},
		{
			name:        "fail - faucet returns error",
			address:     testAddr,
			faucetErr:   errors.New("faucet unavailable"),
			responses:   []string{actNotFoundResponse},
			expectedErr: errors.New("faucet unavailable"),
		},
		{
			name:        "fail - missing classic address",
			address:     "",
			expectedErr: ErrCannotFundWalletWithoutClassicAddress,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := &testutil.JSONRPCMockClient{}
			callIdx := 0
			mc.DoFunc = func(req *http.Request) (*http.Response, error) {
				idx := callIdx
				callIdx++
				if idx < len(tt.responses) {
					return testutil.MockResponse(tt.responses[idx], 200, mc)(req)
				}
				return testutil.MockResponse(actNotFoundResponse, 200, mc)(req)
			}

			cfg, err := NewClientConfig(
				"http://testnode/",
				WithHTTPClient(mc),
				WithFaucetProvider(&mockFaucetProvider{err: tt.faucetErr}),
			)
			require.NoError(t, err)

			client := NewClient(cfg)
			w := &wallet.Wallet{ClassicAddress: tt.address}

			err = client.FundWallet(w)

			if tt.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tt.expectedErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

type countingReadCloser struct {
	io.Reader
	closeFunc func()
}

func (c *countingReadCloser) Close() error {
	c.closeFunc()
	return nil
}
