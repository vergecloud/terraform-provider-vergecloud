package client

// LogForwarderS3ConnectionType - AmazonS3, AlibabaS3 and Custom S3 connections
type LogForwarderS3ConnectionType struct {
	SampleRate    int32  `json:"sample_rate"`
	S3Endpoint    string `json:"s3_endpoint"`
	AccessKey     string `json:"access_key"`
	SecretKey     string `json:"secret_key"`
	BucketName    string `json:"bucket_name"`
	ObjectSize    int32  `json:"object_size"`
	Region        string `json:"region"`
	FlushInterval int32  `json:"flush_interval"`
	ObjectTagging bool   `json:"object_tagging,omitempty"`
	Encrypted     bool   `json:"encrypted,omitempty"`
	LogFormat     string `json:"log_format,omitempty"`
	ZoneInfo      string `json:"zone_info,omitempty"`
}
