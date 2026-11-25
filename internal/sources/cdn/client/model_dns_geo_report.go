package client

// DnsGeoReport - DnsGeoReport struct
type DnsGeoReport struct {
	Statistics []interface{}            `json:"statistics,omitempty"`
	Charts     DnsGeoReportCharts       `json:"charts,omitempty"`
	Lists      []DnsGeoReportListsInner `json:"lists,omitempty"`
}
