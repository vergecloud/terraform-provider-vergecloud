package client

// WafPresetPackagesInner - WafPresetPackagesInner struct
type WafPresetPackagesInner struct {
	Name     string                         `json:"name,omitempty"`
	Provider WafPresetPackagesInnerProvider `json:"provider,omitempty"`
}
