package client

// ResponseTransformUpdate - ResponseTransformUpdate struct
type ResponseTransformUpdate struct {
	Seq         int32                        `json:"seq,omitempty"`
	Name        string                       `json:"name,omitempty" validate:"regexp=^[\\w-]+$"`
	Description string                       `json:"description,omitempty"`
	Transforms  []ProxyResponseTransformStep `json:"transforms,omitempty"`
}
