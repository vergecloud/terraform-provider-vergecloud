package client

// PageRuleSummary - PageRuleSummary struct
type PageRuleSummary struct {
	Id           string       `json:"id,omitempty"`
	DomainId     string       `json:"domain_id,omitempty"`
	Seq          int32        `json:"seq,omitempty"`
	UrlType      string       `json:"url_type,omitempty"`
	IsProtected  bool         `json:"is_protected,omitempty"`
	Url          string       `json:"url,omitempty"`
	CacheLevel   string       `json:"cache_level,omitempty"`
	WafStatus    bool         `json:"waf_status,omitempty"`
	FwStatus     bool         `json:"fw_status,omitempty"`
	Acceleration Acceleration `json:"acceleration,omitempty"`
	SlinkStatus  bool         `json:"slink_status,omitempty"`
	Status       bool         `json:"status,omitempty"`
	CreatedAt    string       `json:"created_at,omitempty"`
	UpdatedAt    string       `json:"updated_at,omitempty"`
}
