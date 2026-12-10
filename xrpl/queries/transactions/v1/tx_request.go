package v1

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// TxRequest is the request type for the tx command.
// It retrieves information on a single transaction by its identifying hash or CTID.
type TxRequest struct {
	common.BaseRequest
	Transaction string             `json:"transaction,omitempty"`
	CTID        string             `json:"ctid,omitempty"`
	Binary      bool               `json:"binary,omitempty"`
	MinLedger   common.LedgerIndex `json:"min_ledger,omitempty"`
	MaxLedger   common.LedgerIndex `json:"max_ledger,omitempty"`
}

// Method returns the JSON-RPC method name for the TxRequest.
func (*TxRequest) Method() string {
	return "tx"
}

// APIVersion returns the API version for the TxRequest.
func (*TxRequest) APIVersion() int {
	return version.RippledAPIV1
}

// Validate verifies that exactly one of Transaction or CTID is specified.
func (r *TxRequest) Validate() error {
	hasTx := r.Transaction != ""
	hasCTID := r.CTID != ""
	if hasTx == hasCTID {
		return ErrInvalidTxRequest
	}
	return nil
}

// ############################################################################
// Response
// ############################################################################

// TxResponse is the response type returned by the v1 tx command.
// In JSON mode, xrpld returns transaction fields at the response root (decoded into Tx)
// and object metadata in Meta. In binary mode, xrpld returns hex strings in "tx" and "meta"
// (decoded into TxBlob and MetaBlob).
type TxResponse struct {
	Date        uint                          `json:"date,omitempty"`
	CtID        string                        `json:"ctid,omitempty"`
	Hash        types.Hash256                 `json:"hash,omitempty"`
	LedgerIndex common.LedgerIndex            `json:"ledger_index,omitempty"`
	Meta        transaction.TxMetadataBuilder `json:"meta,omitzero"`
	MetaBlob    string                        `json:"-"`
	Validated   bool                          `json:"validated"`
	Tx          transaction.FlatTransaction   `json:"-"`
	TxBlob      string                        `json:"-"`
}

// UnmarshalJSON decodes both v1 JSON responses (root-level transaction fields and object meta)
// and v1 binary responses (hex strings in "tx" and "meta").
func (r *TxResponse) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	var decoded TxResponse
	if v, ok := raw["date"]; ok {
		if err := json.Unmarshal(v, &decoded.Date); err != nil {
			return err
		}
	}
	if v, ok := raw["ctid"]; ok {
		if err := json.Unmarshal(v, &decoded.CtID); err != nil {
			return err
		}
	}
	if v, ok := raw["hash"]; ok {
		if err := json.Unmarshal(v, &decoded.Hash); err != nil {
			return err
		}
	}
	if v, ok := raw["ledger_index"]; ok {
		if err := json.Unmarshal(v, &decoded.LedgerIndex); err != nil {
			return err
		}
	}
	if v, ok := raw["validated"]; ok {
		if err := json.Unmarshal(v, &decoded.Validated); err != nil {
			return err
		}
	}
	if v, ok := raw["meta"]; ok {
		if err := common.UnmarshalMetaOrBlob(v, &decoded.Meta, &decoded.MetaBlob); err != nil {
			return err
		}
	}
	if v, ok := raw["tx"]; ok {
		trimmed := bytes.TrimSpace(v)
		if len(trimmed) > 0 && trimmed[0] == '"' {
			if err := json.Unmarshal(trimmed, &decoded.TxBlob); err != nil {
				return err
			}
		} else if len(trimmed) > 0 && trimmed[0] == '{' {
			if err := json.Unmarshal(trimmed, &decoded.Tx); err != nil {
				return err
			}
		}
	}

	if decoded.TxBlob == "" && decoded.Tx == nil {
		txFields := make(transaction.FlatTransaction)
		for k, v := range raw {
			switch k {
			case "date", "ctid", "hash", "ledger_index", "inLedger", "meta", "validated", "tx", "status", "warning", "warnings", "forwarded":
				continue
			}
			var val any
			if err := json.Unmarshal(v, &val); err != nil {
				return err
			}
			txFields[k] = val
		}
		if len(txFields) > 0 {
			decoded.Tx = txFields
		}
	}

	*r = decoded
	return nil
}

// MarshalJSON encodes TxResponse in v1 wire format (root-level transaction fields or binary "tx"/"meta" strings).
func (r TxResponse) MarshalJSON() ([]byte, error) {
	out := make(map[string]any)
	if r.TxBlob != "" {
		out["tx"] = r.TxBlob
	} else {
		maps.Copy(out, r.Tx)
	}
	if r.Date != 0 {
		out["date"] = r.Date
	}
	if r.CtID != "" {
		out["ctid"] = r.CtID
	}
	if r.Hash != "" {
		out["hash"] = r.Hash
	}
	if r.LedgerIndex != 0 {
		out["ledger_index"] = r.LedgerIndex
	}
	if r.MetaBlob != "" {
		out["meta"] = r.MetaBlob
	} else if !reflect.ValueOf(r.Meta).IsZero() {
		out["meta"] = r.Meta
	}
	out["validated"] = r.Validated
	return json.Marshal(out)
}
