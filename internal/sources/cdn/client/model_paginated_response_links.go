package client

// PaginatedResponseLinks - PaginatedResponseLinks struct
type PaginatedResponseLinks struct {
	First string `json:"first"`
	Last  string `json:"last,omitempty"`
	Prev  string `json:"prev"`
	Next  string `json:"next"`
}
