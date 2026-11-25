package client

// MxRecordValue - MxRecordValue struct
type MxRecordValue struct {
	Host     string `json:"host" validate:"regexp=^([a-zA-Z0-9._-])+$"`
	Priority int32  `json:"priority"`
}
