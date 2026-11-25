package client

// FirewallTemplateActionDetails - Shape depends on `action`:   * `allow` / `deny`: an empty object `{}`   * `challenge`: see `ChallengeAction`   * `bypass`: see `BypassAction`
type FirewallTemplateActionDetails struct {
	Mode      int32 `json:"mode,omitempty"`
	Ttl       int32 `json:"ttl,omitempty"`
	HttpsOnly bool  `json:"https_only,omitempty"`
	Rlimit    bool  `json:"rlimit,omitempty"`
	Challenge bool  `json:"challenge,omitempty"`
	Waf       bool  `json:"waf,omitempty"`
}
