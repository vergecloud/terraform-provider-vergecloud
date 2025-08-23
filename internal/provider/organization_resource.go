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
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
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
	client *client.Client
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

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	r.client = client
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

	// Build request body
	requestBody := r.buildOrganizationRequest(&data)

	// Create organization
	var organization models.Organization
	err := r.client.Post(ctx, "/v1/organizations", requestBody, &organization)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create organization, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapOrganizationToModel(&organization, &data)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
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

	// Get organization from API
	path := r.client.BuildPath("/v1/organizations/{id}", map[string]string{
		"id": data.ID.ValueString(),
	})

	var organization models.Organization
	err := r.client.Get(ctx, path, &organization)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read organization, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapOrganizationToModel(&organization, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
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

	// Build request body
	requestBody := r.buildOrganizationRequest(&data)

	// Update organization
	path := r.client.BuildPath("/v1/organizations/{id}", map[string]string{
		"id": data.ID.ValueString(),
	})

	var organization models.Organization
	err := r.client.Put(ctx, path, requestBody, &organization)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update organization, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapOrganizationToModel(&organization, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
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

	path := r.client.BuildPath("/v1/organizations/{id}", map[string]string{
		"id": data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete organization, got error: %s", err),
		)

		return
	}
}

// ImportState imports an existing organization resource.
func (r *OrganizationResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: organization_id
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// Helper methods

// buildOrganizationRequest builds the request body for organization API calls.
func (r *OrganizationResource) buildOrganizationRequest(data *OrganizationResourceModel) map[string]interface{} {
	request := map[string]interface{}{
		"name": data.Name.ValueString(),
	}

	if !data.Description.IsNull() {
		request["description"] = data.Description.ValueString()
	}

	if !data.Website.IsNull() {
		request["website"] = data.Website.ValueString()
	}

	if !data.Industry.IsNull() {
		request["industry"] = data.Industry.ValueString()
	}

	if !data.Size.IsNull() {
		request["size"] = data.Size.ValueString()
	}

	if !data.Country.IsNull() {
		request["country"] = data.Country.ValueString()
	}

	return request
}

// mapOrganizationToModel maps organization API response to the Terraform model.
func (r *OrganizationResource) mapOrganizationToModel(
	organization *models.Organization,
	data *OrganizationResourceModel,
) {
	data.ID = types.StringValue(organization.ID)
	data.Name = types.StringValue(organization.Name)
	data.Description = types.StringValue(organization.Description)
	data.Website = types.StringValue(organization.Website)
	data.Industry = types.StringValue(organization.Industry)
	data.Size = types.StringValue(organization.Size)
	data.Country = types.StringValue(organization.Country)
	if !organization.CreatedAt.IsZero() {
		data.CreatedAt = types.StringValue(organization.CreatedAt.Format("2006-01-02T15:04:05Z"))
	}
	if !organization.UpdatedAt.IsZero() {
		data.UpdatedAt = types.StringValue(organization.UpdatedAt.Format("2006-01-02T15:04:05Z"))
	}
}
