package client

// WafPresets - WafPresets struct
type WafPresets struct {
	Presets  []WafPreset  `json:"presets,omitempty"`
	Packages []WafPackage `json:"packages,omitempty"`
}
