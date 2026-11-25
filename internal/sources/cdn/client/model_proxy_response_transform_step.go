package client

// ProxyResponseTransformStep - ProxyResponseTransformStep struct
type ProxyResponseTransformStep struct {
	Condition string                                  `json:"condition"`
	Actions   []ProxyResponseTransformAddHeaderAction `json:"actions"`
}
