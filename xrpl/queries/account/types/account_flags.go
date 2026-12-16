//revive:disable:var-naming
package types

// AccountFlags represents the parsed boolean flags returned in account_info responses.
// Amendment-gated flags that Clio or xrpld may omit on older ledgers use *bool so absent
// is distinguishable from false.
type AccountFlags struct {
	AllowTrustLineClawback       *bool `json:"allowTrustLineClawback,omitempty"`
	AllowTrustLineLocking        *bool `json:"allowTrustLineLocking,omitempty"`
	DefaultRipple                bool  `json:"defaultRipple"`
	DepositAuth                  bool  `json:"depositAuth"`
	DisableMasterKey             bool  `json:"disableMasterKey"`
	DisallowIncomingCheck        *bool `json:"disallowIncomingCheck,omitempty"`
	DisallowIncomingNFTokenOffer *bool `json:"disallowIncomingNFTokenOffer,omitempty"`
	DisallowIncomingPayChan      *bool `json:"disallowIncomingPayChan,omitempty"`
	DisallowIncomingTrustline    *bool `json:"disallowIncomingTrustline,omitempty"`
	DisallowIncomingXRP          bool  `json:"disallowIncomingXRP"`
	GlobalFreeze                 bool  `json:"globalFreeze"`
	NoFreeze                     bool  `json:"noFreeze"`
	PasswordSpent                bool  `json:"passwordSpent"`
	RequireAuthorization         bool  `json:"requireAuthorization"`
	RequireDestinationTag        bool  `json:"requireDestinationTag"`
}

// PseudoAccount describes the owning protocol object for a pseudo-account returned
// by account_info (for example "AMM", "Vault", or "LoanBroker").
type PseudoAccount struct {
	Type string `json:"type"`
}
