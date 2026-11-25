package client

// Subproblem - Subproblem struct
type Subproblem struct {
	Type       string               `json:"type,omitempty"`
	Detail     string               `json:"detail,omitempty"`
	Identifier SubproblemIdentifier `json:"identifier,omitempty"`
}
