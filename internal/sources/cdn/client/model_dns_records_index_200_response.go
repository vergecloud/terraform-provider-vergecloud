package client

// DnsRecordsIndex200Response - DnsRecordsIndex200Response struct
type DnsRecordsIndex200Response struct {
	Links PaginatedResponseLinks `json:"links,omitempty"`
	Meta  PaginatedResponseMeta  `json:"meta,omitempty"`
	Data  []DnsRecordGeneric     `json:"data,omitempty"`
}
