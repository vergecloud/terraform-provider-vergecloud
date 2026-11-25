package client

// WafRuleExceptionsInner - WafRuleExceptionsInner struct
type WafRuleExceptionsInner struct {
	Package    string                           `json:"package,omitempty"`
	Exceptions WafRuleExceptionsInnerExceptions `json:"exceptions,omitempty"`
}
