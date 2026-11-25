package client

// ErrorLog - ErrorLog struct
type ErrorLog struct {
	Name      string                   `json:"name,omitempty"`
	Count     int64                    `json:"count,omitempty"`
	Upstreams []ErrorLogUpstreamsInner `json:"upstreams,omitempty"`
}
