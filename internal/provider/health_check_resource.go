package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Health check configuration constants.
const (
	// DefaultHealthCheckPort is the default port for health checks.
	DefaultHealthCheckPort = 80
	// DefaultHealthCheckInterval is the default interval for health checks in seconds.
	DefaultHealthCheckInterval = 30
	// DefaultHealthCheckTimeout is the default timeout for health checks in seconds.
	DefaultHealthCheckTimeout = 5
	// DefaultHealthCheckRetries is the default number of retries for health checks.
	DefaultHealthCheckRetries = 3
	// ImportIDPartsCount is the expected number of parts in import ID.
	ImportIDPartsCount = 2
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &HealthCheckResource{}
	_ resource.ResourceWithImportState = &HealthCheckResource{}
)

// HealthCheckResourceFactory creates a health check resource.
func HealthCheckResourceFactory() resource.Resource {
	return &HealthCheckResource{}
}

// HealthCheckResource defines the resource implementation.
type HealthCheckResource struct {
	client *client.Client
}

// HealthCheckResourceModel describes the resource data model.
type HealthCheckResourceModel struct {
	Path        types.String `tfsdk:"path"`
	DomainName  types.String `tfsdk:"domain_name"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Address     types.String `tfsdk:"address"`
	ID          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
	Zone        types.String `tfsdk:"zone"`
	Port        types.Int64  `tfsdk:"port"`
	Interval    types.Int64  `tfsdk:"interval"`
	Timeout     types.Int64  `tfsdk:"timeout"`
	Retries     types.Int64  `tfsdk:"retries"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

// Metadata sets the resource type name.
func (r *HealthCheckResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_health_check"
}

// Schema defines the schema for the health check resource.
func (r *HealthCheckResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Health check resource for VergeCloud CDN",
		Attributes:          r.getHealthCheckAttributes(),
	}
}

// Configure sets up the resource with the provider client.
func (r *HealthCheckResource) Configure(_ context.Context, req resource.ConfigureRequest,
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
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = client
}

// Create creates a new health check.
func (r *HealthCheckResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data HealthCheckResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateHealthCheckRequest{
		Name:        data.Name.ValueString(),
		Type:        data.Type.ValueString(),
		Address:     data.Address.ValueString(),
		Port:        int(data.Port.ValueInt64()),
		Path:        data.Path.ValueString(),
		Interval:    int(data.Interval.ValueInt64()),
		Timeout:     int(data.Timeout.ValueInt64()),
		Retries:     int(data.Retries.ValueInt64()),
		Enabled:     data.Enabled.ValueBool(),
		Description: data.Description.ValueString(),
		Zone:        data.Zone.ValueString(),
	}

	// Call API
	var healthCheck models.HealthCheck

	path := r.client.BuildPath(
		"/cdn/v1/health-checks/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &healthCheck)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create health check, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapHealthCheckToModel(ctx, &healthCheck, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads a health check from the API.
func (r *HealthCheckResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var (
		data        HealthCheckResourceModel
		healthCheck models.HealthCheck
	)

	config := ResourceReadConfig{
		APIPath: "/cdn/v1/health-checks/{domain}/{id}",
		PathParams: func(data any) map[string]string {
			d, ok := data.(*HealthCheckResourceModel)
			if !ok {
				return map[string]string{}
			}
			return map[string]string{
				"domain": d.DomainName.ValueString(),
				"id":     d.ID.ValueString(),
			}
		},
		ResourceName: "health check",
		MapToModel: func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics) {
			healthCheck, ok := apiResponse.(*models.HealthCheck)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert API response to HealthCheck model",
				)

				return
			}
			model, ok := data.(*HealthCheckResourceModel)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert data to HealthCheckResourceModel",
				)

				return
			}
			r.mapHealthCheckToModel(ctx, healthCheck, model, diags)
		},
	}

	GenericResourceRead(ctx, req, resp, r.client, config, &data, &healthCheck)
}

// Update updates a health check in the API.
func (r *HealthCheckResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data HealthCheckResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	enabled := data.Enabled.ValueBool()
	updateReq := models.UpdateHealthCheckRequest{
		Name:        data.Name.ValueString(),
		Type:        data.Type.ValueString(),
		Address:     data.Address.ValueString(),
		Port:        int(data.Port.ValueInt64()),
		Path:        data.Path.ValueString(),
		Interval:    int(data.Interval.ValueInt64()),
		Timeout:     int(data.Timeout.ValueInt64()),
		Retries:     int(data.Retries.ValueInt64()),
		Enabled:     &enabled,
		Description: data.Description.ValueString(),
		Zone:        data.Zone.ValueString(),
	}

	// Call API
	var healthCheck models.HealthCheck

	path := r.client.BuildPath(
		"/cdn/v1/health-checks/{domain}/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Patch(ctx, path, updateReq, &healthCheck)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update health check, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapHealthCheckToModel(ctx, &healthCheck, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a health check from the API.
func (r *HealthCheckResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data HealthCheckResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete health check via API
	path := r.client.BuildPath(
		"/cdn/v1/health-checks/{domain}/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete health check, got error: %s", err),
		)

		return
	}
}

// ImportState imports a health check from the API.
func (r *HealthCheckResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:health_check_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:health_check_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapHealthCheckToModel maps a HealthCheck API response to the Terraform model.
func (r *HealthCheckResource) mapHealthCheckToModel(_ context.Context, hc *models.HealthCheck,
	data *HealthCheckResourceModel, _ *diag.Diagnostics,
) {
	data.ID = types.StringValue(hc.ID)
	data.Name = types.StringValue(hc.Name)
	data.Type = types.StringValue(hc.Type)
	data.Address = types.StringValue(hc.Address)
	data.Port = types.Int64Value(int64(hc.Port))
	data.Path = types.StringValue(hc.Path)
	data.Interval = types.Int64Value(int64(hc.Interval))
	data.Timeout = types.Int64Value(int64(hc.Timeout))
	data.Retries = types.Int64Value(int64(hc.Retries))
	data.Enabled = types.BoolValue(hc.Enabled)
	data.Description = types.StringValue(hc.Description)
	data.Zone = types.StringValue(hc.Zone)
}

// getHealthCheckAttributes returns the attribute definitions for the health check resource.
func (r *HealthCheckResource) getHealthCheckAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":          r.getIDAttribute(),
		"domain_name": r.getDomainNameAttribute(),
		"name":        r.getNameAttribute(),
		"type":        r.getTypeAttribute(),
		"address":     r.getAddressAttribute(),
		"port":        r.getPortAttribute(),
		"path":        r.getPathAttribute(),
		"interval":    r.getIntervalAttribute(),
		"timeout":     r.getTimeoutAttribute(),
		"retries":     r.getRetriesAttribute(),
		"enabled":     r.getEnabledAttribute(),
		"description": r.getDescriptionAttribute(),
		"zone":        r.getZoneAttribute(),
	}
}

// getIDAttribute returns the ID attribute definition.
func (r *HealthCheckResource) getIDAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Computed:            true,
		MarkdownDescription: "Health check identifier",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// getDomainNameAttribute returns the domain name attribute definition.
func (r *HealthCheckResource) getDomainNameAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Domain name",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
}

// getNameAttribute returns the name attribute definition.
func (r *HealthCheckResource) getNameAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Health check name",
	}
}

// getTypeAttribute returns the type attribute definition.
func (r *HealthCheckResource) getTypeAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Health check type (http, https, tcp, ping)",
	}
}

// getAddressAttribute returns the address attribute definition.
func (r *HealthCheckResource) getAddressAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Target address for health check",
	}
}

// getPortAttribute returns the port attribute definition.
func (r *HealthCheckResource) getPortAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckPort),
		MarkdownDescription: "Target port for health check",
	}
}

// getPathAttribute returns the path attribute definition.
func (r *HealthCheckResource) getPathAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Path for HTTP/HTTPS health checks",
	}
}

// getIntervalAttribute returns the interval attribute definition.
func (r *HealthCheckResource) getIntervalAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckInterval),
		MarkdownDescription: "Health check interval in seconds",
	}
}

// getTimeoutAttribute returns the timeout attribute definition.
func (r *HealthCheckResource) getTimeoutAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckTimeout),
		MarkdownDescription: "Health check timeout in seconds",
	}
}

// getRetriesAttribute returns the retries attribute definition.
func (r *HealthCheckResource) getRetriesAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckRetries),
		MarkdownDescription: "Number of retries before marking as unhealthy",
	}
}

// getEnabledAttribute returns the enabled attribute definition.
func (r *HealthCheckResource) getEnabledAttribute() schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(true),
		MarkdownDescription: "Whether the health check is enabled",
	}
}

// getDescriptionAttribute returns the description attribute definition.
func (r *HealthCheckResource) getDescriptionAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Health check description",
	}
}

// getZoneAttribute returns the zone attribute definition.
func (r *HealthCheckResource) getZoneAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Health check zone",
	}
}
