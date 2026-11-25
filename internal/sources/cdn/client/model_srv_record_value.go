package client

// SrvRecordValue - SrvRecordValue struct
type SrvRecordValue struct {
	Target   string `json:"target" validate:"regexp=^([a-zA-Z0-9._-])+$"`
	Port     int32  `json:"port"`
	Weight   int32  `json:"weight,omitempty"`
	Priority int32  `json:"priority,omitempty"`
}
