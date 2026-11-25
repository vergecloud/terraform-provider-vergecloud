package client

// SmartChecker - SmartChecker struct
type SmartChecker struct {
	Id        string                     `json:"id,omitempty"`
	Details   []SmartCheckerDetailsInner `json:"details,omitempty"`
	CreatedAt string                     `json:"created_at,omitempty"`
}
