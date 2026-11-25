package client

// DnsRequestReportCharts - DNS request time-series flattened into {date, total} points.
type DnsRequestReportCharts struct {
	Requests []DnsRequestReportChartsRequestsInner `json:"requests,omitempty"`
}
