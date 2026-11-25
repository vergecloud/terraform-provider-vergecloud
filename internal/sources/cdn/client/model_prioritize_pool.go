package client

// PrioritizePool - PrioritizePool struct
type PrioritizePool struct {
	PoolId       string `json:"pool_id"`
	AfterPoolId  string `json:"after_pool_id"`
	BeforePoolId string `json:"before_pool_id"`
}
