package client

// LogForwarderDatadogConnectionType - Datadog connection
type LogForwarderDatadogConnectionType struct {
	SampleRate    int32  `json:"sample_rate"`
	Url           string `json:"url"`
	ApiKey        string `json:"api_key"`
	AppKey        string `json:"app_key"`
	FlushInterval int32  `json:"flush_interval"`
	BufferSize    int32  `json:"buffer_size"`
	Encrypted     bool   `json:"encrypted,omitempty"`
	LogFormat     string `json:"log_format,omitempty"`
}
