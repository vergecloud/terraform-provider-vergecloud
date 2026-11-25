package client

// LogForwarderLogglyConnectionType - Loggly connection
type LogForwarderLogglyConnectionType struct {
	SampleRate    int32  `json:"sample_rate"`
	Token         string `json:"token"`
	Url           string `json:"url"`
	FlushInterval int32  `json:"flush_interval"`
	BufferSize    int32  `json:"buffer_size"`
	Encrypted     bool   `json:"encrypted,omitempty"`
	LogFormat     string `json:"log_format,omitempty"`
}
