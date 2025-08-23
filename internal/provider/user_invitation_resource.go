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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &UserInvitationResource{}
	_ resource.ResourceWithImportState = &UserInvitationResource{}
)

// NewUserInvitationResource is a helper function to simplify the provider implementation.
func NewUserInvitationResource() resource.Resource {
	return &UserInvitationResource{}
}

// UserInvitationResource defines the resource implementation.
type UserInvitationResource struct {
	client *client.Client
}

// UserInvitationResourceModel describes the resource data model.
type UserInvitationResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Email               types.String `tfsdk:"email"`
	Role                types.String `tfsdk:"role"`
	Status              types.String `tfsdk:"status"`
	SendInvitationEmail types.Bool   `tfsdk:"send_invitation_email"`
	ExpiresAt           types.String `tfsdk:"expires_at"`
}

// Metadata sets the resource type name.
func (r *UserInvitationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_invitation"
}

// Schema defines the schema for the resource.
func (r *UserInvitationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "User invitation resource for managing VergeCloud user invitations.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Invitation identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"email": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Email address of the user to invite",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"role": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Role to assign to the invited user",
			},
			"send_invitation_email": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether to send an invitation email (default: true)",
			},
			"status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current status of the invitation",
			},
			"expires_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Expiration date of the invitation",
			},
		},
	}
}

// Configure configures the resource with the provider client.
func (r *UserInvitationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Create creates a new user invitation resource.
func (r *UserInvitationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data UserInvitationResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateUserInvitationRequest{
		Email:               data.Email.ValueString(),
		Role:                data.Role.ValueString(),
		SendInvitationEmail: data.SendInvitationEmail.ValueBool(),
	}

	// Call API
	var invitation models.UserInvitation
	err := r.client.Post(ctx, "/v1/users/invitations", createReq, &invitation)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user invitation", "create", err),
		)
		return
	}

	// Map response back to schema
	data.ID = types.StringValue(invitation.ID)
	data.Email = types.StringValue(invitation.Email)
	data.Role = types.StringValue(invitation.Role)
	data.Status = types.StringValue(invitation.Status)
	if !invitation.ExpiresAt.IsZero() {
		data.ExpiresAt = types.StringValue(invitation.ExpiresAt.Format("2006-01-02T15:04:05Z"))
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read refreshes the Terraform state with the latest data.
func (r *UserInvitationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data UserInvitationResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get invitation from API
	var invitation models.UserInvitation
	path := r.client.BuildPath("/v1/users/invitations/{invitation_id}", map[string]string{
		"invitation_id": data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &invitation)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user invitation", "read", err),
		)
		return
	}

	// Update the model with fresh data
	data.Email = types.StringValue(invitation.Email)
	data.Role = types.StringValue(invitation.Role)
	data.Status = types.StringValue(invitation.Status)
	if !invitation.ExpiresAt.IsZero() {
		data.ExpiresAt = types.StringValue(invitation.ExpiresAt.Format("2006-01-02T15:04:05Z"))
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates an existing user invitation resource.
func (r *UserInvitationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data UserInvitationResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// User invitations typically cannot be updated after creation
	// Only role updates might be supported
	updateReq := map[string]interface{}{
		"role": data.Role.ValueString(),
	}

	// Call API
	var invitation models.UserInvitation
	path := r.client.BuildPath("/v1/users/invitations/{invitation_id}", map[string]string{
		"invitation_id": data.ID.ValueString(),
	})

	err := r.client.Patch(ctx, path, updateReq, &invitation)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user invitation", "update", err),
		)
		return
	}

	// Update the model with response data
	data.Role = types.StringValue(invitation.Role)
	data.Status = types.StringValue(invitation.Status)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a user invitation resource.
func (r *UserInvitationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data UserInvitationResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delete invitation via API
	path := r.client.BuildPath("/v1/users/invitations/{invitation_id}", map[string]string{
		"invitation_id": data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("user invitation", "delete", err),
		)
		return
	}
}

// ImportState imports an existing user invitation resource.
func (r *UserInvitationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import ID should be the invitation ID
	if strings.TrimSpace(req.ID) == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			FormatImportError("user invitation", req.ID, "invitation_id"),
		)
		return
	}

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
