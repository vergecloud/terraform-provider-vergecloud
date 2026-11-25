package client

// AaaaRecordValue - AaaaRecordValue struct
type AaaaRecordValue struct {
	Ip             string `json:"ip"`
	Port           int32  `json:"port,omitempty"`
	Weight         int32  `json:"weight,omitempty"`
	OriginalWeight int32  `json:"original_weight,omitempty"`
	Country        string `json:"country,omitempty"`
}
