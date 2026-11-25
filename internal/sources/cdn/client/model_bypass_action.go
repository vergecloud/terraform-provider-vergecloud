package client

// BypassAction - BypassAction struct
type BypassAction struct {
	Rlimit    bool `json:"rlimit,omitempty"`
	Challenge bool `json:"challenge,omitempty"`
	Waf       bool `json:"waf,omitempty"`
}
