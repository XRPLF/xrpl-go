package v1

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// TxRequest looks up one transaction. Set either Transaction to a hash
// or CTID to a 16-digit hexadecimal compact transaction ID starting with C.
// When both ledger bounds are nonzero, MaxLedger must be at least MinLedger
// and at most 1000 greater. Set Binary to request hex blobs.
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

// Validate verifies that exactly one valid Transaction hash or CTID is specified
// and that any bounded min_ledger/max_ledger range is valid.
func (r *TxRequest) Validate() error {
	if r == nil {
		return ErrInvalidTxRequest
	}
	return common.ValidateTxLookup(r.Transaction, r.CTID, r.MinLedger, r.MaxLedger, ErrInvalidTxRequest)
}

// ############################################################################
// Response
// ############################################################################

// TxResponse is the response type returned by the v1 tx command.
// In JSON mode, xrpld returns transaction fields at the response root (decoded into Tx)
// and object metadata in Meta. In binary mode, xrpld returns hex strings in "tx" and "meta"
// (decoded into TxBlob and MetaBlob).
// Keep MarshalJSON and txResponseEnvelopeKeys in sync when adding or renaming fields.
type TxResponse struct {
	Date        uint                          `json:"date,omitempty"`
	CtID        string                        `json:"ctid,omitempty"`
	Hash        types.Hash256                 `json:"hash,omitempty"`
	InLedger    common.LedgerIndex            `json:"inLedger,omitempty"`
	LedgerIndex common.LedgerIndex            `json:"ledger_index,omitempty"`
	Meta        transaction.TxMetadataBuilder `json:"meta,omitzero"`
	MetaBlob    string                        `json:"-"`
	Validated   bool                          `json:"validated"`
	Tx          transaction.FlatTransaction   `json:"-"`
	TxBlob      string                        `json:"-"`
}

var txResponseEnvelopeKeys = []string{
	"date", "ctid", "hash", "inLedger", "ledger_index", "meta", "validated", "tx",
	"status", "warning", "warnings", "forwarded", "api_version",
}

// UnmarshalJSON decodes both v1 JSON responses (root-level transaction fields and object meta)
// and v1 binary responses (hex strings in "tx" and "meta").
func (r *TxResponse) UnmarshalJSON(data []byte) error {
	type fields TxResponse
	var aux struct {
		fields
		Meta queryjson.MetaField[transaction.TxMetadataBuilder] `json:"meta"`
		Tx   json.RawMessage                                    `json:"tx"`
	}

	return queryjson.UnmarshalStruct(data, r, &aux, func() error {
		decoded := TxResponse(aux.fields)
		decoded.Meta = aux.Meta.Object
		decoded.MetaBlob = aux.Meta.Blob

		if aux.Tx != nil {
			trimmed := bytes.TrimSpace(aux.Tx)
			switch {
			case len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")):
				// Explicit null "tx": do not fall back to root-level extraction.
			case trimmed[0] == '"':
				if err := json.Unmarshal(trimmed, &decoded.TxBlob); err != nil {
					return err
				}
			default:
				if err := queryjson.DecodeUseNumber(trimmed, &decoded.Tx); err != nil {
					return err
				}
			}
		} else {
			var txFields transaction.FlatTransaction
			if err := queryjson.DecodeUseNumber(data, &txFields); err != nil {
				return err
			}
			for _, k := range txResponseEnvelopeKeys {
				delete(txFields, k)
			}
			if len(txFields) > 0 {
				decoded.Tx = txFields
			}
		}

		*r = decoded
		return nil
	})
}

// MarshalJSON encodes TxResponse in v1 wire format (root-level transaction fields or binary "tx"/"meta" strings).
func (r TxResponse) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, len(r.Tx)+8)
	if r.TxBlob == "" {
		maps.Copy(out, r.Tx)
	} else {
		out["tx"] = r.TxBlob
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
	if r.InLedger != 0 {
		out["inLedger"] = r.InLedger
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
