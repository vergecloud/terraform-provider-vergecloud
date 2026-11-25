package transport_layer_proxies

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
	Servers               types.String `tfsdk:"servers"`
	FirewallDefaultAction types.String `tfsdk:"firewall_default_action"`
	Firewalls             types.String `tfsdk:"firewalls"`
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
		var v interface{}
		if err := json.Unmarshal([]byte(m.Servers.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("servers: invalid JSON: %w", err)
		}
		out["servers"] = v
	}
	if !m.FirewallDefaultAction.IsNull() && !m.FirewallDefaultAction.IsUnknown() {
		out["firewall_default_action"] = m.FirewallDefaultAction.ValueString()
	}
	if !m.Firewalls.IsNull() && !m.Firewalls.IsUnknown() {
		var v interface{}
		if err := json.Unmarshal([]byte(m.Firewalls.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("firewalls: invalid JSON: %w", err)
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
	if v, ok := c["port"].(float64); ok {
		m.Port = types.Int64Value(int64(v))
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
	if v, ok := c["servers"]; ok {
		if m.Servers.IsNull() || m.Servers.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Servers = types.StringValue(string(b))
			}
		}
	} else if m.Servers.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Servers = types.StringNull()
	}
	if v, ok := c["firewall_default_action"].(string); ok {
		m.FirewallDefaultAction = types.StringValue(v)
	} else if m.FirewallDefaultAction.IsUnknown() {
		m.FirewallDefaultAction = types.StringNull()
	}
	if v, ok := c["firewalls"]; ok {
		if m.Firewalls.IsNull() || m.Firewalls.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Firewalls = types.StringValue(string(b))
			}
		}
	} else if m.Firewalls.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Firewalls = types.StringNull()
	}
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
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *TransportLayerProxiesModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["app_name"].(string); ok {
		m.AppName = types.StringValue(v)
	} else {
		m.AppName = types.StringNull()
	}
	if v, ok := c["description"].(string); ok {
		m.Description = types.StringValue(v)
	} else {
		m.Description = types.StringNull()
	}
	if v, ok := c["ip"].(string); ok {
		m.Ip = types.StringValue(v)
	} else {
		m.Ip = types.StringNull()
	}
	if v, ok := c["port"].(float64); ok {
		m.Port = types.Int64Value(int64(v))
	} else {
		m.Port = types.Int64Null()
	}
	if v, ok := c["proxy_protocol"].(string); ok {
		m.ProxyProtocol = types.StringValue(v)
	} else {
		m.ProxyProtocol = types.StringNull()
	}
	if v, ok := c["balance_algorithm"].(string); ok {
		m.BalanceAlgorithm = types.StringValue(v)
	} else {
		m.BalanceAlgorithm = types.StringNull()
	}
	if keepConfiguredJSON && !m.Servers.IsNull() && !m.Servers.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["servers"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Servers.IsNull() && !m.Servers.IsUnknown() &&
				json.Unmarshal([]byte(m.Servers.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Servers = types.StringValue(string(b))
			}
		}
	} else {
		m.Servers = types.StringNull()
	}
	if v, ok := c["firewall_default_action"].(string); ok {
		m.FirewallDefaultAction = types.StringValue(v)
	} else {
		m.FirewallDefaultAction = types.StringNull()
	}
	if keepConfiguredJSON && !m.Firewalls.IsNull() && !m.Firewalls.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["firewalls"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Firewalls.IsNull() && !m.Firewalls.IsUnknown() &&
				json.Unmarshal([]byte(m.Firewalls.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Firewalls = types.StringValue(string(b))
			}
		}
	} else {
		m.Firewalls = types.StringNull()
	}
	if v, ok := c["created_at"].(string); ok {
		m.CreatedAt = types.StringValue(v)
	} else {
		m.CreatedAt = types.StringNull()
	}
}
