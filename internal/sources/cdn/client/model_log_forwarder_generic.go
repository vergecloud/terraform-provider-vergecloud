package client

// LogForwarderGeneric - Log forwarder resource returned by list, get, create, update, and update-status endpoints
type LogForwarderGeneric struct {
	Id             string                 `json:"id,omitempty"`
	Type           string                 `json:"type,omitempty"`
	ConnectionType string                 `json:"connection_type,omitempty"`
	Name           string                 `json:"name,omitempty"`
	Description    string                 `json:"description,omitempty"`
	Zones          []string               `json:"zones,omitempty"`
	DataFormatExpr string                 `json:"data_format_expr,omitempty"`
	DataFields     LogForwarderDataFields `json:"data_fields,omitempty"`
	MaskRules      []MaskRule             `json:"mask_rules,omitempty"`
	Settings       LogForwarderSetting    `json:"settings,omitempty"`
	Status         bool                   `json:"status,omitempty"`
}
