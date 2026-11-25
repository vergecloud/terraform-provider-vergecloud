package client

// CountryList - CountryList struct
type CountryList struct {
	Country  string `json:"country,omitempty"`
	Code     string `json:"code,omitempty"`
	Requests int64  `json:"requests,omitempty"`
	Traffics int64  `json:"traffics,omitempty"`
}
