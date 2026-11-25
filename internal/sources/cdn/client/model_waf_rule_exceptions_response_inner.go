package client

// WafRuleExceptionsResponseInner - WafRuleExceptionsResponseInner struct
type WafRuleExceptionsResponseInner struct {
	Package    string                                   `json:"package,omitempty"`
	Exceptions WafRuleExceptionsResponseInnerExceptions `json:"exceptions,omitempty"`
}
