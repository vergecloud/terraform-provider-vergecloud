package client

// ReportsAggregatedDetails200Response - ReportsAggregatedDetails200Response struct
type ReportsAggregatedDetails200Response struct {
	Links PaginatedResponseLinks      `json:"links,omitempty"`
	Meta  PaginatedResponseMeta       `json:"meta,omitempty"`
	Data  []AggregatedReportsResponse `json:"data,omitempty"`
}
