package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &UserResource{}
	_ resource.ResourceWithImportState = &UserResource{}
)

// NewUserResource is a helper function to simplify the provider implementation.
func NewUserResource() resource.Resource {
	return &UserResource{}
}

// UserResource defines the resource implementation.
type UserResource struct {
	client *client.Client
}

// UserResourceModel describes the resource data model.
type UserResourceModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Email    types.String `tfsdk:"email"`
	Language types.String `tfsdk:"language"`
	TimeZone types.String `tfsdk:"time_zone"`
	Theme    types.String `tfsdk:"theme"`
}

// Metadata sets the resource type name.
func (r *UserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

// Schema defines the schema for the resource.
func (r *UserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "User resource for managing VergeCloud users.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "User identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "User's full name",
			},
			"email": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "User's email address",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"language": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("en"),
				MarkdownDescription: "User's preferred language (default: en)",
			},
			"time_zone": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("UTC"),
				MarkdownDescription: "User's time zone (default: UTC)",
			},
			"theme": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("light"),
				MarkdownDescription: "User's preferred theme (default: light)",
			},
		},
	}
}

// Configure configures the resource with the provider client.
func (r *UserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

// Create creates a new user resource.
func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data UserResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateUserRequest{
		Name:     data.Name.ValueString(),
		Email:    data.Email.ValueString(),
		Language: data.Language.ValueString(),
		TimeZone: data.TimeZone.ValueString(),
		Theme:    data.Theme.ValueString(),
	}

	// Call API
	var user models.User
	err := r.client.Post(ctx, "/v1/users", createReq, &user)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user", "create", err),
		)
		return
	}

	// Map response back to schema
	data.ID = types.StringValue(user.ID)
	data.Name = types.StringValue(user.Name)
	data.Email = types.StringValue(user.Email)
	data.Language = types.StringValue(user.Language)
	data.TimeZone = types.StringValue(user.TimeZone)
	data.Theme = types.StringValue(user.Theme)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read refreshes the Terraform state with the latest data.
func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data UserResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get user from API
	var user models.User
	path := r.client.BuildPath("/v1/users/{user}", map[string]string{
		"user": data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &user)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user", "read", err),
		)
		return
	}

	// Update the model with fresh data
	data.Name = types.StringValue(user.Name)
	data.Email = types.StringValue(user.Email)
	data.Language = types.StringValue(user.Language)
	data.TimeZone = types.StringValue(user.TimeZone)
	data.Theme = types.StringValue(user.Theme)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates an existing user resource.
func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data UserResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	updateReq := models.UpdateUserRequest{
		Name:     data.Name.ValueString(),
		Language: data.Language.ValueString(),
		TimeZone: data.TimeZone.ValueString(),
		Theme:    data.Theme.ValueString(),
	}

	// Call API
	var user models.User
	path := r.client.BuildPath("/v1/users/{user}", map[string]string{
		"user": data.ID.ValueString(),
	})

	err := r.client.Patch(ctx, path, updateReq, &user)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user", "update", err),
		)
		return
	}

	// Update the model with response data
	data.Name = types.StringValue(user.Name)
	data.Language = types.StringValue(user.Language)
	data.TimeZone = types.StringValue(user.TimeZone)
	data.Theme = types.StringValue(user.Theme)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a user resource.
func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data UserResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delete user via API
	path := r.client.BuildPath("/v1/users/{user}", map[string]string{
		"user": data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user", "delete", err),
		)
		return
	}
}

// ImportState imports an existing user resource.
func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import ID should be the user ID
	if strings.TrimSpace(req.ID) == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			FormatImportError("user", req.ID, "user_id"),
		)
		return
	}

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
