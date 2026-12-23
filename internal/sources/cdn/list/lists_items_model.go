package list

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

// ListsItemsModel is the Terraform model for lists_items.
type ListsItemsModel struct {
	Values  types.List   `tfsdk:"values"`
	Message types.String `tfsdk:"message"`
	Id      types.String `tfsdk:"id"`
	ItemId  types.String `tfsdk:"item_id"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *ListsItemsModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.Values.IsNull() && !m.Values.IsUnknown() {
		v, err := client.ToAPI(m.Values, client.Paths{JSON: []string{"value"}})
		if err != nil {
			return nil, fmt.Errorf("values: %w", err)
		}
		out["values"] = v
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *ListsItemsModel) FromMap(c map[string]interface{}) {
	// Known configured values win; only unknown (unset) ones take the response's.
	m.Values = client.FromAPI(types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
		"value": types.StringType,
		"desc":  types.StringType,
	}}}, m.Values, c["values"], true, client.Paths{JSON: []string{"value"}}).(types.List)
	if v, ok := c["message"].(string); ok {
		m.Message = types.StringValue(v)
	} else if m.Message.IsUnknown() {
		m.Message = types.StringNull()
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *ListsItemsModel) keepPlanned(planned *ListsItemsModel) {
	m.Values = client.KeepKnown(planned.Values, m.Values).(types.List)
	m.Message = client.KeepKnown(planned.Message, m.Message).(types.String)
	m.Id = client.KeepKnown(planned.Id, m.Id).(types.String)
	m.ItemId = client.KeepKnown(planned.ItemId, m.ItemId).(types.String)
}
