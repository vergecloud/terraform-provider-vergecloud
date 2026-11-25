package client

// LogForwarder - Request body for create and update log forwarder
type LogForwarder struct {
	Name           string                 `json:"name"`
	Description    string                 `json:"description,omitempty"`
	Type           string                 `json:"type"`
	ConnectionType string                 `json:"connection_type"`
	DataFormatExpr string                 `json:"data_format_expr,omitempty"`
	DataFields     LogForwarderDataFields `json:"data_fields,omitempty"`
	MaskRules      []MaskRule             `json:"mask_rules,omitempty"`
	Settings       LogForwarderSetting    `json:"settings"`
	Status         bool                   `json:"status"`
}
