package transport_layer_proxies

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// TransportLayerProxiesModel is the Terraform model for transport_layer_proxies.
type TransportLayerProxiesModel struct {
	AppName               types.String `tfsdk:"app_name"`
	Description           types.String `tfsdk:"description"`
	Domain                types.String `tfsdk:"domain"`
	Ip                    types.String `tfsdk:"ip"`
	Port                  types.Int64  `tfsdk:"port"`
	ProxyProtocol         types.String `tfsdk:"proxy_protocol"`
	BalanceAlgorithm      types.String `tfsdk:"balance_algorithm"`
	Servers               types.List   `tfsdk:"servers"`
	FirewallDefaultAction types.String `tfsdk:"firewall_default_action"`
	Firewalls             types.List   `tfsdk:"firewalls"`
	Id                    types.String `tfsdk:"id"`
	CreatedAt             types.String `tfsdk:"created_at"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *TransportLayerProxiesModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.AppName.IsNull() && !m.AppName.IsUnknown() {
		out["app_name"] = m.AppName.ValueString()
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		out["description"] = m.Description.ValueString()
	}
	if !m.Domain.IsNull() && !m.Domain.IsUnknown() {
		out["domain"] = m.Domain.ValueString()
	}
	if !m.Ip.IsNull() && !m.Ip.IsUnknown() {
		out["ip"] = m.Ip.ValueString()
	}
	if !m.Port.IsNull() && !m.Port.IsUnknown() {
		out["port"] = m.Port.ValueInt64()
	}
	if !m.ProxyProtocol.IsNull() && !m.ProxyProtocol.IsUnknown() {
		out["proxy_protocol"] = m.ProxyProtocol.ValueString()
	}
	if !m.BalanceAlgorithm.IsNull() && !m.BalanceAlgorithm.IsUnknown() {
		out["balance_algorithm"] = m.BalanceAlgorithm.ValueString()
	}
	if !m.Servers.IsNull() && !m.Servers.IsUnknown() {
		v, err := client.ToAPI(m.Servers, client.Paths{})
		if err != nil {
			return nil, fmt.Errorf("servers: %w", err)
		}
		out["servers"] = v
	}
	if !m.FirewallDefaultAction.IsNull() && !m.FirewallDefaultAction.IsUnknown() {
		out["firewall_default_action"] = m.FirewallDefaultAction.ValueString()
	}
	if !m.Firewalls.IsNull() && !m.Firewalls.IsUnknown() {
		v, err := client.ToAPI(m.Firewalls, client.Paths{JSON: []string{"match"}})
		if err != nil {
			return nil, fmt.Errorf("firewalls: %w", err)
		}
		out["firewalls"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *TransportLayerProxiesModel) FromMap(c map[string]interface{}) {
	if v, ok := c["app_name"].(string); ok {
		m.AppName = types.StringValue(v)
	} else if m.AppName.IsUnknown() {
		m.AppName = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if v, ok := c["domain"].(string); ok {
		m.Domain = types.StringValue(v)
	} else if m.Domain.IsUnknown() {
		m.Domain = types.StringNull()
	}
	if v, ok := c["ip"].(string); ok {
		m.Ip = types.StringValue(v)
	} else if m.Ip.IsUnknown() {
		m.Ip = types.StringNull()
	}
	if v, ok := client.Int64(c["port"]); ok {
		m.Port = types.Int64Value(v)
	} else if m.Port.IsUnknown() {
		m.Port = types.Int64Null()
	}
	if v, ok := c["proxy_protocol"].(string); ok {
		m.ProxyProtocol = types.StringValue(v)
	} else if m.ProxyProtocol.IsUnknown() {
		m.ProxyProtocol = types.StringNull()
	}
	if v, ok := c["balance_algorithm"].(string); ok {
		m.BalanceAlgorithm = types.StringValue(v)
	} else if m.BalanceAlgorithm.IsUnknown() {
		m.BalanceAlgorithm = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Servers = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"address": types.StringType,
		"port":    types.Int64Type,
		"weight":  types.Int64Type,
		"check":   types.StringType,
		"fall":    types.Int64Type,
		"inter":   types.Int64Type,
		"rise":    types.Int64Type,
	}}}, m.Servers, c["servers"], true, client.Paths{}).(types.List)
	if v, ok := c["firewall_default_action"].(string); ok {
		m.FirewallDefaultAction = types.StringValue(v)
	} else if m.FirewallDefaultAction.IsUnknown() {
		m.FirewallDefaultAction = types.StringNull()
	}
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Firewalls = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"access":      types.StringType,
		"name":        types.StringType,
		"description": types.StringType,
		"type":        types.StringType,
		"match":       types.StringType,
		"active":      types.BoolType,
	}}}, m.Firewalls, c["firewalls"], true, client.Paths{JSON: []string{"match"}}).(types.List)
	if v, ok := c["id"].(string); ok {
		m.Id = types.StringValue(v)
	} else if m.Id.IsUnknown() {
		m.Id = types.StringNull()
	}
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else if m.CreatedAt.IsUnknown() {
		m.CreatedAt = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *TransportLayerProxiesModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["app_name"].(string); ok {
		m.AppName = types.StringValue(v)
	} else if !keepConfigured || m.AppName.IsUnknown() {
		m.AppName = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else if !keepConfigured || m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if v, ok := c["ip"].(string); ok {
		m.Ip = types.StringValue(v)
	} else if !keepConfigured || m.Ip.IsUnknown() {
		m.Ip = types.StringNull()
	}
	if v, ok := client.Int64(c["port"]); ok {
		m.Port = types.Int64Value(v)
	} else if !keepConfigured || m.Port.IsUnknown() {
		m.Port = types.Int64Null()
	}
	if v, ok := c["proxy_protocol"].(string); ok {
		m.ProxyProtocol = types.StringValue(v)
	} else if !keepConfigured || m.ProxyProtocol.IsUnknown() {
		m.ProxyProtocol = types.StringNull()
	}
	if v, ok := c["balance_algorithm"].(string); ok {
		m.BalanceAlgorithm = types.StringValue(v)
	} else if !keepConfigured || m.BalanceAlgorithm.IsUnknown() {
		m.BalanceAlgorithm = types.StringNull()
	}
	m.Servers = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"address": types.StringType,
		"port":    types.Int64Type,
		"weight":  types.Int64Type,
		"check":   types.StringType,
		"fall":    types.Int64Type,
		"inter":   types.Int64Type,
		"rise":    types.Int64Type,
	}}}, m.Servers, c["servers"], keepConfigured, client.Paths{}).(types.List)
	if v, ok := c["firewall_default_action"].(string); ok {
		m.FirewallDefaultAction = types.StringValue(v)
	} else if !keepConfigured || m.FirewallDefaultAction.IsUnknown() {
		m.FirewallDefaultAction = types.StringNull()
	}
	m.Firewalls = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"access":      types.StringType,
		"name":        types.StringType,
		"description": types.StringType,
		"type":        types.StringType,
		"match":       types.StringType,
		"active":      types.BoolType,
	}}}, m.Firewalls, c["firewalls"], keepConfigured, client.Paths{JSON: []string{"match"}}).(types.List)
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else if !keepConfigured || m.CreatedAt.IsUnknown() {
		m.CreatedAt = types.StringNull()
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *TransportLayerProxiesModel) keepPlanned(planned *TransportLayerProxiesModel) {
	m.AppName = client.KeepKnown(planned.AppName, m.AppName).(types.String)
	m.Description = client.KeepKnown(planned.Description, m.Description).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
	m.Ip = client.KeepKnown(planned.Ip, m.Ip).(types.String)
	m.Port = client.KeepKnown(planned.Port, m.Port).(types.Int64)
	m.ProxyProtocol = client.KeepKnown(planned.ProxyProtocol, m.ProxyProtocol).(types.String)
	m.BalanceAlgorithm = client.KeepKnown(planned.BalanceAlgorithm, m.BalanceAlgorithm).(types.String)
	m.Servers = client.KeepKnown(planned.Servers, m.Servers).(types.List)
	m.FirewallDefaultAction = client.KeepKnown(planned.FirewallDefaultAction, m.FirewallDefaultAction).(types.String)
	m.Firewalls = client.KeepKnown(planned.Firewalls, m.Firewalls).(types.List)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.CreatedAt = client.KeepKnown(planned.CreatedAt, m.CreatedAt).(types.String)
}
