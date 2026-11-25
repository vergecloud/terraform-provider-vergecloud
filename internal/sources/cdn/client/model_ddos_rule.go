package client

// DdosRule - DdosRule struct
type DdosRule struct {
	Id          string   `json:"id,omitempty"`
	UrlPattern  string   `json:"url_pattern,omitempty"`
	Sources     []string `json:"sources,omitempty"`
	Description string   `json:"description,omitempty"`
	Action      string   `json:"action,omitempty"`
	IsEnabled   bool     `json:"is_enabled,omitempty"`
}
