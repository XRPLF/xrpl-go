// Package oracle contains oracle-related queries for XRPL.
package oracle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/oracle/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
)

// ############################################################################
// Request
// ############################################################################

// GetAggregatePriceRequest is a request to retrieve the aggregate price of specified Oracle objects,
// returning mean, median, and trimmed mean statistics.
type GetAggregatePriceRequest struct {
	common.BaseRequest
	// The currency code of the asset to be priced.
	BaseAsset string `json:"base_asset"`
	// The currency code of the asset to quote the price of the base asset.
	QuoteAsset string `json:"quote_asset"`
	// The oracles identifiers
	Oracles []types.Oracle `json:"oracles"`
	// The percentage of outliers to trim. Valid trim range is 1-25. If included, the API
	// returns statistics for the trimmed mean.
	Trim uint32 `json:"trim,omitempty"`
	// Defines a time range in seconds for filtering out older price data.
	// Nil omits the field (no filtering on xrpld or Clio). An explicit &0 sends
	// literal 0: xrpld treats 0 as no filtering, while Clio retains only prices
	// tied at the latest timestamp.
	TimeThreshold *uint32 `json:"time_threshold,omitempty"`
	// A 32-byte hex string for the ledger version to use.
	LedgerHash common.LedgerHash `json:"ledger_hash,omitempty"`
	// The ledger index of the ledger to use, or a shortcut string to choose a ledger automatically.
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
}

// Method returns the JSON-RPC method name for GetAggregatePriceRequest.
func (r *GetAggregatePriceRequest) Method() string {
	return "get_aggregate_price"
}

// APIVersion returns the Rippled JSON-RPC API version for GetAggregatePriceRequest.
func (r *GetAggregatePriceRequest) APIVersion() int {
	return version.RippledAPIV2
}

const (
	maxOracleCount = 200
	maxTrimPercent = 25
)

// Validate ensures the GetAggregatePriceRequest contains valid stateless fields.
func (r *GetAggregatePriceRequest) Validate() error {
	if r.BaseAsset == "" {
		return ErrMissingBaseAsset
	}
	if r.QuoteAsset == "" {
		return ErrMissingQuoteAsset
	}
	if len(r.Oracles) == 0 || len(r.Oracles) > maxOracleCount {
		return ErrInvalidOracleCount
	}
	for i, o := range r.Oracles {
		if o.Account == "" || !isValidOracleDocumentID(o.OracleDocumentID) {
			return fmt.Errorf("oracles[%d]: %w", i, ErrInvalidOracle)
		}
	}
	if r.Trim > maxTrimPercent {
		return ErrInvalidTrim
	}
	return nil
}

func isValidOracleDocumentID(v any) bool {
	if v == nil {
		return false
	}
	switch x := v.(type) {
	case uint32, uint16, uint8:
		return true
	case uint:
		return uint64(x) <= math.MaxUint32
	case uint64:
		return x <= math.MaxUint32
	case int:
		return x >= 0 && uint64(x) <= math.MaxUint32
	case int8:
		return x >= 0
	case int16:
		return x >= 0
	case int32:
		return x >= 0
	case int64:
		return x >= 0 && x <= math.MaxUint32
	case string:
		return parseDocIDString(x)
	case json.Number:
		if len(x) > 1 && x[0] == '0' {
			return false
		}
		_, err := strconv.ParseUint(string(x), 10, 32)
		return err == nil
	}

	raw, err := json.Marshal(v)
	if err != nil {
		return false
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return false
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return false
		}
		return parseDocIDString(s)
	}
	_, err = strconv.ParseUint(string(trimmed), 10, 32)
	return err == nil
}

func parseDocIDString(s string) bool {
	_, err := strconv.ParseUint(strings.TrimPrefix(s, "+"), 10, 32)
	return err == nil
}

// ############################################################################
// Response
// ############################################################################

// GetAggregatePriceResponse is the response returned by the get_aggregate_price method,
// containing aggregate price statistics from the queried oracles.
type GetAggregatePriceResponse struct {
	// The statistics from the collected oracle prices.
	EntireSet types.Set `json:"entire_set"`
	// The trimmed statistics from the collected oracle prices. Only appears if the trim field was specified in the request.
	TrimmedSet types.Set `json:"trimmed_set,omitzero"`
	// The median of the collected oracle prices.
	Median string `json:"median"`
	// The most recent timestamp out of all LastUpdateTime values.
	Time uint `json:"time"`
	// The ledger index of the current in-progress ledger version that was used
	// to generate this response.
	LedgerCurrentIndex common.LedgerIndex `json:"ledger_current_index,omitempty"`
	// The identifying hash of the closed ledger version used to generate this response.
	LedgerHash common.LedgerHash `json:"ledger_hash,omitempty"`
	// The ledger index of the closed ledger version used to generate this response.
	LedgerIndex common.LedgerIndex `json:"ledger_index,omitempty"`
	// If included and set to true, the information in this response comes from
	// a validated ledger version. Otherwise, the information is subject to
	// change.
	Validated bool `json:"validated"`
}
