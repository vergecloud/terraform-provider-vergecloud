package client

// HostHeaderWhitelistData - HostHeaderWhitelistData struct
type HostHeaderWhitelistData struct {
	TargetAccounts      []string `json:"target_accounts"`
	GloballyWhitelisted bool     `json:"globally_whitelisted"`
}
