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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &LogForwarderResource{}
	_ resource.ResourceWithImportState = &LogForwarderResource{}
)

// LogForwarderResourceFactory creates a log forwarder resource.
func LogForwarderResourceFactory() resource.Resource {
	return &LogForwarderResource{}
}

// LogForwarderResource defines the resource implementation.
type LogForwarderResource struct {
	client *client.Client
}

// LogForwarderResourceModel describes the resource data model.
type LogForwarderResourceModel struct {
	Config      types.Map    `tfsdk:"config"`
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Destination types.String `tfsdk:"destination"`
	Description types.String `tfsdk:"description"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

// Metadata returns the metadata for the log forwarder resource.
func (r *LogForwarderResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_log_forwarder"
}

// Schema returns the schema for the log forwarder resource.
func (r *LogForwarderResource) Schema(
	_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Log forwarder resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Log forwarder identifier",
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
				MarkdownDescription: "Log forwarder name",
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Log forwarder type (syslog, http, s3, elasticsearch, etc.)",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the log forwarder is enabled",
			},
			"destination": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Log destination (URL, endpoint, etc.)",
			},
			"config": schema.MapAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "Log forwarder configuration parameters",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Log forwarder description",
			},
		},
	}
}

// Configure configures the log forwarder resource.
func (r *LogForwarderResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

// Create creates a log forwarder in the API.
func (r *LogForwarderResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data LogForwarderResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert config map
	var config map[string]any
	if !data.Config.IsNull() {
		configMap := make(map[string]string)
		resp.Diagnostics.Append(data.Config.ElementsAs(ctx, &configMap, false)...)

		if resp.Diagnostics.HasError() {
			return
		}

		// Convert to map[string]any
		config = make(map[string]any)
		for k, v := range configMap {
			config[k] = v
		}
	}

	// Create API request
	createReq := models.CreateLogForwarderRequest{
		Name:        data.Name.ValueString(),
		Type:        data.Type.ValueString(),
		Enabled:     data.Enabled.ValueBool(),
		Destination: data.Destination.ValueString(),
		Config:      config,
		Description: data.Description.ValueString(),
	}

	// Call API
	var logForwarder models.LogForwarder

	path := r.client.BuildPath(
		"/cdn/v1/log-forwarders/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &logForwarder)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create log forwarder, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapLogForwarderToModel(ctx, &logForwarder, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads a log forwarder from the API.
func (r *LogForwarderResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var (
		data         LogForwarderResourceModel
		logForwarder models.LogForwarder
	)

	config := ResourceReadConfig{
		APIPath: "/cdn/v1/log-forwarders/{domain}/{log_forwarder_id}",
		PathParams: func(data any) map[string]string {
			d, ok := data.(*LogForwarderResourceModel)
			if !ok {
				return map[string]string{}
			}
			return map[string]string{
				"domain":           d.DomainName.ValueString(),
				"log_forwarder_id": d.ID.ValueString(),
			}
		},
		ResourceName: "log forwarder",
		MapToModel: func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics) {
			logForwarder, ok := apiResponse.(*models.LogForwarder)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert API response to LogForwarder model",
				)
				return
			}
			model, ok := data.(*LogForwarderResourceModel)
			if !ok {
				diags.AddError(
					"Type Assertion Error",
					"Failed to convert data to LogForwarderResourceModel",
				)
				return
			}
			r.mapLogForwarderToModel(ctx, logForwarder, model, diags)
		},
	}

	GenericResourceRead(ctx, req, resp, r.client, config, &data, &logForwarder)
}

// Update updates a log forwarder in the API.
func (r *LogForwarderResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data LogForwarderResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert config map
	var config map[string]any
	if !data.Config.IsNull() {
		configMap := make(map[string]string)
		resp.Diagnostics.Append(data.Config.ElementsAs(ctx, &configMap, false)...)

		if resp.Diagnostics.HasError() {
			return
		}

		// Convert to map[string]any
		config = make(map[string]any)
		for k, v := range configMap {
			config[k] = v
		}
	}

	// Create API request
	enabled := data.Enabled.ValueBool()
	updateReq := models.UpdateLogForwarderRequest{
		Name:        data.Name.ValueString(),
		Type:        data.Type.ValueString(),
		Enabled:     &enabled,
		Destination: data.Destination.ValueString(),
		Config:      config,
		Description: data.Description.ValueString(),
	}

	// Call API
	var logForwarder models.LogForwarder

	path := r.client.BuildPath(
		"/cdn/v1/log-forwarders/{domain}/{log_forwarder_id}", map[string]string{
			"domain":           data.DomainName.ValueString(),
			"log_forwarder_id": data.ID.ValueString(),
		},
	)

	err := r.client.Put(ctx, path, updateReq, &logForwarder)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update log forwarder, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	r.mapLogForwarderToModel(ctx, &logForwarder, &data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a log forwarder from the API.
func (r *LogForwarderResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data LogForwarderResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete log forwarder via API
	path := r.client.BuildPath(
		"/cdn/v1/log-forwarders/{domain}/{log_forwarder_id}", map[string]string{
			"domain":           data.DomainName.ValueString(),
			"log_forwarder_id": data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete log forwarder, got error: %s", err),
		)

		return
	}
}

// ImportState imports a log forwarder from the API.
func (r *LogForwarderResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:log_forwarder_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:log_forwarder_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapLogForwarderToModel maps a LogForwarder API response to the Terraform model.
func (r *LogForwarderResource) mapLogForwarderToModel(ctx context.Context, lf *models.LogForwarder,
	data *LogForwarderResourceModel, diags *diag.Diagnostics,
) {
	data.ID = types.StringValue(lf.ID)
	data.Name = types.StringValue(lf.Name)
	data.Type = types.StringValue(lf.Type)
	data.Enabled = types.BoolValue(lf.Enabled)
	data.Destination = types.StringValue(lf.Destination)
	data.Description = types.StringValue(lf.Description)

	// Convert config
	if len(lf.Config) > 0 {
		// Convert map[string]any to map[string]string for Terraform
		configMap := make(map[string]string)
		for k, v := range lf.Config {
			if str, ok := v.(string); ok {
				configMap[k] = str
			} else {
				configMap[k] = fmt.Sprintf("%v", v)
			}
		}

		configValue, diagsConvert := types.MapValueFrom(ctx, types.StringType, configMap)
		diags.Append(diagsConvert...)

		if !diags.HasError() {
			data.Config = configValue
		}
	}
}
