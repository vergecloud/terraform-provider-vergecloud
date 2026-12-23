package client

// CloneDomain - CloneDomain struct
type CloneDomain struct {
	From     string   `json:"from"`
	Sections []string `json:"sections,omitempty"`
}
