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
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &OrganizationMemberResource{}
	_ resource.ResourceWithImportState = &OrganizationMemberResource{}
)

// NewOrganizationMemberResource creates a new organization member resource.
func NewOrganizationMemberResource() resource.Resource {
	return &OrganizationMemberResource{}
}

// OrganizationMemberResource defines the resource implementation.
type OrganizationMemberResource struct {
	client *vergecloud.VergeCloud
}

// OrganizationMemberResourceModel describes the resource data model.
type OrganizationMemberResourceModel struct {
	OrganizationID types.String `tfsdk:"organization_id"`
	ID             types.String `tfsdk:"id"`
	Email          types.String `tfsdk:"email"`
	Roles          types.List   `tfsdk:"roles"`
	Scope          types.String `tfsdk:"scope"`
	Domains        types.List   `tfsdk:"domains"`
	Status         types.String `tfsdk:"status"`
	InvitedAt      types.String `tfsdk:"invited_at"`
	JoinedAt       types.String `tfsdk:"joined_at"`
}

// Metadata sets the resource type name.
func (r *OrganizationMemberResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_organization_member"
}

// Schema defines the schema for the resource.
func (r *OrganizationMemberResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Organization member resource for managing VergeCloud organization members.",
		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Organization identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Member identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"email": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Member email address",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"roles": schema.ListAttribute{
				Required:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "List of roles assigned to the member (admin, member, viewer)",
			},
			"scope": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("organization"),
				MarkdownDescription: "Member scope (organization, domain)",
			},
			"domains": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "List of domains the member has access to (required when scope is 'domain')",
			},
			"status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Member status (pending, active, suspended)",
			},
			"invited_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Member invitation timestamp",
			},
			"joined_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Member join timestamp",
			},
		},
	}
}

// Configure configures the resource.
func (r *OrganizationMemberResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}
	vc, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud, got: %T", req.ProviderData),
		)
		return
	}
	r.client = vc
}

// Create creates a new organization member resource.
func (r *OrganizationMemberResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data OrganizationMemberResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before applying.",
		)
		return
	}

	// Optional: still validate configuration so users get faster feedback.
	if err := r.validateMemberConfiguration(&data); err != nil {
		resp.Diagnostics.AddError(
			"Invalid Configuration",
			fmt.Sprintf("Organization member configuration is invalid: %s", err),
		)
		return
	}

	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_member_resource")
	return
}

// Read reads the organization member resource.
func (r *OrganizationMemberResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data OrganizationMemberResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before applying.",
		)
		return
	}

	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_member_resource")
	return
}

// Update updates the organization member resource.
func (r *OrganizationMemberResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data OrganizationMemberResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before applying.",
		)
		return
	}

	if err := r.validateMemberConfiguration(&data); err != nil {
		resp.Diagnostics.AddError(
			"Invalid Configuration",
			fmt.Sprintf("Organization member configuration is invalid: %s", err),
		)
		return
	}

	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_member_resource")
	return
}

// Delete deletes the organization member resource.
func (r *OrganizationMemberResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data OrganizationMemberResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud SDK client is not configured. Please configure the provider before applying.",
		)
		return
	}

	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_member_resource")
	return
}

// ImportState imports an existing organization member resource.
func (r *OrganizationMemberResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: organization_id:member_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: organization_id:member_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// Helper methods

// validateMemberConfiguration validates the member configuration.
func (r *OrganizationMemberResource) validateMemberConfiguration(
	data *OrganizationMemberResourceModel,
) error {
	scope := data.Scope.ValueString()

	if scope == "domain" {
		if data.Domains.IsNull() || len(data.Domains.Elements()) == 0 {
			return fmt.Errorf("domains is required when scope is 'domain'")
		}
	}

	return nil
}

// buildMemberRequest builds the request body for organization member API calls.
func (r *OrganizationMemberResource) buildMemberRequest(
	data *OrganizationMemberResourceModel,
) map[string]interface{} {
	request := map[string]interface{}{
		"email": data.Email.ValueString(),
		"scope": data.Scope.ValueString(),
	}

	if !data.Roles.IsNull() {
		var roles []string
		data.Roles.ElementsAs(context.Background(), &roles, false)
		request["roles"] = roles
	}

	if !data.Domains.IsNull() {
		var domains []string
		data.Domains.ElementsAs(context.Background(), &domains, false)
		request["Domains"] = domains
	}

	return request
}

// mapMemberToModel removed: Pending SDK migration, CRUD operations are replaced by diagnostics.
