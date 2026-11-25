package client

// LogForwarderResponse - LogForwarderResponse struct
type LogForwarderResponse struct {
	Message string              `json:"message,omitempty"`
	Data    LogForwarderGeneric `json:"data,omitempty"`
}
