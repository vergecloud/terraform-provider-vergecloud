package client

// LogForwarderSetting - LogForwarderSetting struct
type LogForwarderSetting struct {
	SampleRate                    int32    `json:"sample_rate"`
	S3Endpoint                    string   `json:"s3_endpoint"`
	AccessKey                     string   `json:"access_key"`
	SecretKey                     string   `json:"secret_key"`
	BucketName                    string   `json:"bucket_name"`
	ObjectSize                    int32    `json:"object_size"`
	Region                        string   `json:"region"`
	FlushInterval                 int32    `json:"flush_interval"`
	ObjectTagging                 bool     `json:"object_tagging,omitempty"`
	Encrypted                     bool     `json:"encrypted,omitempty"`
	LogFormat                     string   `json:"log_format,omitempty"`
	ZoneInfo                      string   `json:"zone_info,omitempty"`
	Url                           string   `json:"url"`
	ApiKey                        string   `json:"api_key"`
	AppKey                        string   `json:"app_key"`
	BufferSize                    int32    `json:"buffer_size"`
	KafkaVersion                  string   `json:"kafka_version"`
	KafkaBrokers                  []string `json:"kafka_brokers"`
	KafkaTopicToWrite             string   `json:"kafka_topic_to_write"`
	KafkaProducerBatchSize        int32    `json:"kafka_producer_batch_size"`
	KafkaProducerFlushFrequencyMs int32    `json:"kafka_producer_flush_frequency_ms"`
	Token                         string   `json:"token"`
	Logtype                       string   `json:"logtype"`
	Host                          string   `json:"host"`
	Port                          int32    `json:"port"`
	Tls                           bool     `json:"tls,omitempty"`
	Cert                          string   `json:"cert,omitempty"`
	RetryTime                     int32    `json:"retry_time"`
	Logserver                     string   `json:"logserver,omitempty"`
}
