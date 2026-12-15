//revive:disable:var-naming
package types

import "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"

// AccountData represents an account's root ledger fields along with any
// signer lists associated with that account.
//
// The per-field `json:",squash"` tag flattens AccountRoot in mapstructure
// (DecodeResultInto) without enabling global Squash (which would flatten
// explicitly tagged embedded structs in caller-defined result types).
// encoding/json ignores the unknown `,squash` option and flattens embedded
// structs natively.
type AccountData struct {
	//nolint:staticcheck // SA5008: mapstructure reads ",squash" from json tags (TagName:"json"); encoding/json ignores unknown options.
	ledger.AccountRoot `json:",squash"`
	SignerLists        []ledger.SignerList `json:"signer_lists,omitempty"`
}
