package client

// DynamicFieldValue - DynamicFieldValue struct
type DynamicFieldValue struct {
	Id        string           `json:"id,omitempty"`
	Value     DynamicFieldType `json:"value,omitempty"`
	Desc      string           `json:"desc,omitempty"`
	CreatedAt string           `json:"created_at,omitempty"`
}
