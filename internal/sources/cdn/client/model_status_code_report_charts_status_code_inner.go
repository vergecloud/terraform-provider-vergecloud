package client

// StatusCodeReportChartsStatusCodeInner - StatusCodeReportChartsStatusCodeInner struct
type StatusCodeReportChartsStatusCodeInner struct {
	Date   string `json:"date"`
	Var2xx int64  `json:"2xx,omitempty"`
	Var3xx int64  `json:"3xx,omitempty"`
	Var4xx int64  `json:"4xx,omitempty"`
	Var5xx int64  `json:"5xx,omitempty"`
}
