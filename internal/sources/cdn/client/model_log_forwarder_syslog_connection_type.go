package client

// LogForwarderSyslogConnectionType - Syslog connection
type LogForwarderSyslogConnectionType struct {
	SampleRate int32  `json:"sample_rate"`
	Logtype    string `json:"logtype"`
	Host       string `json:"host"`
	Port       int32  `json:"port"`
	Tls        bool   `json:"tls,omitempty"`
	Cert       string `json:"cert,omitempty"`
	RetryTime  int32  `json:"retry_time"`
	Encrypted  bool   `json:"encrypted,omitempty"`
	LogFormat  string `json:"log_format,omitempty"`
	Logserver  string `json:"logserver,omitempty"`
}
