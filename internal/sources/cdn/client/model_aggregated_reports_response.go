package client

// AggregatedReportsResponse - AggregatedReportsResponse struct
type AggregatedReportsResponse struct {
	Domain          string `json:"domain,omitempty"`
	TotalDownstream int32  `json:"total_downstream,omitempty"`
	TotalUpstream   int32  `json:"total_upstream,omitempty"`
	TotalRequests   int32  `json:"total_requests,omitempty"`
	Asn             int32  `json:"asn,omitempty"`
	Pop             string `json:"pop,omitempty"`
}
