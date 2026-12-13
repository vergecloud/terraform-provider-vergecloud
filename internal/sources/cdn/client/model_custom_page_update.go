package client

// CustomPageUpdate - CustomPageUpdate struct
type CustomPageUpdate struct {
	Type string `json:"type"`
	Page string `json:"page"`
	Url  string `json:"url,omitempty"`
	File string `json:"file,omitempty"`
}
