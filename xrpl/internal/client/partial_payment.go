package client

import (
	"encoding/json"
	"math"
	"strconv"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/internal/decimal"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// PartialPaymentWarningID is the XRPL client warning code attached to raw
	// response envelopes (Response.Warnings / ClientResponse.Warnings) when a tx,
	// account_tx, or transaction_entry response contains a partial payment whose
	// delivered_amount differs from the transaction's Amount/DeliverMax.
	PartialPaymentWarningID = 2001
	// PartialPaymentWarningMessage is the warning message paired with PartialPaymentWarningID.
	PartialPaymentWarningMessage = "This response contains a Partial Payment"
)

// HasPartialPayment reports whether tx and meta represent a succeeded Payment
// transaction with tfPartialPayment set whose delivered_amount does not equal
// the requested DeliverMax/Amount (including when delivered_amount is "unavailable").
//
// meta may be a map[string]any, a hex-encoded binary metadata string,
// transaction.TxObjMeta, *transaction.TxObjMeta, transaction.TxMetadataBuilder,
// or *transaction.TxMetadataBuilder.
func HasPartialPayment(tx transaction.FlatTransaction, meta any) bool {
	if len(tx) == 0 || meta == nil {
		return false
	}
	txType, _ := tx["TransactionType"].(string)
	if txType != string(transaction.PaymentTx) {
		return false
	}

	flags, ok := extractTxFlags(tx["Flags"])
	if !ok || flags&transaction.TfPartialPayment == 0 {
		return false
	}

	metaMap := normalizeMetaMap(meta)
	if metaMap == nil {
		return false
	}

	if txResult, ok := metaMap["TransactionResult"].(string); ok && txResult != "" && txResult != "tesSUCCESS" {
		return false
	}

	delivered, ok := extractDeliveredAmount(metaMap)
	if !ok || delivered == nil {
		return false
	}

	amount := tx["DeliverMax"]
	if amount == nil {
		amount = tx["Amount"]
	}
	if amount == nil {
		return false
	}

	return !amountsEqual(delivered, amount)
}

// HasPartialPaymentInResponse checks whether a raw response result map for the
// tx, transaction_entry, or account_tx command contains a partial payment.
func HasPartialPaymentInResponse(command string, result map[string]any) bool {
	if len(result) == 0 {
		return false
	}
	switch command {
	case "tx":
		return txResultHasPartialPayment(result)
	case "transaction_entry":
		return txEntryResultHasPartialPayment(result)
	case "account_tx":
		return accountTxResultHasPartialPayment(result)
	default:
		return false
	}
}

func txResultHasPartialPayment(result map[string]any) bool {
	tx := extractTxFromEntry(result, "tx_json", "tx", "tx_blob")
	if tx == nil {
		// API v1 places JSON transaction fields directly at the root of result.
		if _, ok := result["TransactionType"].(string); ok {
			tx = transaction.FlatTransaction(result)
		}
	}
	meta := firstPresent(result, "meta", "meta_blob")
	return HasPartialPayment(tx, meta)
}

func txEntryResultHasPartialPayment(result map[string]any) bool {
	tx := extractTxFromEntry(result, "tx_json", "tx")
	meta := firstPresent(result, "metadata", "meta")
	return HasPartialPayment(tx, meta)
}

func accountTxResultHasPartialPayment(result map[string]any) bool {
	rawTxs, ok := result["transactions"]
	if !ok || rawTxs == nil {
		return false
	}
	txList, ok := rawTxs.([]any)
	if !ok {
		return false
	}
	for _, item := range txList {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		tx := extractTxFromEntry(entry, "tx_json", "tx", "tx_blob")
		meta := firstPresent(entry, "meta", "meta_blob")
		if HasPartialPayment(tx, meta) {
			return true
		}
	}
	return false
}

func firstPresent(m map[string]any, keys ...string) any {
	for _, key := range keys {
		if val, ok := m[key]; ok && val != nil {
			return val
		}
	}
	return nil
}

func extractTxFromEntry(entry map[string]any, keys ...string) transaction.FlatTransaction {
	for _, key := range keys {
		val, ok := entry[key]
		if !ok || val == nil {
			continue
		}
		switch typed := val.(type) {
		case transaction.FlatTransaction:
			return typed
		case map[string]any:
			return transaction.FlatTransaction(typed)
		case string:
			if typed == "" {
				continue
			}
			decoded, err := decodeHexObjectSafe(typed)
			if err == nil && decoded != nil {
				return transaction.FlatTransaction(decoded)
			}
		}
	}
	return nil
}

func normalizeMetaMap(meta any) map[string]any {
	switch m := meta.(type) {
	case map[string]any:
		return m
	case string:
		if m == "" || m == "unavailable" {
			return nil
		}
		decoded, err := decodeHexObjectSafe(m)
		if err != nil {
			return nil
		}
		return decoded
	case transaction.TxObjMeta:
		return structMetaToMap(m.TransactionResult, m.DeliveredAmount, m.PartialDeliveredAmount)
	case *transaction.TxObjMeta:
		if m == nil {
			return nil
		}
		return structMetaToMap(m.TransactionResult, m.DeliveredAmount, m.PartialDeliveredAmount)
	case transaction.TxMetadataBuilder:
		return structMetaToMap(m.TransactionResult, m.DeliveredAmount, m.PartialDeliveredAmount)
	case *transaction.TxMetadataBuilder:
		if m == nil {
			return nil
		}
		return structMetaToMap(m.TransactionResult, m.DeliveredAmount, m.PartialDeliveredAmount)
	default:
		return nil
	}
}

func structMetaToMap(txResult string, delivered, partialDelivered any) map[string]any {
	out := make(map[string]any, 3)
	if txResult != "" {
		out["TransactionResult"] = txResult
	}
	if delivered != nil {
		out["delivered_amount"] = delivered
	}
	if partialDelivered != nil {
		out["DeliveredAmount"] = partialDelivered
	}
	return out
}

func extractDeliveredAmount(meta map[string]any) (any, bool) {
	if v, ok := meta["delivered_amount"]; ok && v != nil {
		return v, true
	}
	if v, ok := meta["DeliveredAmount"]; ok && v != nil {
		return v, true
	}
	return nil, false
}

func decodeHexObjectSafe(hexBlob string) (decoded map[string]any, err error) {
	defer func() {
		if r := recover(); r != nil {
			decoded = nil
			err = errDecodeTransactionBlob
		}
	}()
	return binarycodec.Decode(hexBlob)
}

func extractTxFlags(raw any) (uint32, bool) {
	switch v := raw.(type) {
	case uint32:
		return v, true
	case uint64:
		if v > math.MaxUint32 {
			return 0, false
		}
		return uint32(v), true
	case uint:
		if uint64(v) > math.MaxUint32 {
			return 0, false
		}
		return uint32(v), true
	case int:
		if v < 0 || int64(v) > math.MaxUint32 {
			return 0, false
		}
		return uint32(v), true
	case int64:
		if v < 0 || v > math.MaxUint32 {
			return 0, false
		}
		return uint32(v), true
	case float64:
		if v < 0 || v > math.MaxUint32 || math.Trunc(v) != v {
			return 0, false
		}
		return uint32(v), true
	case json.Number:
		parsed, err := strconv.ParseUint(v.String(), 10, 32)
		if err != nil {
			return 0, false
		}
		return uint32(parsed), true
	default:
		return 0, false
	}
}

func amountsEqual(a, b any) bool {
	if ca, ok := a.(types.CurrencyAmount); ok {
		a = ca.Flatten()
	}
	if cb, ok := b.(types.CurrencyAmount); ok {
		b = cb.Flatten()
	}

	strA, okA := a.(string)
	strB, okB := b.(string)
	if okA && okB {
		return strA == strB
	}
	if okA || okB {
		return false
	}

	mapA, okA := a.(map[string]any)
	mapB, okB := b.(map[string]any)
	if !okA || !okB {
		return false
	}

	// Compare MPT amounts.
	mptIDA, hasMPTA := mapA["mpt_issuance_id"].(string)
	mptIDB, hasMPTB := mapB["mpt_issuance_id"].(string)
	if hasMPTA && hasMPTB {
		if mptIDA != mptIDB {
			return false
		}
		return decimalStringsEqual(mapA["value"], mapB["value"])
	}
	if hasMPTA || hasMPTB {
		return false
	}

	// Compare issued currency (IOU) amounts.
	currA, okCA := mapA["currency"].(string)
	currB, okCB := mapB["currency"].(string)
	issA, okIA := mapA["issuer"].(string)
	issB, okIB := mapB["issuer"].(string)
	if !okCA || !okCB || !okIA || !okIB {
		return false
	}
	if currA != currB || issA != issB {
		return false
	}
	return decimalStringsEqual(mapA["value"], mapB["value"])
}

func decimalStringsEqual(a, b any) bool {
	valA, okA := a.(string)
	valB, okB := b.(string)
	if !okA || !okB {
		return false
	}
	ratA, okA := decimal.ParseAmount(valA)
	ratB, okB := decimal.ParseAmount(valB)
	if !okA || !okB {
		return false
	}
	return ratA.Cmp(ratB) == 0
}
