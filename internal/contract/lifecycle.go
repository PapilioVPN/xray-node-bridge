package contract

import "encoding/json"

type StartRequest struct {
	Config string `json:"config"`
	// Users selects a managed snapshot. A non-nil empty slice clears it.
	Users           []User                       `json:"users"`
	InitialAccounts map[string][]json.RawMessage `json:"initial_accounts,omitempty"`
	ExcludeInbounds []string                     `json:"exclude_inbounds,omitempty"`
	KeepAlive       uint64                       `json:"keep_alive_seconds"`
}
