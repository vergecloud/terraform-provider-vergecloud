package client

// SubproblemIdentifier - A hint that an operation would succeed if that identifier were omitted
type SubproblemIdentifier struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}
