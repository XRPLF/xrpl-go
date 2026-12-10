//revive:disable:var-naming
package types

// AccountFlags represents the parsed boolean flags returned in account_info responses.
type AccountFlags struct {
	AllowTrustLineClawback       bool  `json:"allowTrustLineClawback"`
	AllowTrustLineLocking        *bool `json:"allowTrustLineLocking,omitempty"`
	DefaultRipple                bool  `json:"defaultRipple"`
	DepositAuth                  bool  `json:"depositAuth"`
	DisableMasterKey             bool  `json:"disableMasterKey"`
	DisallowIncomingCheck        bool  `json:"disallowIncomingCheck"`
	DisallowIncomingNFTokenOffer bool  `json:"disallowIncomingNFTokenOffer"`
	DisallowIncomingPayChan      bool  `json:"disallowIncomingPayChan"`
	DisallowIncomingTrustline    bool  `json:"disallowIncomingTrustline"`
	DisallowIncomingXRP          bool  `json:"disallowIncomingXRP"`
	GlobalFreeze                 bool  `json:"globalFreeze"`
	NoFreeze                     bool  `json:"noFreeze"`
	PasswordSpent                bool  `json:"passwordSpent"`
	RequireAuthorization         bool  `json:"requireAuthorization"`
	RequireDestinationTag        bool  `json:"requireDestinationTag"`
}
