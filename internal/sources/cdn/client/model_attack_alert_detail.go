package client

// AttackAlertDetail - A single WAF alert parsed into structured fields.
type AttackAlertDetail struct {
	Match string `json:"match,omitempty"`
	Id    int64  `json:"id"`
	Msg   string `json:"msg"`
}
