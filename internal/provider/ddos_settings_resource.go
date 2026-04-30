package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &DdosSettingsResource{}
	_ resource.ResourceWithImportState = &DdosSettingsResource{}
)

// ddosSettingsAPIEnvelope matches GET/PATCH /ddos/{domain}/settings JSON bodies.
type ddosSettingsAPIEnvelope struct {
	Data models.DdosSettings `json:"data"`
}

// DdosSettingsResourceFactory creates a DDoS settings resource.
func DdosSettingsResourceFactory() resource.Resource {
	return &DdosSettingsResource{}
}

// DdosSettingsResource defines the resource implementation.
type DdosSettingsResource struct {
	client *client.Client
}

// DdosSettingsResourceModel describes the resource data model.
type DdosSettingsResourceModel struct {
	DomainName          types.String `tfsdk:"domain_name"`
	ID                  types.String `tfsdk:"id"`
	IsEnabled           types.Bool   `tfsdk:"is_enabled"`
	ProtectionMode      types.String `tfsdk:"protection_mode"`
	HTTPSOnly           types.Bool   `tfsdk:"https_only"`
	TTL                 types.Int64  `tfsdk:"ttl"`
	CaptchaService      types.String `tfsdk:"captcha_service"`
	SiteKey             types.String `tfsdk:"site_key"`
	SecretKey           types.String `tfsdk:"secret_key"`
	AccessOrigin        types.String `tfsdk:"access_origin"`
	AccessMethods       types.List   `tfsdk:"access_methods"`
	AccessHeaders       types.String `tfsdk:"access_headers"`
	AccessExposeHeaders types.String `tfsdk:"access_expose_headers"`
	AccessCredentials   types.String `tfsdk:"access_credentials"`
}

// Metadata sets the resource type name.
func (r *DdosSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_settings"
}

// Schema defines the schema for the resource.
func (r *DdosSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "DDoS protection settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DDoS settings identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Enable DDoS protection",
			},
			"protection_mode": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("off"),
				MarkdownDescription: "DDoS protection mode (off, detect, protect)",
			},
			"https_only": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Require HTTPS for DDoS protection",
			},
			"ttl": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(300),
				MarkdownDescription: "Time to live for DDoS protection in seconds",
			},
			"captcha_service": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("recaptcha"),
				MarkdownDescription: "Captcha service to use (recaptcha, hcaptcha)",
			},
			"site_key": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Captcha site key",
			},
			"secret_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Captcha secret key",
			},
			"access_origin": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "CORS access origin",
			},
			"access_methods": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "CORS access methods",
			},
			"access_headers": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "CORS access headers",
			},
			"access_expose_headers": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "CORS access expose headers",
			},
			"access_credentials": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "CORS access credentials",
			},
		},
	}
}

// Configure configures the resource.
func (r *DdosSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

// Create creates a new DDoS settings resource.
func (r *DdosSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data DdosSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build request body
	requestBody := r.buildDdosSettingsRequest(&data)

	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/settings", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var env ddosSettingsAPIEnvelope
	err := r.client.Patch(ctx, path, requestBody, &env)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create DDoS settings, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapDdosSettingsToModel(ctx, &env.Data, &data)

	// Set ID
	data.ID = types.StringValue(data.DomainName.ValueString())

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads the DDoS settings resource.
func (r *DdosSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data DdosSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/settings", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var env ddosSettingsAPIEnvelope
	err := r.client.Get(ctx, path, &env)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DDoS settings, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapDdosSettingsToModel(ctx, &env.Data, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates the DDoS settings resource.
func (r *DdosSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data DdosSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build request body
	requestBody := r.buildDdosSettingsRequest(&data)

	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/settings", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var env ddosSettingsAPIEnvelope
	err := r.client.Patch(ctx, path, requestBody, &env)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update DDoS settings, got error: %s", err),
		)

		return
	}

	// Map response to model
	r.mapDdosSettingsToModel(ctx, &env.Data, &data)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes the DDoS settings resource.
func (r *DdosSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data DdosSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Disable DDoS protection instead of deleting
	disableRequest := map[string]interface{}{
		"is_enabled": false,
	}

	path := r.client.BuildPath("/cdn/v1/ddos/{domain}/settings", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	var env ddosSettingsAPIEnvelope
	err := r.client.Patch(ctx, path, disableRequest, &env)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to disable DDoS settings, got error: %s", err),
		)

		return
	}
}

// ImportState imports an existing DDoS settings resource.
func (r *DdosSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// Helper methods

// buildDdosSettingsRequest builds the request body for DDoS settings API calls.
func (r *DdosSettingsResource) buildDdosSettingsRequest(data *DdosSettingsResourceModel) map[string]interface{} {
	request := map[string]interface{}{}

	if !data.IsEnabled.IsNull() {
		request["is_enabled"] = data.IsEnabled.ValueBool()
	}

	if !data.ProtectionMode.IsNull() {
		request["protection_mode"] = data.ProtectionMode.ValueString()
	}

	if !data.HTTPSOnly.IsNull() {
		request["https_only"] = data.HTTPSOnly.ValueBool()
	}

	if !data.TTL.IsNull() {
		request["ttl"] = data.TTL.ValueInt64()
	}

	if !data.CaptchaService.IsNull() {
		request["captcha_service"] = data.CaptchaService.ValueString()
	}

	if !data.SiteKey.IsNull() {
		request["site_key"] = data.SiteKey.ValueString()
	}

	if !data.SecretKey.IsNull() {
		request["secret_key"] = data.SecretKey.ValueString()
	}

	// Build preflight CORS settings
	preflight := map[string]interface{}{}
	if !data.AccessOrigin.IsNull() {
		preflight["access_origin"] = data.AccessOrigin.ValueString()
	}

	if !data.AccessMethods.IsNull() {
		var methods []string
		data.AccessMethods.ElementsAs(context.Background(), &methods, false)
		preflight["access_methods"] = methods
	}

	if !data.AccessHeaders.IsNull() {
		preflight["access_headers"] = data.AccessHeaders.ValueString()
	}

	if !data.AccessExposeHeaders.IsNull() {
		preflight["access_expose_headers"] = data.AccessExposeHeaders.ValueString()
	}

	if !data.AccessCredentials.IsNull() {
		preflight["access_credentials"] = data.AccessCredentials.ValueString()
	}

	if len(preflight) > 0 {
		request["preflight"] = preflight
	}

	return request
}

// mapDdosSettingsToModel maps DDoS settings API response to the Terraform model.
func (r *DdosSettingsResource) mapDdosSettingsToModel(
	ctx context.Context,
	ddosSettings *models.DdosSettings,
	data *DdosSettingsResourceModel,
) {
	data.IsEnabled = types.BoolValue(ddosSettings.IsEnabled)
	data.ProtectionMode = types.StringValue(ddosSettings.ProtectionMode)
	data.HTTPSOnly = types.BoolValue(ddosSettings.HTTPSOnly)
	data.TTL = types.Int64Value(int64(ddosSettings.TTL))
	data.CaptchaService = types.StringValue(ddosSettings.CaptchaService)
	data.SiteKey = types.StringValue(ddosSettings.SiteKey)
	data.SecretKey = types.StringValue(ddosSettings.SecretKey)

	// Map preflight CORS settings
	if ddosSettings.Preflight != nil {
		data.AccessOrigin = types.StringValue(ddosSettings.Preflight.AccessOrigin)
		data.AccessHeaders = types.StringValue(ddosSettings.Preflight.AccessHeaders)
		data.AccessExposeHeaders = types.StringValue(ddosSettings.Preflight.AccessExposeHeaders)
		data.AccessCredentials = types.StringValue(ddosSettings.Preflight.AccessCredentials)

		if len(ddosSettings.Preflight.AccessMethods) > 0 {
			methods, _ := types.ListValueFrom(ctx, types.StringType, ddosSettings.Preflight.AccessMethods)
			data.AccessMethods = methods
		}
	}
}
