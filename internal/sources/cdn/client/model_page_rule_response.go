package client

// PageRuleResponse - PageRuleResponse struct
type PageRuleResponse struct {
	Message string   `json:"message,omitempty"`
	Data    PageRule `json:"data,omitempty"`
}
