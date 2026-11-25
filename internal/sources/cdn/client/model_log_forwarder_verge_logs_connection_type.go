package client

// LogForwarderVergeLogsConnectionType - VergeLogs connection
type LogForwarderVergeLogsConnectionType struct {
	SampleRate int32  `json:"sample_rate"`
	Encrypted  bool   `json:"encrypted,omitempty"`
	LogFormat  string `json:"log_format,omitempty"`
	AccountId  string `json:"account_id,omitempty"`
}
