package global_waf

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// GlobalWafModel is the Terraform model for global_waf.
type GlobalWafModel struct {
	Presets  types.List `tfsdk:"presets"`
	Packages types.List `tfsdk:"packages"`
}

// FromClientModel updates the Terraform model from a client model.
func (m *GlobalWafModel) FromClientModel(c *client.WafPresets) {
	{
		objType := types.ObjectType{AttrTypes: map[string]attr.Type{
			"id":          types.StringType,
			"name":        types.StringType,
			"description": types.StringType,
			"packages":    types.StringType,
		}}
		elems := make([]attr.Value, 0, len(c.Presets))
		for _, it := range c.Presets {
			elems = append(elems, types.ObjectValueMust(objType.AttrTypes, map[string]attr.Value{
				"id":          types.StringValue(it.Id),
				"name":        types.StringValue(it.Name),
				"description": types.StringValue(it.Description),
				"packages":    types.StringNull(),
			}))
		}
		m.Presets = types.ListValueMust(objType, elems)
	}
	{
		objType := types.ObjectType{AttrTypes: map[string]attr.Type{
			"id":                types.StringType,
			"name":              types.StringType,
			"provider":          types.StringType,
			"params_schema":     types.StringType,
			"disabled_rules":    types.ListType{ElemType: types.StringType},
			"disabled_rulesets": types.ListType{ElemType: types.StringType},
		}}
		elems := make([]attr.Value, 0, len(c.Packages))
		for _, it := range c.Packages {
			elems = append(elems, types.ObjectValueMust(objType.AttrTypes, map[string]attr.Value{
				"id":            types.StringValue(it.Id),
				"name":          types.StringValue(it.Name),
				"provider":      types.StringNull(),
				"params_schema": types.StringNull(),
				"disabled_rules": func() types.List {
					vs := make([]attr.Value, len(it.DisabledRules))
					for i, x := range it.DisabledRules {
						vs[i] = types.StringValue(x)
					}
					return types.ListValueMust(types.StringType, vs)
				}(),
				"disabled_rulesets": func() types.List {
					vs := make([]attr.Value, len(it.DisabledRulesets))
					for i, x := range it.DisabledRulesets {
						vs[i] = types.StringValue(x)
					}
					return types.ListValueMust(types.StringType, vs)
				}(),
			}))
		}
		m.Packages = types.ListValueMust(objType, elems)
	}
}

// keepPlanned restores every value that was known in the plan after a write response
// was applied: Terraform requires applied values to equal planned ones, and a partial
// or defaulting response must not overwrite them. Unknown values, nested ones too,
// take the response's (see client.KeepKnown).
func (m *GlobalWafModel) keepPlanned(planned *GlobalWafModel) {
	m.Presets = client.KeepKnown(planned.Presets, m.Presets).(types.List)
	m.Packages = client.KeepKnown(planned.Packages, m.Packages).(types.List)
}

// fillUnknowns gives attributes still unknown after a write (no usable response and
// no read back) the value an empty API object maps to, so no unknown reaches state.
func (m *GlobalWafModel) fillUnknowns() {
	var zero GlobalWafModel
	zero.FromClientModel(&client.WafPresets{})
	m.Presets = client.KeepKnown(m.Presets, zero.Presets).(types.List)
	m.Packages = client.KeepKnown(m.Packages, zero.Packages).(types.List)
}
