package client

// PaginatedResponse - PaginatedResponse struct
type PaginatedResponse struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
}
