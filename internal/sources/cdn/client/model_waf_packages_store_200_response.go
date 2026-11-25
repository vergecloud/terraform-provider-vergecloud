package client

// WafPackagesStore200Response - WafPackagesStore200Response struct
type WafPackagesStore200Response struct {
	Message string           `json:"message,omitempty"`
	Data    DomainWafPackage `json:"data,omitempty"`
}
