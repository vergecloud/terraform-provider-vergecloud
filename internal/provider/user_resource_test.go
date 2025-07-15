package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestUserResource_Schema(t *testing.T) {
	userResource := &UserResource{}

	ctx := context.Background()
	req := resource.SchemaRequest{}
	resp := &resource.SchemaResponse{}

	userResource.Schema(ctx, req, resp)

	// Verify schema has required attributes
	assert.NotNil(t, resp.Schema)
	assert.Contains(t, resp.Schema.Attributes, "id")
	assert.Contains(t, resp.Schema.Attributes, "name")
	assert.Contains(t, resp.Schema.Attributes, "email")
	assert.Contains(t, resp.Schema.Attributes, "language")
	assert.Contains(t, resp.Schema.Attributes, "time_zone")
	assert.Contains(t, resp.Schema.Attributes, "theme")
}

func TestUserResource_Metadata(t *testing.T) {
	userResource := &UserResource{}

	ctx := context.Background()
	req := resource.MetadataRequest{
		ProviderTypeName: "vergecloud",
	}
	resp := &resource.MetadataResponse{}

	userResource.Metadata(ctx, req, resp)

	assert.Equal(t, "vergecloud_user", resp.TypeName)
}

func TestUserResourceModel_Validation(t *testing.T) {
	// Test that the model can be created with valid data
	model := UserResourceModel{
		ID:       types.StringValue("user-123"),
		Name:     types.StringValue("Test User"),
		Email:    types.StringValue("test@example.com"),
		Language: types.StringValue("en"),
		TimeZone: types.StringValue("UTC"),
		Theme:    types.StringValue("light"),
	}

	assert.Equal(t, "user-123", model.ID.ValueString())
	assert.Equal(t, "Test User", model.Name.ValueString())
	assert.Equal(t, "test@example.com", model.Email.ValueString())
	assert.Equal(t, "en", model.Language.ValueString())
	assert.Equal(t, "UTC", model.TimeZone.ValueString())
	assert.Equal(t, "light", model.Theme.ValueString())
}

func TestNewUserResource(t *testing.T) {
	resource := NewUserResource()
	assert.NotNil(t, resource)
	assert.IsType(t, &UserResource{}, resource)
}
