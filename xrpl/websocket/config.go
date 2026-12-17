package websocket

import (
	"log"
	"time"

	"github.com/XRPLF/xrpl-go/xrpl/common"
	"github.com/XRPLF/xrpl-go/xrpl/internal/clientconfig"
)

const (
	defaultMaxResponseSize    int64 = 16 * 1024 * 1024
	defaultReconnectBaseDelay       = 1 * time.Second
	defaultReconnectMaxDelay        = 30 * time.Second
)

// SetLogger overrides the *log.Logger used for SDK-emitted warnings (currently
// just the insecure-scheme warning). Pass nil to silence the warnings entirely.
// The default logger writes to stdlib's log.Default(), preserving prior behavior.
// The logger is shared across xrpl-go's client packages; calling SetLogger here
// or in xrpl/rpc has the same effect.
func SetLogger(l *log.Logger) {
	clientconfig.SetLogger(l)
}

// ClientConfig configures options for the XRPL WebSocket client.
type ClientConfig struct {
	// Connection config
	host string
	// Reliable-submission monitoring limit.
	maxRetries         int
	maxReconnects      int
	retryDelay         time.Duration
	reconnectBaseDelay time.Duration
	reconnectMaxDelay  time.Duration
	timeout            time.Duration
	maxResponseSize    int64

	// Fee config
	feeCushion float64
	maxFeeXRP  string

	// Faucet config
	faucetProvider common.FaucetProvider

	// Trusted network identity override.
	networkID    *uint32
	buildVersion string
}

// NewClientConfig returns a ClientConfig initialized with default settings.
func NewClientConfig() *ClientConfig {
	return &ClientConfig{
		host:               common.DefaultHost,
		feeCushion:         common.DefaultFeeCushion,
		maxFeeXRP:          common.DefaultMaxFeeXRP,
		maxRetries:         common.DefaultMaxRetries,
		maxReconnects:      common.DefaultMaxReconnects,
		retryDelay:         common.DefaultRetryDelay,
		reconnectBaseDelay: defaultReconnectBaseDelay,
		reconnectMaxDelay:  defaultReconnectMaxDelay,
		timeout:            common.DefaultTimeout,
		maxResponseSize:    defaultMaxResponseSize,
	}
}

// WithHost sets the host of the websocket client.
// Default: "localhost"
func (wc ClientConfig) WithHost(host string) ClientConfig {
	wc.host = host
	return wc
}

// WithFeeCushion sets the fee cushion of the websocket client.
// Default: 1.2
func (wc ClientConfig) WithFeeCushion(feeCushion float64) ClientConfig {
	wc.feeCushion = feeCushion
	return wc
}

// WithMaxFeeXRP sets the maximum fee in XRP that the websocket client will use.
// Default: "2"
func (wc ClientConfig) WithMaxFeeXRP(maxFeeXRP string) ClientConfig {
	wc.maxFeeXRP = maxFeeXRP
	return wc
}

// WithFaucetProvider sets the provider for [Client.FundWallet] and
// [Client.FundWalletWithOptions]. No provider is configured by default.
func (wc ClientConfig) WithFaucetProvider(fp common.FaucetProvider) ClientConfig {
	wc.faucetProvider = fp
	return wc
}

// WithMaxRetries limits consecutive incomplete reliable-submission polling
// rounds caused by query or transport errors. It does not limit successful
// finality polling. The value must be positive.
// Default: 10
func (wc ClientConfig) WithMaxRetries(maxRetries int) ClientConfig {
	wc.maxRetries = maxRetries
	return wc
}

// WithMaxReconnects limits reconnection attempts after a read failure.
// Default: 3
func (wc ClientConfig) WithMaxReconnects(maxReconnects int) ClientConfig {
	wc.maxReconnects = maxReconnects
	return wc
}

// WithRetryDelay sets the delay between reliable-submission polling rounds.
// Default: 1 second
func (wc ClientConfig) WithRetryDelay(retryDelay time.Duration) ClientConfig {
	wc.retryDelay = retryDelay
	return wc
}

// WithNetworkIdentity configures a network identity from a trusted deployment.
// A nonempty buildVersion is required to bypass server_info discovery. An empty
// buildVersion leaves the identity incomplete, so the client performs discovery.
func (wc ClientConfig) WithNetworkIdentity(networkID uint32, buildVersion string) ClientConfig {
	wc.networkID = &networkID
	wc.buildVersion = buildVersion
	return wc
}

// WithTimeout sets the timeout for a request.
// Default: 5 seconds
func (wc ClientConfig) WithTimeout(timeout time.Duration) ClientConfig {
	wc.timeout = timeout
	return wc
}

// WithMaxResponseSize sets the maximum inbound WebSocket response message size.
// Applied per inbound message, long-lived subscriptions are not capped in aggregate.
// Set to 0 to disable the response size limit.
// Negative values are replaced with the default.
func (wc ClientConfig) WithMaxResponseSize(maxResponseSize int64) ClientConfig {
	if maxResponseSize < 0 {
		wc.maxResponseSize = defaultMaxResponseSize
		return wc
	}
	wc.maxResponseSize = maxResponseSize
	return wc
}
