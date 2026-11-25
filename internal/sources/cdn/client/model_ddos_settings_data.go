package client

// DdosSettingsData - DdosSettingsData struct
type DdosSettingsData struct {
	Message string       `json:"message,omitempty"`
	Data    DdosSettings `json:"data,omitempty"`
}
