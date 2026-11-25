package client

// NsRecordValue - NsRecordValue struct
type NsRecordValue struct {
	Host string `json:"host" validate:"regexp=^([a-zA-Z0-9._-])+$"`
}
