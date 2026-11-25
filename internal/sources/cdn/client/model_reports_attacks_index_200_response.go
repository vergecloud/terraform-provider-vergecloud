package client

// ReportsAttacksIndex200Response - ReportsAttacksIndex200Response struct
type ReportsAttacksIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []AttackReportItem     `json:"data,omitempty"`
}
