package client

// AccountFirewallDomainSelection - Determines how domains are selected for the account-level firewall rule: - `all`: applies to all enterprise domains of the account. - `include`: applies only to domains listed in `domain_ids`. - `exclude`: applies to all enterprise domains of the account except those listed in `domain_ids`.
type AccountFirewallDomainSelection struct {
}
