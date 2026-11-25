package client

// DnsGeoReportListsInner - DnsGeoReportListsInner struct
type DnsGeoReportListsInner struct {
	Country  string `json:"country,omitempty"`
	Name     string `json:"name,omitempty"`
	Code     string `json:"code,omitempty"`
	Requests int64  `json:"requests,omitempty"`
}
