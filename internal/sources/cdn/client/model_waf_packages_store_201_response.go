package client

// WafPackagesStore201Response - WafPackagesStore201Response struct
type WafPackagesStore201Response struct {
	Message string           `json:"message,omitempty"`
	Data    DomainWafPackage `json:"data,omitempty"`
}
