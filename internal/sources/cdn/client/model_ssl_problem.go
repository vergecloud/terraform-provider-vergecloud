package client

// SslProblem - SslProblem struct
type SslProblem struct {
	Type        string       `json:"type,omitempty"`
	Detail      string       `json:"detail,omitempty"`
	Status      string       `json:"status,omitempty"`
	Subproblems []Subproblem `json:"subproblems,omitempty"`
}
