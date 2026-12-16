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

// ParseTransactionFlags returns the enabled flags for txType, including
// universal flags and the historical tfTrustLine flag on NFT mints.
// It omits the deprecated tfFullyCanonicalSig flag. Use the original numeric
// bitmask when building a transaction.
func ParseTransactionFlags(txType TxType, flags uint32) map[string]bool {
	result := make(map[string]bool)
	if flags == 0 {
		return result
	}

	txFlags := definitions.Get().TransactionFlags
	for name, value := range txFlags[txType.String()] {
		if flag.Contains(flags, value) {
			result[name] = true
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
