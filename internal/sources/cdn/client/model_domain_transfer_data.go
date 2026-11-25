package client

// DomainTransferData - DomainTransferData struct
type DomainTransferData struct {
	Domain      string `json:"domain,omitempty"`
	AccountId   string `json:"account_id,omitempty"`
	AccountName string `json:"account_name,omitempty"`
	OwnerName   string `json:"owner_name,omitempty"`
	OwnerId     string `json:"owner_id,omitempty"`
	Time        string `json:"time,omitempty"`
	Incoming    bool   `json:"incoming,omitempty"`
}
