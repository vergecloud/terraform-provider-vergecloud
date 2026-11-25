package client

// CachingPurge - CachingPurge struct
type CachingPurge struct {
	Purge     string   `json:"purge"`
	PurgeUrls []string `json:"purge_urls,omitempty"`
	PurgeTags []string `json:"purge_tags,omitempty"`
}
