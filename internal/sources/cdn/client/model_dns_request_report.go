package client

// DnsRequestReport - DnsRequestReport struct
type DnsRequestReport struct {
	Statistics DnsRequestReportStatistics `json:"statistics,omitempty"`
	Charts     DnsRequestReportCharts     `json:"charts,omitempty"`
}
