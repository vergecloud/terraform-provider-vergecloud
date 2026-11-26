package custom

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// CustomPagesModel is the Terraform model for custom_pages.
type CustomPagesModel struct {
	UnderConstruction types.Object `tfsdk:"under_construction"`
	FirewallError     types.Object `tfsdk:"firewall_error"`
	WafProtection     types.Object `tfsdk:"waf_protection"`
	RateLimitExceeded types.Object `tfsdk:"rate_limit_exceeded"`
	SecureLinkExpired types.Object `tfsdk:"secure_link_expired"`
	SecureLinkInvalid types.Object `tfsdk:"secure_link_invalid"`
	Error500          types.Object `tfsdk:"error_500"`
	DdosJs            types.Object `tfsdk:"ddos_js"`
	DdosCaptcha       types.Object `tfsdk:"ddos_captcha"`
	Domain            types.String `tfsdk:"domain"`
}

// FromClientModel updates the Terraform model from a client model.
func (m *CustomPagesModel) FromClientModel(c *client.CustomPages) {
	{
		src := c.UnderConstruction
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.UnderConstruction = types.ObjectNull(objTypes)
		} else {
			m.UnderConstruction = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.FirewallError
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.FirewallError = types.ObjectNull(objTypes)
		} else {
			m.FirewallError = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.WafProtection
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.WafProtection = types.ObjectNull(objTypes)
		} else {
			m.WafProtection = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.RateLimitExceeded
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.RateLimitExceeded = types.ObjectNull(objTypes)
		} else {
			m.RateLimitExceeded = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.SecureLinkExpired
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.SecureLinkExpired = types.ObjectNull(objTypes)
		} else {
			m.SecureLinkExpired = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.SecureLinkInvalid
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.SecureLinkInvalid = types.ObjectNull(objTypes)
		} else {
			m.SecureLinkInvalid = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.Error500
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.Error500 = types.ObjectNull(objTypes)
		} else {
			m.Error500 = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.DdosJs
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.DdosJs = types.ObjectNull(objTypes)
		} else {
			m.DdosJs = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
	{
		src := c.DdosCaptcha
		objTypes := map[string]attr.Type{
			"status_code": types.Int64Type,
			"type":        types.StringType,
			"url":         types.StringType,
			"file":        types.StringType,
		}
		if reflect.ValueOf(src).IsZero() {
			m.DdosCaptcha = types.ObjectNull(objTypes)
		} else {
			m.DdosCaptcha = types.ObjectValueMust(
				objTypes,
				map[string]attr.Value{
					"status_code": types.Int64Value(int64(src.StatusCode)),
					"type":        types.StringValue(src.Type),
					"url":         types.StringValue(src.Url),
					"file":        types.StringNull(),
				},
			)
		}
	}
}

// keepPlanned restores every value that was known in the plan after a write response
// was applied: Terraform requires applied values to equal planned ones, and a partial
// or defaulting response must not overwrite them. Unknown values keep the response's.
func (m *CustomPagesModel) keepPlanned(planned *CustomPagesModel) {
	if !planned.UnderConstruction.IsUnknown() {
		m.UnderConstruction = planned.UnderConstruction
	}
	if !planned.FirewallError.IsUnknown() {
		m.FirewallError = planned.FirewallError
	}
	if !planned.WafProtection.IsUnknown() {
		m.WafProtection = planned.WafProtection
	}
	if !planned.RateLimitExceeded.IsUnknown() {
		m.RateLimitExceeded = planned.RateLimitExceeded
	}
	if !planned.SecureLinkExpired.IsUnknown() {
		m.SecureLinkExpired = planned.SecureLinkExpired
	}
	if !planned.SecureLinkInvalid.IsUnknown() {
		m.SecureLinkInvalid = planned.SecureLinkInvalid
	}
	if !planned.Error500.IsUnknown() {
		m.Error500 = planned.Error500
	}
	if !planned.DdosJs.IsUnknown() {
		m.DdosJs = planned.DdosJs
	}
	if !planned.DdosCaptcha.IsUnknown() {
		m.DdosCaptcha = planned.DdosCaptcha
	}
	if !planned.Domain.IsUnknown() {
		m.Domain = planned.Domain
	}
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *CustomPagesModel) fillUnknowns() {
	var zero CustomPagesModel
	zero.FromClientModel(&client.CustomPages{})
	if m.UnderConstruction.IsUnknown() {
		m.UnderConstruction = zero.UnderConstruction
	}
	if m.FirewallError.IsUnknown() {
		m.FirewallError = zero.FirewallError
	}
	if m.WafProtection.IsUnknown() {
		m.WafProtection = zero.WafProtection
	}
	if m.RateLimitExceeded.IsUnknown() {
		m.RateLimitExceeded = zero.RateLimitExceeded
	}
	if m.SecureLinkExpired.IsUnknown() {
		m.SecureLinkExpired = zero.SecureLinkExpired
	}
	if m.SecureLinkInvalid.IsUnknown() {
		m.SecureLinkInvalid = zero.SecureLinkInvalid
	}
	if m.Error500.IsUnknown() {
		m.Error500 = zero.Error500
	}
	if m.DdosJs.IsUnknown() {
		m.DdosJs = zero.DdosJs
	}
	if m.DdosCaptcha.IsUnknown() {
		m.DdosCaptcha = zero.DdosCaptcha
	}
	if m.Domain.IsUnknown() {
		m.Domain = zero.Domain
	}
}
