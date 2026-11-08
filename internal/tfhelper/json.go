package tfhelper

import (
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// JSONAttribute returns a string attribute that holds a JSON document.
// It is used for complex API objects so resources stay small while still
// exposing every field supported by the API.
func JSONAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description + " (JSON)",
		Optional:            true,
		Computed:            true,
	}
}

// MarshalJSON encodes a value for storage in a JSON string attribute.
func MarshalJSON(value any) (string, error) {
	if value == nil {
		return "", nil
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("encode JSON: %w", err)
	}

	return string(payload), nil
}

// UnmarshalJSON decodes a JSON string attribute into value.
func UnmarshalJSON(value types.String, target any) error {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil
	}

	if err := json.Unmarshal([]byte(value.ValueString()), target); err != nil {
		return fmt.Errorf("decode JSON: %w", err)
	}

	return nil
}

// JSONStringOrNull returns a types.String for a JSON payload produced by MarshalJSON.
func JSONStringOrNull(value any) types.String {
	payload, err := MarshalJSON(value)
	if err != nil || payload == "" || payload == "null" {
		return types.StringNull()
	}

	return types.StringValue(payload)
}
