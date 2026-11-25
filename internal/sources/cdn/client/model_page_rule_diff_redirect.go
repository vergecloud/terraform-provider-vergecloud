package client

// PageRuleDiffRedirect - PageRuleDiffRedirect struct
type PageRuleDiffRedirect struct {
	Enable     bool   `json:"enable,omitempty"`
	StatusCode int32  `json:"status_code,omitempty"`
	Url        string `json:"url,omitempty"`
}
