package client

// StatusCodeReportStatisticsStatusCodes - StatusCodeReportStatisticsStatusCodes struct
type StatusCodeReportStatisticsStatusCodes struct {
	Var2xxSum int64 `json:"2xx_sum,omitempty"`
	Var3xxSum int64 `json:"3xx_sum,omitempty"`
	Var4xxSum int64 `json:"4xx_sum,omitempty"`
	Var5xxSum int64 `json:"5xx_sum,omitempty"`
}
