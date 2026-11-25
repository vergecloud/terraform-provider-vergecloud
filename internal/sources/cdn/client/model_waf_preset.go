package client

// WafPreset - WafPreset struct
type WafPreset struct {
	Id          string                   `json:"id,omitempty"`
	Name        string                   `json:"name,omitempty"`
	Description string                   `json:"description,omitempty"`
	Packages    []WafPresetPackagesInner `json:"packages,omitempty"`
}
