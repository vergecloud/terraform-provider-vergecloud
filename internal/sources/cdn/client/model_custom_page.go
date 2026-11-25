package client

// CustomPage - CustomPage struct
type CustomPage struct {
	StatusCode int32            `json:"status_code,omitempty"`
	Type       string           `json:"type,omitempty"`
	Url        string           `json:"url,omitempty"`
	File       []CustomPageFile `json:"file,omitempty"`
}
