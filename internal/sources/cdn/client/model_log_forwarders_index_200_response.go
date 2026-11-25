package client

// LogForwardersIndex200Response - LogForwardersIndex200Response struct
type LogForwardersIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []LogForwarderGeneric  `json:"data,omitempty"`
}
