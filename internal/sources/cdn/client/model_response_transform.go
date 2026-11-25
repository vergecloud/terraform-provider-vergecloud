package client

// ResponseTransform - ResponseTransform struct
type ResponseTransform struct {
	Id          string                       `json:"id,omitempty"`
	Name        string                       `json:"name,omitempty" validate:"regexp=^[\\w-]+$"`
	Description string                       `json:"description,omitempty"`
	Transforms  []ProxyResponseTransformStep `json:"transforms,omitempty"`
	Seq         int32                        `json:"seq,omitempty"`
	CreatedAt   string                       `json:"created_at,omitempty"`
	UpdatedAt   string                       `json:"updated_at,omitempty"`
}
