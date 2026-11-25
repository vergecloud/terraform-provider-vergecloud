package client

// DdosPreflight - DdosPreflight struct
type DdosPreflight struct {
	AccessOrigin        string   `json:"access_origin,omitempty"`
	AccessCredentials   string   `json:"access_credentials,omitempty"`
	AccessMethods       []string `json:"access_methods,omitempty"`
	AccessHeaders       string   `json:"access_headers,omitempty"`
	AccessExposeHeaders string   `json:"access_expose_headers,omitempty"`
}
