package client

// PageRuleImageResize - PageRuleImageResize struct
type PageRuleImageResize struct {
	Status    string `json:"status,omitempty"`
	HeightBy  string `json:"height_by,omitempty" validate:"regexp=[a-z0-9_]+"`
	WidthBy   string `json:"width_by,omitempty" validate:"regexp=[a-z0-9_]+"`
	Mode      string `json:"mode,omitempty"`
	ModeBy    string `json:"mode_by,omitempty" validate:"regexp=^[a-z0-9_]*$"`
	QualityBy string `json:"quality_by,omitempty" validate:"regexp=^[a-z0-9_]*$"`
}
