package client

// AggregatedReportsFilterResponse - AggregatedReportsFilterResponse struct
type AggregatedReportsFilterResponse struct {
	Pops []AggregatedReportsFilterResponsePopsInner `json:"pops,omitempty"`
	Asns []int32                                    `json:"asns,omitempty"`
}
