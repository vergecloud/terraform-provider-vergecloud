package client

// ReportsVisitorsHighRequestIps200Response - ReportsVisitorsHighRequestIps200Response struct
type ReportsVisitorsHighRequestIps200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []HighRequestedIp      `json:"data,omitempty"`
}
