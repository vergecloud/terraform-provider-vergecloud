package client

// PtrRecordValue - PtrRecordValue struct
type PtrRecordValue struct {
	Domain string `json:"domain,omitempty" validate:"regexp=^([a-zA-Z0-9._-])+$"`
}
