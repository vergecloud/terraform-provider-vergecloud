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

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &HealthCheckResource{}
var _ resource.ResourceWithImportState = &HealthCheckResource{}

func NewHealthCheckResource() resource.Resource {
	return &HealthCheckResource{}
}

// HealthCheckResource defines the resource implementation.
type HealthCheckResource struct {
	client *client.Client
}

// HealthCheckResourceModel describes the resource data model.
type HealthCheckResourceModel struct {
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Address     types.String `tfsdk:"address"`
	Port        types.Int64  `tfsdk:"port"`
	Path        types.String `tfsdk:"path"`
	Interval    types.Int64  `tfsdk:"interval"`
	Timeout     types.Int64  `tfsdk:"timeout"`
	Retries     types.Int64  `tfsdk:"retries"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	Description types.String `tfsdk:"description"`
	Zone        types.String `tfsdk:"zone"`
}

func (r *HealthCheckResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_health_check"
}

func (r *HealthCheckResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Health check resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Health check identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check name",
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check type (http, https, tcp, ping)",
			},
			"address": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Target address for health check",
			},
			"port": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(80),
				MarkdownDescription: "Target port for health check",
			},
			"path": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Path for HTTP/HTTPS health checks",
			},
			"interval": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(30),
				MarkdownDescription: "Health check interval in seconds",
			},
			"timeout": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(5),
				MarkdownDescription: "Health check timeout in seconds",
			},
			"retries": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(3),
				MarkdownDescription: "Number of retries before marking as unhealthy",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the health check is enabled",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Health check description",
			},
			"zone": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Health check zone",
			},
		},
	}
}

func (r *HealthCheckResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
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

func (r *HealthCheckResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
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
	path := r.client.BuildPath("/v1/health-checks/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	err := r.client.Post(ctx, path, createReq, &healthCheck)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create health check, got error: %s", err))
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

func (r *HealthCheckResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data HealthCheckResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get health check from API
	var healthCheck models.HealthCheck
	path := r.client.BuildPath("/v1/health-checks/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &healthCheck)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read health check, got error: %s", err))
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

func (r *HealthCheckResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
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
	path := r.client.BuildPath("/v1/health-checks/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Put(ctx, path, updateReq, &healthCheck)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update health check, got error: %s", err))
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

func (r *HealthCheckResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data HealthCheckResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete health check via API
	path := r.client.BuildPath("/v1/health-checks/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete health check, got error: %s", err))
		return
	}
}

func (r *HealthCheckResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: domain_name:health_check_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:health_check_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapHealthCheckToModel maps a HealthCheck API response to the Terraform model
func (r *HealthCheckResource) mapHealthCheckToModel(ctx context.Context, hc *models.HealthCheck, data *HealthCheckResourceModel, diags *diag.Diagnostics) {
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
