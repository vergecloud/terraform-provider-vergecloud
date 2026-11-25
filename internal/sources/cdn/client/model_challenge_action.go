package client

// ChallengeAction - ChallengeAction struct
type ChallengeAction struct {
	Mode      int32 `json:"mode,omitempty"`
	Ttl       int32 `json:"ttl,omitempty"`
	HttpsOnly bool  `json:"https_only,omitempty"`
}
