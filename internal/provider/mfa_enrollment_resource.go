package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &MFAEnrollmentResource{}
	_ resource.ResourceWithImportState = &MFAEnrollmentResource{}
)

// NewMFAEnrollmentResource is a helper function to simplify the provider implementation.
func NewMFAEnrollmentResource() resource.Resource {
	return &MFAEnrollmentResource{}
}

// MFAEnrollmentResource defines the resource implementation.
type MFAEnrollmentResource struct {
	client *client.Client
}

// MFAEnrollmentResourceModel describes the resource data model.
type MFAEnrollmentResourceModel struct {
	ID      types.String `tfsdk:"id"`
	UserID  types.String `tfsdk:"user_id"`
	Type    types.String `tfsdk:"type"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

// Metadata sets the resource type name.
func (r *MFAEnrollmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mfa_enrollment"
}

// Schema defines the schema for the resource.
func (r *MFAEnrollmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "MFA enrollment resource for managing multi-factor authentication settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "MFA enrollment identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"user_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "User ID for MFA enrollment",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("totp"),
				MarkdownDescription: "MFA type (totp, sms, email) - default: totp",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether MFA is enabled (default: true)",
			},
		},
	}
}

// Configure configures the resource with the provider client.
func (r *MFAEnrollmentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Create creates a new MFA enrollment resource.
func (r *MFAEnrollmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data MFAEnrollmentResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateMFAEnrollmentRequest{
		Type:    data.Type.ValueString(),
		Enabled: data.Enabled.ValueBool(),
	}

	// Call API - Create MFA enrollment ticket first
	var enrollment models.MFAEnrollment
	path := r.client.BuildPath("/v1/users/{user_id}/auth/mfa-enrollment-ticket", map[string]string{
		"user_id": data.UserID.ValueString(),
	})

	err := r.client.Post(ctx, path, createReq, &enrollment)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("MFA enrollment", "create", err),
		)
		return
	}

	// Map response back to schema
	data.ID = types.StringValue(enrollment.ID)
	data.UserID = types.StringValue(enrollment.UserID)
	data.Type = types.StringValue(enrollment.Type)
	data.Enabled = types.BoolValue(enrollment.Enabled)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read refreshes the Terraform state with the latest data.
func (r *MFAEnrollmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MFAEnrollmentResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get MFA settings from API
	var authSettings struct {
		MFAEnabled            bool                          `json:"mfa_enabled"`
		AuthenticationMethods []models.AuthenticationMethod `json:"authentication_methods"`
	}

	path := r.client.BuildPath("/v1/users/{user_id}/auth/settings", map[string]string{
		"user_id": data.UserID.ValueString(),
	})

	err := r.client.Get(ctx, path, &authSettings)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("MFA enrollment", "read", err),
		)
		return
	}

	// Update the model with fresh data
	data.Enabled = types.BoolValue(authSettings.MFAEnabled)

	// Find the specific MFA method type
	for _, method := range authSettings.AuthenticationMethods {
		if method.Type == data.Type.ValueString() {
			data.ID = types.StringValue(method.ID)
			break
		}
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates an existing MFA enrollment resource.
func (r *MFAEnrollmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data MFAEnrollmentResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	updateReq := models.UpdateMFAEnrollmentRequest{
		Enabled: &[]bool{data.Enabled.ValueBool()}[0],
	}

	// Call API to enable/disable MFA
	path := r.client.BuildPath("/v1/users/{user_id}/auth/mfa", map[string]string{
		"user_id": data.UserID.ValueString(),
	})

	var response map[string]interface{}
	err := r.client.Put(ctx, path, updateReq, &response)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("MFA enrollment", "update", err),
		)
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes an MFA enrollment resource.
func (r *MFAEnrollmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data MFAEnrollmentResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Disable MFA by setting enabled to false
	updateReq := models.UpdateMFAEnrollmentRequest{
		Enabled: &[]bool{false}[0],
	}

	path := r.client.BuildPath("/v1/users/{user_id}/auth/mfa", map[string]string{
		"user_id": data.UserID.ValueString(),
	})

	var response map[string]interface{}
	err := r.client.Put(ctx, path, updateReq, &response)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("MFA enrollment", "delete", err),
		)
		return
	}

	// If there are specific authentication methods to delete
	if !data.ID.IsNull() && data.ID.ValueString() != "" {
		deletePath := r.client.BuildPath("/v1/users/{user_id}/auth/methods/{method_id}", map[string]string{
			"user_id":   data.UserID.ValueString(),
			"method_id": data.ID.ValueString(),
		})

		err = r.client.Delete(ctx, deletePath)
		if err != nil {
			// Log warning but don't fail - MFA might already be disabled
			resp.Diagnostics.AddWarning(
				"Authentication Method Deletion",
				fmt.Sprintf("Could not delete authentication method %s: %s", data.ID.ValueString(), err.Error()),
			)
		}
	}
}

// ImportState imports an existing MFA enrollment resource.
func (r *MFAEnrollmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import ID should be in format: user_id:method_id or just user_id
	parts := strings.Split(req.ID, ":")
	if len(parts) < 1 || len(parts) > 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			FormatImportError("MFA enrollment", req.ID, "user_id or user_id:method_id"),
		)
		return
	}

	userID := parts[0]
	if strings.TrimSpace(userID) == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			FormatImportError("MFA enrollment", req.ID, "user_id or user_id:method_id"),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), userID)...)

	if len(parts) == 2 {
		methodID := parts[1]
		if strings.TrimSpace(methodID) != "" {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), methodID)...)
		}
	}
}
