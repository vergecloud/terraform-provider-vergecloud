package client

// ResponseTransformStore - ResponseTransformStore struct
type ResponseTransformStore struct {
	Seq         int32                        `json:"seq"`
	Name        string                       `json:"name" validate:"regexp=^[\\w-]+$"`
	Description string                       `json:"description,omitempty"`
	Transforms  []ProxyResponseTransformStep `json:"transforms"`
}
