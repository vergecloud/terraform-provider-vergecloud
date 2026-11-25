package client

// CountryRequestChart - CountryRequestChart struct
type CountryRequestChart struct {
	FillKey int64  `json:"fillKey,omitempty"`
	Name    string `json:"name,omitempty"`
	Value   int64  `json:"value,omitempty"`
}
