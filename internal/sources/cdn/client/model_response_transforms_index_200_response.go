package client

// ResponseTransformsIndex200Response - ResponseTransformsIndex200Response struct
type ResponseTransformsIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []ResponseTransform    `json:"data,omitempty"`
}
