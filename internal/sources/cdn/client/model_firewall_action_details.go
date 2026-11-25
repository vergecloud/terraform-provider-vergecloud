package client

// FirewallActionDetails - Details of bypass or challenge actions
type FirewallActionDetails struct {
	Rlimit    bool  `json:"rlimit,omitempty"`
	Challenge bool  `json:"challenge,omitempty"`
	Waf       bool  `json:"waf,omitempty"`
	Mode      int32 `json:"mode,omitempty"`
	Ttl       int32 `json:"ttl,omitempty"`
	HttpsOnly bool  `json:"https_only,omitempty"`
}
