package client

import (
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/internal/decimal"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// PartialPaymentWarningID is the XRPL client warning code attached to raw
	// response envelopes (Response.Warnings / ClientResponse.Warnings) when a JSON tx,
	// account_tx, or transaction_entry response contains a partial payment whose
	// delivered_amount differs from the transaction's Amount/DeliverMax.
	//
	// Clio servers also emit their own warning with ID 2001 on every response, so ID 2001
	// alone is ambiguous. Callers should use HasPartialPayment or match both ID and
	// PartialPaymentWarningMessage.
	PartialPaymentWarningID = 2001
	// PartialPaymentWarningMessage is the warning message paired with PartialPaymentWarningID.
	PartialPaymentWarningMessage = "This response contains a Partial Payment"
)

// HasPartialPayment reports whether tx and meta represent a succeeded Payment
// transaction with tfPartialPayment set whose delivered_amount does not equal
// the requested DeliverMax/Amount (including when delivered_amount is "unavailable").
//
// meta may be a map[string]any, a hex-encoded binary metadata string,
// transaction.TxObjMeta, *transaction.TxObjMeta, transaction.PaymentMetadata,
// *transaction.PaymentMetadata, transaction.TxMetadataBuilder, or
// *transaction.TxMetadataBuilder.
func HasPartialPayment(tx transaction.FlatTransaction, meta any) bool {
	if len(tx) == 0 || isNilPointer(meta) {
		return false
	}
	if !isPaymentTransaction(tx) {
		return false
	}

	flags, ok := typecheck.ToUint32(tx["Flags"])
	if !ok || flags&transaction.TfPartialPayment == 0 {
		return false
	}

	txResult, delivered, ok := extractMetaPaymentFields(meta)
	if !ok || isNilPointer(delivered) {
		return false
	}
	if txResult != "" && txResult != "tesSUCCESS" {
		return false
	}

	amount := firstNonNil(tx["DeliverMax"], tx["Amount"])
	if amount == nil {
		return false
	}

	return !amountsEqual(delivered, amount)
}

// DetectPartialPaymentWarning returns a partial payment warning (ID 2001) if tx and meta
// represent a partial payment, or nil otherwise.
func DetectPartialPaymentWarning(tx transaction.FlatTransaction, meta any) *common.ResponseWarning {
	if !HasPartialPayment(tx, meta) {
		return nil
	}
	return &common.ResponseWarning{
		ID:      PartialPaymentWarningID,
		Message: PartialPaymentWarningMessage,
	}
}

// AppendPartialPaymentWarning appends the partial payment warning to warnings when
// result for command contains a partial payment and the same warning (matching both
// ID and Message) is not already present.
func AppendPartialPaymentWarning(
	command string,
	result map[string]any,
	warnings []common.ResponseWarning,
) []common.ResponseWarning {
	if !HasPartialPaymentInResponse(command, result) {
		return warnings
	}
	for _, w := range warnings {
		if w.ID == PartialPaymentWarningID && w.Message == PartialPaymentWarningMessage {
			return warnings
		}
	}
	return append(warnings, common.ResponseWarning{
		ID:      PartialPaymentWarningID,
		Message: PartialPaymentWarningMessage,
	})
}

// HasPartialPaymentInResponse checks whether a raw JSON response result map for the
// tx, transaction_entry, or account_tx command contains a partial payment.
// Binary responses (tx_blob / meta_blob) are skipped to avoid decoding blobs on every page.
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
	if txEntryHasPartialPayment(result) {
		return true
	}
	// API v1 places JSON transaction fields directly at the root of result.
	if extractTxFromEntry(result, "tx_json", "tx") == nil && isPaymentTransaction(result) {
		return HasPartialPayment(transaction.FlatTransaction(result), result["meta"])
	}
	return false
}

func txEntryHasPartialPayment(entry map[string]any) bool {
	tx := extractTxFromEntry(entry, "tx_json", "tx")
	return HasPartialPayment(tx, entry["meta"])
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
		if txEntryHasPartialPayment(entry) {
			return true
		}
	}
	return false
}

func firstPresent(m map[string]any, keys ...string) any {
	for _, key := range keys {
		if val, ok := m[key]; ok && !isNilPointer(val) {
			return val
		}
	}
	return nil
}

func firstNonNil(a, b any) any {
	if !isNilPointer(a) {
		return a
	}
	if !isNilPointer(b) {
		return b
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
		}
	}
	return nil
}

func extractMetaPaymentFields(meta any) (txResult string, delivered any, ok bool) {
	switch m := meta.(type) {
	case map[string]any:
		if m == nil {
			return "", nil, false
		}
		res, _ := m["TransactionResult"].(string)
		return res, firstPresent(m, "delivered_amount", "DeliveredAmount"), true
	case string:
		if m == "" || m == "unavailable" {
			return "", nil, false
		}
		decoded, err := DecodeTransactionBlob(m)
		if err != nil || decoded == nil {
			return "", nil, false
		}
		res, _ := decoded["TransactionResult"].(string)
		return res, firstPresent(decoded, "delivered_amount", "DeliveredAmount"), true
	case transaction.TxObjMeta:
		return m.TransactionResult, firstNonNil(m.DeliveredAmount, m.PartialDeliveredAmount), true
	case *transaction.TxObjMeta:
		if m == nil {
			return "", nil, false
		}
		return m.TransactionResult, firstNonNil(m.DeliveredAmount, m.PartialDeliveredAmount), true
	case transaction.PaymentMetadata:
		return m.TransactionResult, firstNonNil(m.DeliveredAmount, m.PartialDeliveredAmount), true
	case *transaction.PaymentMetadata:
		if m == nil {
			return "", nil, false
		}
		return m.TransactionResult, firstNonNil(m.DeliveredAmount, m.PartialDeliveredAmount), true
	case transaction.TxMetadataBuilder:
		return m.TransactionResult, firstNonNil(m.DeliveredAmount, m.PartialDeliveredAmount), true
	case *transaction.TxMetadataBuilder:
		if m == nil {
			return "", nil, false
		}
		return m.TransactionResult, firstNonNil(m.DeliveredAmount, m.PartialDeliveredAmount), true
	default:
		return "", nil, false
	}
}

func amountsEqual(a, b any) bool {
	if isNilPointer(a) || isNilPointer(b) {
		return false
	}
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
