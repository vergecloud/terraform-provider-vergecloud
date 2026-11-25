package client

// WafPackagesUpdate200Response - WafPackagesUpdate200Response struct
type WafPackagesUpdate200Response struct {
	Message string                  `json:"message,omitempty"`
	Data    DomainWafPackageDetails `json:"data,omitempty"`
}
