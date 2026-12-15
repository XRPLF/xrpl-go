package transaction

import (
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
)

const (
	universalTxFlagsKey      = "universal"
	deprecatedCanonicalSigTx = "tfFullyCanonicalSig"
)

// deprecatedTxFlags preserves historical flags that xrpld removed from definitions.json
// (for example tfTrustLine after fixRemoveNFTokenAutoTrustLine) so historical transactions still parse.
var deprecatedTxFlags = map[TxType]map[string]uint32{
	NFTokenMintTx: {
		"tfTrustLine": TfTrustLine,
	},
}

// ParseTransactionFlags converts a transaction type and numeric Flags bitmask into a map
// of enabled flag names to true.
// It uses xrpld's TRANSACTION_FLAGS definitions (covering all xrpld transaction types, including
// types such as EnableAmendment, LoanBrokerSet, and ConfidentialMPTHolderKeyUpdate beyond
// xrpl.js 5.4.0's static dispatch table), plus historical deprecated flags and active universal
// flags, and intentionally omits the deprecated tfFullyCanonicalSig bit.
func ParseTransactionFlags(txType TxType, flags uint32) map[string]bool {
	result := make(map[string]bool)
	if flags == 0 {
		return result
	}

	txFlags := definitions.Get().TransactionFlags
	if txType.String() != universalTxFlagsKey {
		for name, value := range txFlags[txType.String()] {
			if flag.Contains(flags, value) {
				result[name] = true
			}
		}
	}

	for name, value := range deprecatedTxFlags[txType] {
		if flag.Contains(flags, value) {
			result[name] = true
		}
	}

	for name, value := range txFlags[universalTxFlagsKey] {
		if name == deprecatedCanonicalSigTx {
			continue
		}
		if flag.Contains(flags, value) {
			result[name] = true
		}
	}

	return result
}
