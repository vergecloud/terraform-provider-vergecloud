package client

// AttackReportStatisticsAttacks - Normalized attack statistics. The transformer remaps the upstream `Attacks` key to lowercase `attacks` and preserves its contents.
type AttackReportStatisticsAttacks struct {
	TotalAttacks int64  `json:"total_attacks,omitempty"`
	TopAttacks   string `json:"top_attacks,omitempty"`
}
