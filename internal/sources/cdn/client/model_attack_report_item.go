package client

// AttackReportItem - AttackReportItem struct
type AttackReportItem struct {
	AttackerIp      string              `json:"attacker_ip,omitempty"`
	AttackerCountry string              `json:"attacker_country,omitempty"`
	Method          string              `json:"method,omitempty"`
	Uri             string              `json:"uri,omitempty"`
	Host            []string            `json:"host,omitempty"`
	Timestamp       string              `json:"timestamp,omitempty"`
	UriArgs         string              `json:"uri_args,omitempty"`
	Cookie          []string            `json:"cookie,omitempty"`
	Alerts          []string            `json:"alerts,omitempty"`
	AlertsDetail    []AttackAlertDetail `json:"alerts_detail,omitempty"`
	UserAgent       []string            `json:"user_agent,omitempty"`
}
