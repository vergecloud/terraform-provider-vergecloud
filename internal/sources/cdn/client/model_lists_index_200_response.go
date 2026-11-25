package client

// ListsIndex200Response - ListsIndex200Response struct
type ListsIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []DynamicField         `json:"data,omitempty"`
}
