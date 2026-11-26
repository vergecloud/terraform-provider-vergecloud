package list

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ListsItemsModel is the Terraform model for lists_items.
type ListsItemsModel struct {
	Values  types.String `tfsdk:"values"`
	Message types.String `tfsdk:"message"`
	Id      types.String `tfsdk:"id"`
	ItemId  types.String `tfsdk:"item_id"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *ListsItemsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Values.IsNull() && !m.Values.IsUnknown() {
		var v json.RawMessage
		if err := json.Unmarshal([]byte(m.Values.ValueString()), &v); err != nil {
			return nil, fmt.Errorf("values: invalid JSON: %w", err)
		}
		out["values"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *ListsItemsModel) FromMap(c map[string]interface{}) {
	if v, ok := c["values"]; ok {
		if m.Values.IsNull() || m.Values.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Values = types.StringValue(string(b))
			}
		}
	} else if m.Values.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Values = types.StringNull()
	}
	if v, ok := c["message"].(string); ok {
		m.Message = types.StringValue(v)
	} else if m.Message.IsUnknown() {
		m.Message = types.StringNull()
	}
}
