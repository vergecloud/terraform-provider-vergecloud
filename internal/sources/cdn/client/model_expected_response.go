package client

// ExpectedResponse - ExpectedResponse struct
type ExpectedResponse struct {
	Codes           []int32                `json:"codes,omitempty"`
	Headers         map[string][]string    `json:"headers,omitempty"`
	ExpectedHeaders []ExpectedHeadersInner `json:"expected_headers,omitempty"`
	Body            string                 `json:"body,omitempty"`
}
