package client

// AttackReportCharts - Attack time-series flattened into {date, total} points.
type AttackReportCharts struct {
	Attacks []AttackReportChartsAttacksInner `json:"attacks,omitempty"`
}
