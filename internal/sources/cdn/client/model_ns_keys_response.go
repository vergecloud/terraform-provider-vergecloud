package client

// NsKeysResponse - NsKeysResponse struct
type NsKeysResponse struct {
	Message string                  `json:"message,omitempty"`
	Data    NsKeysResponseAllOfData `json:"data,omitempty"`
}
