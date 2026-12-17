package v1

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	ledgertypes "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/types"
	ledgertypesv1 "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/v1/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
)

// DataRequest is the request type for the ledger_data method.
// It retrieves the contents of the specified ledger and supports iterating
// through multiple calls to obtain the full contents of a single ledger version.
type DataRequest struct {
	common.BaseRequest
	LedgerHash  common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	Binary      bool                   `json:"binary,omitempty"`
	Limit       int                    `json:"limit,omitempty"`
	Marker      any                    `json:"marker,omitempty"`
	Type        ledger.EntryType       `json:"type,omitempty"`
}

// Method returns the JSON-RPC method name for the DataRequest.
func (*DataRequest) Method() string {
	return "ledger_data"
}

// APIVersion returns the API version for the DataRequest.
func (*DataRequest) APIVersion() int {
	return version.RippledAPIV1
}

// Validate returns nil. The client leaves field validation to the server.
func (*DataRequest) Validate() error {
	return nil
}

// DataResponse contains one page of ledger_data. Read each State entry's
// LedgerObject for JSON or Data for binary. Keep the ledger fixed when
// using Marker to fetch the next page.
type DataResponse struct {
	LedgerIndex        uint32                    `json:"ledger_index,omitempty"`
	LedgerHash         common.LedgerHash         `json:"ledger_hash,omitempty"`
	LedgerCurrentIndex common.LedgerIndex        `json:"ledger_current_index,omitempty"`
	Ledger             *ledgertypesv1.BaseLedger `json:"ledger,omitempty"`
	State              []ledgertypes.State       `json:"state"`
	Marker             any                       `json:"marker,omitempty"`
	Validated          bool                      `json:"validated"`
}
