package client

// AttackReport - AttackReport struct
type AttackReport struct {
	Statistics AttackReportStatistics `json:"statistics,omitempty"`
	Charts     AttackReportCharts     `json:"charts,omitempty"`
}
