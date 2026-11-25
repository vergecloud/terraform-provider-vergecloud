package client

// RateLimitSettings - RateLimitSettings struct
type RateLimitSettings struct {
	DdosDetection  bool     `json:"ddos_detection,omitempty"`
	ExcludeSources []string `json:"exclude_sources,omitempty"`
}
