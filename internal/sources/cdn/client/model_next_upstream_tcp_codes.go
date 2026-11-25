package client

// NextUpstreamTcpCodes - Status codes from the upstream that trigger a switch to the next upstream
type NextUpstreamTcpCodes struct {
	Head    []int32 `json:"head,omitempty"`
	Get     []int32 `json:"get,omitempty"`
	Post    []int32 `json:"post,omitempty"`
	Put     []int32 `json:"put,omitempty"`
	Delete  []int32 `json:"delete,omitempty"`
	Options []int32 `json:"options,omitempty"`
	Patch   []int32 `json:"patch,omitempty"`
}
