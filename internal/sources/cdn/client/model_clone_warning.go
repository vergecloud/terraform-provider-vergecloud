package client

// CloneWarning - CloneWarning struct
type CloneWarning struct {
	Code    string   `json:"code"`
	Section string   `json:"section"`
	Items   []string `json:"items,omitempty"`
}
