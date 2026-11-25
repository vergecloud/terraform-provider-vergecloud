package client

// AttackReportMap - AttackReportMap struct
type AttackReportMap struct {
	Statistics []AttackReportMapStatisticsInner `json:"statistics,omitempty"`
	Charts     AttackReportMapCharts            `json:"charts,omitempty"`
	Lists      []AttackReportMapStatisticsInner `json:"lists,omitempty"`
}
