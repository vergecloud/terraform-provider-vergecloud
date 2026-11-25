package client

// LogForwarderKafkaConnectionType - Kafka connection
type LogForwarderKafkaConnectionType struct {
	SampleRate                    int32    `json:"sample_rate"`
	KafkaVersion                  string   `json:"kafka_version"`
	KafkaBrokers                  []string `json:"kafka_brokers"`
	KafkaTopicToWrite             string   `json:"kafka_topic_to_write"`
	KafkaProducerBatchSize        int32    `json:"kafka_producer_batch_size"`
	KafkaProducerFlushFrequencyMs int32    `json:"kafka_producer_flush_frequency_ms"`
	Encrypted                     bool     `json:"encrypted,omitempty"`
	LogFormat                     string   `json:"log_format,omitempty"`
}
