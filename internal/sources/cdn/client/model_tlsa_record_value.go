package client

// TlsaRecordValue - TlsaRecordValue struct
type TlsaRecordValue struct {
	Usage        string `json:"usage"`
	Selector     string `json:"selector"`
	MatchingType string `json:"matching_type"`
	Certificate  string `json:"certificate"`
}
