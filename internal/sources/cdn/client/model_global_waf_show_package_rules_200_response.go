package client

// GlobalWafShowPackageRules200Response - GlobalWafShowPackageRules200Response struct
type GlobalWafShowPackageRules200Response struct {
	Links PaginatedResponseLinks                               `json:"links,omitempty"`
	Meta  PaginatedResponseMeta                                `json:"meta,omitempty"`
	Data  []GlobalWafShowPackageRules200ResponseAllOfDataInner `json:"data,omitempty"`
}
