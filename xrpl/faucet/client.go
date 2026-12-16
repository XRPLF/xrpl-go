package faucet

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// DefaultFaucetPath is the default API path for XRPL faucet funding requests.
	DefaultFaucetPath = "/accounts"
	// DefaultFaucetProtocol is the default URL scheme for XRPL faucet requests.
	DefaultFaucetProtocol = "https"
	// DefaultFaucetTimeout bounds faucet HTTP requests when no custom HTTPClient is provided.
	DefaultFaucetTimeout = 30 * time.Second

	maxFaucetResponseDrainBytes = 4096
)

var defaultHTTPClient = &http.Client{Timeout: DefaultFaucetTimeout}

type faucetRequestBody struct {
	Destination  string `json:"destination"`
	UserAgent    string `json:"userAgent"`
	XRPAmount    string `json:"xrpAmount,omitempty"`
	UsageContext string `json:"usageContext,omitempty"`
}

// Fund sends a context-aware faucet funding request for address using opts.
// opts must specify a valid bare FaucetHost (host or host:port); FaucetPath
// defaults to "/accounts", FaucetProtocol defaults to "https", and HTTPClient
// defaults to a bounded-timeout HTTP client. Any 2xx status code is accepted,
// and if a Content-Type header is present it must be a JSON media type
// (application/json or *+json); the response body is not decoded.
func Fund(ctx context.Context, address types.Address, opts *common.FaucetRequestOptions) error {
	return requestFunding(ctx, address, "", DefaultFaucetPath, opts, defaultHTTPClient, validateFaucetResponse)
}

// ValidateOptions validates explicit built-in faucet protocol, host, and path overrides.
// Empty FaucetHost, FaucetPath, and FaucetProtocol fields are allowed so callers can fall back
// to defaults before discovery or ledger reads.
func ValidateOptions(opts *common.FaucetRequestOptions) error {
	if opts == nil {
		return nil
	}
	protocol := opts.FaucetProtocol
	if protocol == "" {
		protocol = DefaultFaucetProtocol
	}
	if protocol != "https" && protocol != "http" {
		return fmt.Errorf("%w: %q", ErrInvalidFaucetProtocol, protocol)
	}
	if opts.FaucetHost != "" {
		if err := validateFaucetHost(protocol, opts.FaucetHost); err != nil {
			return err
		}
	}
	if opts.FaucetPath != "" {
		if err := validateFaucetPath(opts.FaucetPath); err != nil {
			return err
		}
	}
	return nil
}

// HostForNetwork returns the default XRPL faucet hostname for a known network ID
// (1 for Testnet, 2 for Devnet), or an empty string if no default faucet is known.
func HostForNetwork(networkID uint32) string {
	switch networkID {
	case 1:
		return TestnetFaucetHost
	case 2:
		return DevnetFaucetHost
	default:
		return ""
	}
}

func requestFunding(
	ctx context.Context,
	address types.Address,
	defaultHost string,
	defaultPath string,
	opts *common.FaucetRequestOptions,
	fallbackClient *http.Client,
	validateResponse func(*http.Response) error,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var reqOpts common.FaucetRequestOptions
	if opts != nil {
		reqOpts = *opts
	}

	host := reqOpts.FaucetHost
	if host == "" {
		host = defaultHost
	}
	if host == "" {
		return ErrMissingFaucetHost
	}

	path := reqOpts.FaucetPath
	if path == "" {
		path = defaultPath
	}
	if path == "" {
		path = DefaultFaucetPath
	}

	protocol := reqOpts.FaucetProtocol
	if protocol == "" {
		protocol = DefaultFaucetProtocol
	}
	if err := ValidateOptions(&common.FaucetRequestOptions{
		FaucetHost:     host,
		FaucetPath:     path,
		FaucetProtocol: protocol,
	}); err != nil {
		return err
	}

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	payload := faucetRequestBody{
		Destination:  address.String(),
		UserAgent:    UserAgent,
		XRPAmount:    reqOpts.Amount,
		UsageContext: reqOpts.UsageContext,
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return ErrMarshalPayload{Err: err}
	}

	endpoint := (&url.URL{
		Scheme: protocol,
		Host:   host,
		Path:   path,
	}).String()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(jsonPayload))
	if err != nil {
		return ErrCreateRequest{Err: err}
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := reqOpts.HTTPClient
	if httpClient == nil {
		httpClient = fallbackClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrSendRequest{Err: err}
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxFaucetResponseDrainBytes))
		_ = resp.Body.Close()
	}()
	return validateResponse(resp)
}

func validateFaucetResponse(resp *http.Response) error {
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return ErrUnexpectedStatusCode{Code: resp.StatusCode}
	}
	if ct := strings.TrimSpace(resp.Header.Get("Content-Type")); ct != "" && !isJSONContentType(ct) {
		return ErrUnexpectedContentType{ContentType: ct}
	}
	return nil
}

func validateLegacyFaucetResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return ErrUnexpectedStatusCode{Code: resp.StatusCode}
	}
	return nil
}

func isJSONContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
}

func validateFaucetHost(protocol, host string) error {
	if strings.Contains(host, "://") || strings.ContainsAny(host, "/?#@\\") || strings.HasSuffix(host, ":") {
		return fmt.Errorf("%w: %q", ErrInvalidFaucetHost, host)
	}
	for _, r := range host {
		if r <= 0x20 || r >= 0x7f || unicode.IsSpace(r) {
			return fmt.Errorf("%w: %q", ErrInvalidFaucetHost, host)
		}
	}

	parsed, err := url.Parse(protocol + "://" + host)
	if err != nil || parsed.Host != host || parsed.Hostname() == "" || parsed.User != nil ||
		parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("%w: %q", ErrInvalidFaucetHost, host)
	}
	if port := parsed.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("%w: %q", ErrInvalidFaucetHost, host)
		}
	}
	return nil
}

func validateFaucetPath(path string) error {
	if strings.Contains(path, "://") || strings.ContainsAny(path, "?#\\") {
		return fmt.Errorf("%w: %q", ErrInvalidFaucetPath, path)
	}
	for _, r := range path {
		if r <= 0x20 || r >= 0x7f || unicode.IsSpace(r) {
			return fmt.Errorf("%w: %q", ErrInvalidFaucetPath, path)
		}
	}
	return nil
}
