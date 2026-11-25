package client

// WafReprioritize - WafReprioritize struct
type WafReprioritize struct {
	PackageId       string `json:"package_id"`
	AfterPackageId  string `json:"after_package_id,omitempty"`
	BeforePackageId string `json:"before_package_id,omitempty"`
}
