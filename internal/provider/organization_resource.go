package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &OrganizationResource{}
	_ resource.ResourceWithImportState = &OrganizationResource{}
)

// NewOrganizationResource creates a new organization resource.
func NewOrganizationResource() resource.Resource {
	return &OrganizationResource{}
}

// OrganizationResource defines the resource implementation.
type OrganizationResource struct {
	client *vergecloud.VergeCloud
}

// OrganizationResourceModel describes the resource data model.
type OrganizationResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Website     types.String `tfsdk:"website"`
	Industry    types.String `tfsdk:"industry"`
	Size        types.String `tfsdk:"size"`
	Country     types.String `tfsdk:"country"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

// Metadata sets the resource type name.
func (r *OrganizationResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

// Schema defines the schema for the resource.
func (r *OrganizationResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Organization resource for managing VergeCloud organizations.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Organization identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Organization name",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Organization description",
			},
			"website": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Organization website URL",
			},
			"industry": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Organization industry",
			},
			"size": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Organization size (small, medium, large, enterprise)",
			},
			"country": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Organization country code (ISO 3166-1 alpha-2)",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Organization creation timestamp",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Organization last update timestamp",
			},
		},
	}
}

// Configure configures the resource.
func (r *OrganizationResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

// Create creates a new organization resource.
func (r *OrganizationResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data OrganizationResourceModel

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

	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_resource")
	return
}

// Read reads the organization resource.
func (r *OrganizationResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data OrganizationResourceModel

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

	// Pending SDK migration placeholder until vergecloud-go exposes organization endpoints
	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_resource")
	return
}

// Update updates the organization resource.
func (r *OrganizationResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data OrganizationResourceModel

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

	// Pending SDK migration placeholder until vergecloud-go exposes organization endpoints
	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_resource")
	return
}

// Delete deletes the organization resource.
func (r *OrganizationResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data OrganizationResourceModel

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

	// Pending SDK migration placeholder until vergecloud-go exposes organization endpoints
	AddPendingSDKMigration(&resp.Diagnostics, "resource", "organization_resource")
	return
}

// ImportState imports an existing organization resource.
func (r *OrganizationResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: organization_id
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// Helper methods removed: Pending SDK migration, CRUD operations are replaced by diagnostics.
