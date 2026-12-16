package faucet

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestFund_CustomHostPathProtocolAndPayload(t *testing.T) {
	var (
		gotPath        string
		gotContentType string
		gotBody        map[string]string
		decodeErr      error
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		decodeErr = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	host := strings.TrimPrefix(srv.URL, "http://")
	err := Fund(context.Background(), types.Address("rDestination"), &common.FaucetRequestOptions{
		FaucetHost:     host,
		FaucetPath:     "custom/fund",
		FaucetProtocol: "http",
		Amount:         "250",
		UsageContext:   "unit-test",
		HTTPClient:     srv.Client(),
	})
	require.NoError(t, err)
	require.NoError(t, decodeErr)
	require.Equal(t, "/custom/fund", gotPath)
	require.Equal(t, "application/json", gotContentType)
	require.Equal(t, map[string]string{
		"destination":  "rDestination",
		"userAgent":    UserAgent,
		"xrpAmount":    "250",
		"usageContext": "unit-test",
	}, gotBody)
}

func TestFund_Errors(t *testing.T) {
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(errSrv.Close)
	errHost := strings.TrimPrefix(errSrv.URL, "http://")

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name    string
		ctx     context.Context
		opts    *common.FaucetRequestOptions
		wantErr error
		wantMsg string
	}{
		{
			name:    "missing faucet host",
			ctx:     context.Background(),
			opts:    &common.FaucetRequestOptions{},
			wantErr: ErrMissingFaucetHost,
		},
		{
			name: "invalid protocol",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost:     "localhost:8000",
				FaucetProtocol: "ftp",
			},
			wantErr: ErrInvalidFaucetProtocol,
		},
		{
			name: "host with scheme",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "https://faucet.example.com",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with userinfo",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "user:pass@faucet.example.com",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with path",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "faucet.example.com/extra",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with query",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "faucet.example.com?a=1",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with fragment",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "faucet.example.com#frag",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with whitespace",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "faucet.example.com bad",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with unicode whitespace",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "faucet.example\u00a0.com",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with empty port",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "faucet.example:",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "host with out-of-range port",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "localhost:99999",
			},
			wantErr: ErrInvalidFaucetHost,
		},
		{
			name: "path with query",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "localhost:8000",
				FaucetPath: "/accounts?foo=1",
			},
			wantErr: ErrInvalidFaucetPath,
		},
		{
			name: "path with fragment",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "localhost:8000",
				FaucetPath: "/accounts#frag",
			},
			wantErr: ErrInvalidFaucetPath,
		},
		{
			name: "path with backslash",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "localhost:8000",
				FaucetPath: `/accounts\other`,
			},
			wantErr: ErrInvalidFaucetPath,
		},
		{
			name: "path with scheme",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "localhost:8000",
				FaucetPath: "https://evil.example/accounts",
			},
			wantErr: ErrInvalidFaucetPath,
		},
		{
			name: "path with whitespace",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "localhost:8000",
				FaucetPath: "/accounts bad",
			},
			wantErr: ErrInvalidFaucetPath,
		},
		{
			name: "path with unicode whitespace",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost: "localhost:8000",
				FaucetPath: "/accounts\u00a0bad",
			},
			wantErr: ErrInvalidFaucetPath,
		},
		{
			name: "canceled context",
			ctx:  canceledCtx,
			opts: &common.FaucetRequestOptions{
				FaucetHost:     errHost,
				FaucetProtocol: "http",
			},
			wantErr: context.Canceled,
		},
		{
			name: "unexpected status code",
			ctx:  context.Background(),
			opts: &common.FaucetRequestOptions{
				FaucetHost:     errHost,
				FaucetProtocol: "http",
				HTTPClient:     errSrv.Client(),
			},
			wantMsg: "unexpected faucet response status code: 429",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Fund(tt.ctx, types.Address("rDestination"), tt.opts)
			require.Error(t, err)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			}
			if tt.wantMsg != "" {
				require.EqualError(t, err, tt.wantMsg)
			}
		})
	}
}

func TestFaucetProviders_FundWalletWithOptions(t *testing.T) {
	var (
		gotPath   string
		gotBody   map[string]string
		decodeErr error
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotBody = nil
		decodeErr = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	host := strings.TrimPrefix(srv.URL, "http://")
	opts := &common.FaucetRequestOptions{
		FaucetHost:     host,
		FaucetProtocol: "http",
		Amount:         "500",
		UsageContext:   "ci",
		HTTPClient:     srv.Client(),
	}

	providers := []struct {
		name     string
		provider common.FaucetProviderWithOptions
	}{
		{name: "testnet", provider: NewTestnetFaucetProvider()},
		{name: "devnet", provider: NewDevnetFaucetProvider()},
	}

	for _, tt := range providers {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, tt.provider.FundWalletWithOptions(context.Background(), types.Address("rAccount"), opts))
			require.NoError(t, decodeErr)
			require.Equal(t, DefaultFaucetPath, gotPath)
			require.Equal(t, "rAccount", gotBody["destination"])
			require.Equal(t, "500", gotBody["xrpAmount"])
			require.Equal(t, "ci", gotBody["usageContext"])
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFund_Accepts2xxStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(srv.Close)

	err := Fund(context.Background(), types.Address("rAccount"), &common.FaucetRequestOptions{
		FaucetHost:     strings.TrimPrefix(srv.URL, "http://"),
		FaucetProtocol: "http",
		HTTPClient:     srv.Client(),
	})
	require.NoError(t, err)
}

func TestFund_RejectsNonJSON200Response(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html><body>proxy page</body></html>"))
	}))
	t.Cleanup(srv.Close)

	err := Fund(context.Background(), types.Address("rAccount"), &common.FaucetRequestOptions{
		FaucetHost:     strings.TrimPrefix(srv.URL, "http://"),
		FaucetProtocol: "http",
		HTTPClient:     srv.Client(),
	})
	var ctErr ErrUnexpectedContentType
	require.ErrorAs(t, err, &ctErr)
	require.Equal(t, "text/html; charset=utf-8", ctErr.ContentType)
}

func TestFund_LegacyProvidersUseDefaultClientAndRequire200(t *testing.T) {
	prevTransport := http.DefaultClient.Transport
	t.Cleanup(func() {
		http.DefaultClient.Transport = prevTransport
	})

	var (
		gotURLs    []string
		statusCode = http.StatusOK
	)
	http.DefaultClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotURLs = append(gotURLs, req.URL.String())
		return &http.Response{
			StatusCode: statusCode,
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Header:     make(http.Header),
		}, nil
	})

	require.NoError(t, NewTestnetFaucetProvider().FundWallet(types.Address("rTest")))
	require.NoError(t, NewDevnetFaucetProvider().FundWallet(types.Address("rDev")))
	require.Equal(t, []string{
		"https://" + TestnetFaucetHost + TestnetFaucetPath,
		"https://" + DevnetFaucetHost + DevnetFaucetPath,
	}, gotURLs)

	statusCode = http.StatusCreated
	err := NewTestnetFaucetProvider().FundWallet(types.Address("rTest"))
	require.EqualError(t, err, "unexpected faucet response status code: 201")
}

func TestFund_HostForNetwork(t *testing.T) {
	require.Equal(t, TestnetFaucetHost, HostForNetwork(1))
	require.Equal(t, DevnetFaucetHost, HostForNetwork(2))
	require.Empty(t, HostForNetwork(0))
	require.Empty(t, HostForNetwork(99))
}

func TestValidateOptions(t *testing.T) {
	require.NoError(t, ValidateOptions(nil))
	require.NoError(t, ValidateOptions(&common.FaucetRequestOptions{}))
	require.NoError(t, ValidateOptions(&common.FaucetRequestOptions{
		FaucetHost:     "localhost:8000",
		FaucetProtocol: "http",
	}))
	require.ErrorIs(t, ValidateOptions(&common.FaucetRequestOptions{
		FaucetProtocol: "ftp",
	}), ErrInvalidFaucetProtocol)
	require.ErrorIs(t, ValidateOptions(&common.FaucetRequestOptions{
		FaucetHost: "https://invalid.example",
	}), ErrInvalidFaucetHost)
	require.ErrorIs(t, ValidateOptions(&common.FaucetRequestOptions{
		FaucetPath: "/accounts?x=1",
	}), ErrInvalidFaucetPath)
	require.ErrorIs(t, ValidateOptions(&common.FaucetRequestOptions{
		FaucetPath: "/accounts#frag",
	}), ErrInvalidFaucetPath)
}

type trackingReadCloser struct {
	r           io.Reader
	read        int
	readAtClose int
	closed      bool
}

func (t *trackingReadCloser) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)
	t.read += n
	return n, err
}

func (t *trackingReadCloser) Close() error {
	t.readAtClose = t.read
	t.closed = true
	return nil
}

func TestFund_DrainsResponseBodyBeforeClose(t *testing.T) {
	t.Run("drains small JSON body before closing", func(t *testing.T) {
		payload := `{"account":{"address":"rAccount"}}`
		body := &trackingReadCloser{r: strings.NewReader(payload)}
		err := Fund(context.Background(), types.Address("rAccount"), &common.FaucetRequestOptions{
			FaucetHost:     "localhost:8000",
			FaucetProtocol: "http",
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       body,
					}, nil
				}),
			},
		})
		require.NoError(t, err)
		require.True(t, body.closed)
		require.Equal(t, len(payload), body.readAtClose)
	})

	t.Run("caps drain at maxFaucetResponseDrainBytes before closing", func(t *testing.T) {
		body := &trackingReadCloser{r: strings.NewReader(strings.Repeat("a", maxFaucetResponseDrainBytes*2))}
		err := Fund(context.Background(), types.Address("rAccount"), &common.FaucetRequestOptions{
			FaucetHost:     "localhost:8000",
			FaucetProtocol: "http",
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       body,
					}, nil
				}),
			},
		})
		require.NoError(t, err)
		require.True(t, body.closed)
		require.Equal(t, maxFaucetResponseDrainBytes, body.readAtClose)
	})
}

func TestFaucetErrors_Unwrap(t *testing.T) {
	sentinel := errors.New("transport boom")
	err := Fund(context.Background(), types.Address("rAccount"), &common.FaucetRequestOptions{
		FaucetHost:     "localhost:8000",
		FaucetProtocol: "http",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, sentinel
			}),
		},
	})
	var sendErr ErrSendRequest
	require.ErrorAs(t, err, &sendErr)
	require.ErrorIs(t, err, sentinel)

	require.ErrorIs(t, ErrMarshalPayload{Err: sentinel}, sentinel)
	require.ErrorIs(t, ErrCreateRequest{Err: sentinel}, sentinel)
}
