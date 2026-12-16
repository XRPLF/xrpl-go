package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	account "github.com/XRPLF/xrpl-go/xrpl/queries/account"
	"github.com/XRPLF/xrpl-go/xrpl/queries/amm"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	utility "github.com/XRPLF/xrpl-go/xrpl/queries/utility"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRequest(t *testing.T) {
	t.Run("Create request", func(t *testing.T) {
		req := &account.ChannelsRequest{
			Account:            "rLHmBn4fT92w4F6ViyYbjoizLTo83tHTHu",
			DestinationAccount: "rnZvsWuLem5Ha46AZs61jLWR9R5esinkG3",
			LedgerIndex:        common.Validated,
		}

		req.SetAPIVersion(req.APIVersion())

		expetedBody := Request{
			Method: "account_channels",
			Params: [1]any{req},
		}
		expectedRequestBytes, err := json.Marshal(expetedBody)
		require.NoError(t, err)

		byteRequest, err := createRequest(req)

		require.NoError(t, err)
		assert.JSONEq(t, string(expectedRequestBytes), string(byteRequest))
	})
	t.Run("Create account-only AMM request without empty assets", func(t *testing.T) {
		req := &amm.InfoRequest{
			AMMAccount: "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		}

		byteRequest, err := createRequest(req)

		require.NoError(t, err)
		const expected = `{"method":"amm_info","params":[{"api_version":2,"amm_account":"rE54zDvgnghAoPopCgvtiqWNq3dU5y836S"}]}`
		assert.JSONEq(t, expected, string(byteRequest))
	})

	t.Run("Create request - no parameters with using pointer declaration", func(t *testing.T) {
		req := &utility.RandomRequest{} // params sent in as zero value struct

		req.SetAPIVersion(req.APIVersion())

		expetedBody := Request{
			Method: req.Method(),
			Params: [1]any{req},
		}
		expectedRequestBytes, err := json.Marshal(expetedBody)
		require.NoError(t, err)

		byteRequest, err := createRequest(req)

		require.NoError(t, err)
		assert.JSONEq(t, string(expectedRequestBytes), string(byteRequest))
	})

	t.Run("Create request - no parameters with struct initialisation", func(t *testing.T) {
		req := &utility.RandomRequest{} // means params get set an empty object

		req.SetAPIVersion(req.APIVersion())

		expetedBody := Request{
			Method: req.Method(),
			Params: [1]any{req},
		}
		expectedRequestBytes, err := json.Marshal(expetedBody)
		require.NoError(t, err)

		byteRequest, err := createRequest(req)

		require.NoError(t, err)
		assert.JSONEq(t, string(expectedRequestBytes), string(byteRequest))
	})

	t.Run("Create request - whitespace-padded empty JSON object", func(t *testing.T) {
		req := &whitespaceEmptyRequest{}

		byteRequest, err := createRequest(req)

		require.NoError(t, err)
		assert.JSONEq(t, `{"method":"server_info","params":[{"api_version":2}]}`, string(byteRequest))
	})

	t.Run("Rejects nil, typed nil, and non-object JSON requests", func(t *testing.T) {
		var nilPing *utility.PingRequest
		_, err := createRequest(nilPing)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)

		_, err = createRequest(nil)
		require.ErrorIs(t, err, ErrInvalidRequestPayload)

		_, err = createRequest(&arrayPayloadRequest{})
		require.ErrorIs(t, err, ErrInvalidRequestPayload)
	})

	t.Run("Unwraps underlying marshal error", func(t *testing.T) {
		_, err := createRequestWithOverlay(&account.LinesRequest{Account: "rAcc"}, map[string]any{"bad": func() {}}, 0)
		var marshalErr ErrFailedToMarshalJSONRPCRequest
		require.ErrorAs(t, err, &marshalErr)
		var unsupportedErr *json.UnsupportedTypeError
		require.ErrorAs(t, err, &unsupportedErr)
	})

	t.Run("Does not mutate caller BaseRequest.Version", func(t *testing.T) {
		req := &amm.InfoRequest{
			AMMAccount: "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		}
		got, err := createRequest(req)
		require.NoError(t, err)
		require.Equal(t, 0, req.Version)
		require.JSONEq(t, `{"method":"amm_info","params":[{"api_version":2,"amm_account":"rE54zDvgnghAoPopCgvtiqWNq3dU5y836S"}]}`, string(got))

		stale := &amm.InfoRequest{
			AMMAccount: "rE54zDvgnghAoPopCgvtiqWNq3dU5y836S",
		}
		stale.SetAPIVersion(99)
		got, err = createRequest(stale)
		require.NoError(t, err)
		require.Equal(t, 99, stale.Version)
		require.JSONEq(t, `{"method":"amm_info","params":[{"api_version":2,"amm_account":"rE54zDvgnghAoPopCgvtiqWNq3dU5y836S"}]}`, string(got))
	})
}

type whitespaceEmptyRequest struct {
	common.BaseRequest
}

func (*whitespaceEmptyRequest) Method() string               { return "server_info" }
func (*whitespaceEmptyRequest) Validate() error              { return nil }
func (*whitespaceEmptyRequest) APIVersion() int              { return 2 }
func (*whitespaceEmptyRequest) MarshalJSON() ([]byte, error) { return []byte("{ }"), nil }

type arrayPayloadRequest struct {
	common.BaseRequest
}

func (*arrayPayloadRequest) Method() string               { return "server_info" }
func (*arrayPayloadRequest) Validate() error              { return nil }
func (*arrayPayloadRequest) APIVersion() int              { return 2 }
func (*arrayPayloadRequest) MarshalJSON() ([]byte, error) { return []byte("[1]"), nil }

func TestCheckForError(t *testing.T) {
	jsonRPCError := `{"result":{"error":"ledgerIndexMalformed","status":"error"}}`
	simpleSuccess := `{"result":{"status":"success"}}`
	nullMethod := "Null Method" // https://xrpl.org/error-formatting.html#universal-errors

	tests := []struct {
		name              string
		body              []byte
		statusCode        int
		maxResponseSize   int64
		expectedClientErr string
		expectedErr       error
		wantTypeErr       bool
		expectedResultErr string
		expectedStatus    string
		expectedEmpty     bool
	}{
		{
			name:              "fail - error response",
			body:              []byte(jsonRPCError),
			statusCode:        200,
			maxResponseSize:   defaultMaxResponseSize,
			expectedClientErr: "ledgerIndexMalformed",
			expectedResultErr: "ledgerIndexMalformed",
		},
		{
			name:              "fail - top-level HTTP 200 error response with status and error_message",
			body:              []byte(`{"error":"slowDown","status":"error","error_message":"You are placing too much load on the server."}`),
			statusCode:        200,
			maxResponseSize:   defaultMaxResponseSize,
			expectedClientErr: "slowDown",
		},
		{
			name:              "fail - top-level HTTP 200 error response without status",
			body:              []byte(`{"error":"tooBusy"}`),
			statusCode:        200,
			maxResponseSize:   defaultMaxResponseSize,
			expectedClientErr: "tooBusy",
		},
		{
			name:            "fail - top-level HTTP 200 null error field without result is malformed",
			body:            []byte(`{"error":null}`),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedErr:     ErrResponseErrorFieldIsNotAString,
		},
		{
			name:            "pass - top-level HTTP 200 null error field alongside result (JSON-RPC 1.0 proxy)",
			body:            []byte(`{"result":{"status":"success"},"error":null}`),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedStatus:  "success",
		},
		{
			name:            "fail - top-level HTTP 200 numeric error field",
			body:            []byte(`{"error":42}`),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedErr:     ErrResponseErrorFieldIsNotAString,
			wantTypeErr:     true,
		},
		{
			name:            "fail - top-level HTTP 200 object error field",
			body:            []byte(`{"error":{"code":-32601,"message":"Method not found"}}`),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedErr:     ErrResponseErrorFieldIsNotAString,
			wantTypeErr:     true,
		},
		{
			name:            "fail - object error field",
			body:            []byte(`{"result":{"error":{"code":"txnNotFound"}}}`),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedErr:     ErrResponseErrorFieldIsNotAString,
		},
		{
			name:            "fail - numeric error field",
			body:            []byte(`{"result":{"error":42}}`),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedErr:     ErrResponseErrorFieldIsNotAString,
		},
		{
			name:            "fail - null error field is malformed",
			body:            []byte(`{"result":{"error":null}}`),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedErr:     ErrResponseErrorFieldIsNotAString,
		},
		{
			name:              "fail - error response with error code",
			body:              []byte(nullMethod),
			statusCode:        400,
			maxResponseSize:   defaultMaxResponseSize,
			expectedClientErr: "Null Method",
		},
		{
			name:            "pass - no error response",
			body:            []byte(simpleSuccess),
			statusCode:      200,
			maxResponseSize: defaultMaxResponseSize,
			expectedStatus:  "success",
		},
		{
			name:            "pass - no error response under max size",
			body:            []byte(simpleSuccess),
			statusCode:      200,
			maxResponseSize: int64(len(simpleSuccess)),
			expectedStatus:  "success",
		},
		{
			name:              "fail - error response with error code under max size",
			body:              []byte(nullMethod),
			statusCode:        400,
			maxResponseSize:   int64(len(nullMethod)),
			expectedClientErr: "Null Method",
		},
		{
			name:            "fail - response over max size",
			body:            bytes.Repeat([]byte("a"), 11),
			statusCode:      200,
			maxResponseSize: 10,
			expectedErr:     ErrResponseTooLarge,
			expectedEmpty:   true,
		},
		{
			name:            "pass - zero max size disables limit",
			body:            []byte(simpleSuccess),
			statusCode:      200,
			maxResponseSize: 0,
			expectedStatus:  "success",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := &http.Response{
				StatusCode: tt.statusCode,
				Body:       io.NopCloser(bytes.NewReader(tt.body)),
			}

			response, err := checkForError(res, tt.maxResponseSize)

			switch {
			case tt.expectedErr != nil:
				require.ErrorIs(t, err, tt.expectedErr)
				if tt.wantTypeErr {
					var typeErr *json.UnmarshalTypeError
					require.ErrorAs(t, err, &typeErr)
				}
			case tt.expectedClientErr != "":
				var clientErr *ClientError
				require.ErrorAs(t, err, &clientErr)
				assert.Equal(t, tt.expectedClientErr, clientErr.ErrorString)
			default:
				require.NoError(t, err)
			}

			if tt.expectedEmpty {
				assert.Empty(t, response)
				return
			}
			if tt.expectedResultErr != "" {
				assert.Equal(t, tt.expectedResultErr, response.Result["error"])
			}
			if tt.expectedStatus != "" {
				assert.Equal(t, tt.expectedStatus, response.Result["status"])
			}
		})
	}
}

func TestClient_RequestContextReturnsTopLevelHTTP200Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"error":"slowDown","status":"error","error_message":"You are placing too much load on the server."}`))
	}))
	t.Cleanup(server.Close)

	cfg, err := NewClientConfig(server.URL)
	require.NoError(t, err)
	client := NewClient(cfg)

	res, err := client.RequestContext(context.Background(), &utility.RandomRequest{})
	require.Nil(t, res)
	var clientErr *ClientError
	require.ErrorAs(t, err, &clientErr)
	require.Equal(t, "slowDown", clientErr.ErrorString)
}
