package tfhelper

import (
	"math"

	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
)

// StringValue converts an optional SDK string into a Terraform value.
func StringValue(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}

	return types.StringValue(*value)
}

// Int32Value converts an optional SDK int32 into a Terraform value.
func Int32Value(value *int32) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}

	return types.Int64Value(int64(*value))
}

// BoolValue converts an optional SDK bool into a Terraform value.
func BoolValue(value *bool) types.Bool {
	if value == nil {
		return types.BoolNull()
	}

	return types.BoolValue(*value)
}

// NullableStringValue converts an SDK nullable string into a Terraform value.
func NullableStringValue(value cdn.NullableString) types.String {
	converted := value.Get()
	if converted == nil {
		return types.StringNull()
	}

	return types.StringValue(*converted)
}

// NullableInt32Value converts an SDK nullable int32 into a Terraform value.
func NullableInt32Value(value cdn.NullableInt32) types.Int64 {
	converted := value.Get()
	if converted == nil {
		return types.Int64Null()
	}

	return types.Int64Value(int64(*converted))
}

// NullableBoolValue converts an SDK nullable bool into a Terraform value.
func NullableBoolValue(value cdn.NullableBool) types.Bool {
	converted := value.Get()
	if converted == nil {
		return types.BoolNull()
	}

	return types.BoolValue(*converted)
}

// StringPtr returns a pointer for a configured string value, or nil when unset.
func StringPtr(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	converted := value.ValueString()

	return &converted
}

// Int32Ptr returns a pointer for a configured int value, or nil when unset.
func Int32Ptr(value types.Int64) *int32 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	converted := Int32(value)

	return &converted
}

// Int32 narrows an int64 Terraform value to int32, saturating at the bounds.
func Int32(value types.Int64) int32 {
	return clampInt32(value.ValueInt64())
}

// clampInt32 saturates an int64 at the int32 range instead of wrapping.
func clampInt32(v int64) int32 {
	switch {
	case v > math.MaxInt32:
		return math.MaxInt32
	case v < math.MinInt32:
		return math.MinInt32
	default:
		return int32(v)
	}
}

// BoolPtr returns a pointer for a configured bool value, or nil when unset.
func BoolPtr(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	converted := value.ValueBool()

	return &converted
}

// NullableString returns a set SDK nullable string, or an unset value.
func NullableString(value types.String) cdn.NullableString {
	converted := StringPtr(value)
	if converted == nil {
		return cdn.NullableString{}
	}

	return *cdn.NewNullableString(converted)
}

// NullableInt32 returns a set SDK nullable int32, or an unset value.
func NullableInt32(value types.Int64) cdn.NullableInt32 {
	converted := Int32Ptr(value)
	if converted == nil {
		return cdn.NullableInt32{}
	}

	return *cdn.NewNullableInt32(converted)
}

// NullableBool returns a set SDK nullable bool, or an unset value.
func NullableBool(value types.Bool) cdn.NullableBool {
	converted := BoolPtr(value)
	if converted == nil {
		return cdn.NullableBool{}
	}

	return *cdn.NewNullableBool(converted)
}
