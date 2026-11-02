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
	_ resource.Resource                = &DomainResource{}
	_ resource.ResourceWithImportState = &DomainResource{}
)

// DomainResourceFactory creates a domain resource.
func DomainResourceFactory() resource.Resource {
	return &DomainResource{}
}

// DomainResource defines the resource implementation.
type DomainResource struct {
	client *client.Client
}

// DomainResourceModel describes the resource data model.
type DomainResourceModel struct {
	NameServers types.List   `tfsdk:"name_servers"`
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DomainType  types.String `tfsdk:"domain_type"`
	PlanLevel   types.Int64  `tfsdk:"plan_level"`
	Status      types.String `tfsdk:"status"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	IsActive    types.Bool   `tfsdk:"is_active"`
}

// Metadata sets the resource type name.
func (r *DomainResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

// Schema defines the schema for the domain resource.
func (r *DomainResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Domain resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Domain identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Domain name",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"domain_type": schema.StringAttribute{
				MarkdownDescription: "Type of domain (e.g., 'full', 'partial')",
				Optional:            true,
				Computed:            true,
			},
			"plan_level": schema.Int64Attribute{
				MarkdownDescription: "Effective CDN plan level returned by the API (read-only). The create request still sends plan_level 0 per API examples.",
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Domain status",
				Computed:            true,
			},
			"is_active": schema.BoolAttribute{
				MarkdownDescription: "Whether the domain is active",
				Computed:            true,
			},
			"name_servers": schema.ListAttribute{
				MarkdownDescription: "Name servers for the domain",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Domain creation timestamp",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Domain last update timestamp",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the domain resource with the provider client.
func (r *DomainResource) Configure(
	_ context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			CreateClientTypeErrorMessage(req.ProviderData),
		)

		return
	}

	r.client = client
}

// Create creates a new domain resource.
func (r *DomainResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data DomainResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request (OpenAPI DomainStore). Match successful CDN POST bodies: domain, domain_type, plan_level (0).
	domainType := data.DomainType.ValueString()
	if domainType == "" {
		domainType = "full"
	}

	planZero := 0

	createReq := models.CreateDomainRequest{
		Domain:     data.Name.ValueString(),
		DomainType: domainType,
		PlanLevel:  &planZero,
	}

	// Call API
	var domain models.Domain

	err := r.client.Post(ctx, "/cdn/v1/domains", createReq, &domain)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create domain, got error: %s", err),
		)

		return
	}

	// POST 201 bodies are often minimal; re-read so state matches GET (avoids plan_level / domain_type drift vs Read).
	readPath := r.client.BuildPath(
		"/cdn/v1/domains/{domain}", map[string]string{
			"domain": data.Name.ValueString(),
		},
	)

	var refreshed models.Domain

	if getErr := r.client.Get(ctx, readPath, &refreshed); getErr == nil {
		domain = refreshed
	}

	// Map response back to schema
	data.ID = types.StringValue(domain.ID)
	data.Name = types.StringValue(domain.Name)
	data.DomainType = types.StringValue(coalesceDomainType(domain.DomainType, domainType))
	data.PlanLevel = types.Int64Value(int64(domain.PlanLevel))
	data.Status = types.StringValue(domain.Status)
	data.IsActive = types.BoolValue(domain.IsActive)

	if domain.CreatedAt.IsZero() {
		data.CreatedAt = types.StringNull()
	} else {
		data.CreatedAt = types.StringValue(domain.CreatedAt.Format("2006-01-02T15:04:05Z"))
	}

	if domain.UpdatedAt.IsZero() {
		data.UpdatedAt = types.StringNull()
	} else {
		data.UpdatedAt = types.StringValue(domain.UpdatedAt.Format("2006-01-02T15:04:05Z"))
	}

	// Convert name servers to list
	nameServers := make([]types.String, len(domain.NameServers))
	for i, ns := range domain.NameServers {
		nameServers[i] = types.StringValue(ns)
	}

	nameServersList, diags := types.ListValueFrom(ctx, types.StringType, nameServers)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	data.NameServers = nameServersList

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data DomainResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get domain from API
	var domain models.Domain

	path := r.client.BuildPath(
		"/cdn/v1/domains/{domain}", map[string]string{
			"domain": data.Name.ValueString(),
		},
	)

	err := r.client.Get(ctx, path, &domain)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read domain, got error: %s", err),
		)

		return
	}

	priorDomainType := data.DomainType.ValueString()

	// Map response back to schema
	data.ID = types.StringValue(domain.ID)
	data.Name = types.StringValue(domain.Name)
	data.DomainType = types.StringValue(coalesceDomainType(domain.DomainType, priorDomainType))
	data.PlanLevel = types.Int64Value(int64(domain.PlanLevel))
	data.Status = types.StringValue(domain.Status)
	data.IsActive = types.BoolValue(domain.IsActive)

	if domain.CreatedAt.IsZero() {
		data.CreatedAt = types.StringNull()
	} else {
		data.CreatedAt = types.StringValue(domain.CreatedAt.Format("2006-01-02T15:04:05Z"))
	}

	if domain.UpdatedAt.IsZero() {
		data.UpdatedAt = types.StringNull()
	} else {
		data.UpdatedAt = types.StringValue(domain.UpdatedAt.Format("2006-01-02T15:04:05Z"))
	}

	// Convert name servers to list
	nameServers := make([]types.String, len(domain.NameServers))
	for i, ns := range domain.NameServers {
		nameServers[i] = types.StringValue(ns)
	}

	nameServersList, diags := types.ListValueFrom(ctx, types.StringType, nameServers)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	data.NameServers = nameServersList

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// coalesceDomainType returns the API value when present; otherwise prior/config or "full".
func coalesceDomainType(apiValue, priorOrRequested string) string {
	if apiValue != "" {
		return apiValue
	}

	if priorOrRequested != "" {
		return priorOrRequested
	}

	return "full"
}

// Update updates an existing domain resource.
func (r *DomainResource) Update(
	_ context.Context,
	_ resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	// Domain resource doesn't support updates - it requires replacement
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"Domain resource does not support updates. Changes require replacement.",
	)
}

// Delete deletes a domain resource.
func (r *DomainResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data DomainResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete domain via API
	path := r.client.BuildPath(
		"/cdn/v1/domains/{domain}", map[string]string{
			"domain": data.Name.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete domain, got error: %s", err),
		)

		return
	}
}

// ImportState imports an existing domain resource.
func (r *DomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}
