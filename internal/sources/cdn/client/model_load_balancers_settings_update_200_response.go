package client

// LoadBalancersSettingsUpdate200Response - LoadBalancersSettingsUpdate200Response struct
type LoadBalancersSettingsUpdate200Response struct {
	Message string              `json:"message,omitempty"`
	Data    LoadBalancerSetting `json:"data,omitempty"`
}
