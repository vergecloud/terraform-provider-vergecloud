package traffic

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &ddosSettingsResource{}
	_ resource.ResourceWithImportState = &ddosSettingsResource{}
)

// DdosSettingsResource manages domain-level DDoS protection settings.
func DdosSettingsResource() resource.Resource {
	return &ddosSettingsResource{}
}

type ddosSettingsResource struct {
	client *client.Client
}

type ddosSettingsModel struct {
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	ProtectionMode types.String `tfsdk:"protection_mode"`
	CaptchaService types.String `tfsdk:"captcha_service"`
	SiteKey        types.String `tfsdk:"site_key"`
	SecretKey      types.String `tfsdk:"secret_key"`
	TTL            types.Int64  `tfsdk:"ttl"`
	HttpsOnly      types.Bool   `tfsdk:"https_only"`
	Preflight      types.String `tfsdk:"preflight"`
}

func (r *ddosSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_settings"
}

func (r *ddosSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain-level DDoS protection settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"protection_mode": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"captcha_service": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"site_key": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"secret_key": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"ttl": schema.Int64Attribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"https_only": schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"preflight": tfhelper.JSONAttribute("DDoS preflight settings object."),
		},
	}
}

func (r *ddosSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *ddosSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data ddosSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ddosSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data ddosSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ddosSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data ddosSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().DDoSAPI.
		DdosSettingsIndex(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DDoS settings: %s", sdkErr),
		)
		return
	}

	settings := result.GetData()
	flattenDdosSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ddosSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
	// Settings cannot be deleted; removing them from state leaves the API values untouched.
}

func (r *ddosSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *ddosSettingsResource) apply(
	ctx context.Context,
	data *ddosSettingsModel,
	diagnostics *diag.Diagnostics,
) bool {
	settings := cdn.DdosSettings{
		IsEnabled:      tfhelper.BoolPtr(data.IsEnabled),
		ProtectionMode: tfhelper.StringPtr(data.ProtectionMode),
		CaptchaService: tfhelper.StringPtr(data.CaptchaService),
		SiteKey:        tfhelper.StringPtr(data.SiteKey),
		SecretKey:      tfhelper.StringPtr(data.SecretKey),
		Ttl:            tfhelper.Int32Ptr(data.TTL),
		HttpsOnly:      tfhelper.BoolPtr(data.HttpsOnly),
	}

	if !data.Preflight.IsNull() && !data.Preflight.IsUnknown() {
		var preflight cdn.DdosPreflight
		if err := tfhelper.UnmarshalJSON(data.Preflight, &preflight); err != nil {
			diagnostics.AddError("Invalid Configuration", err.Error())
			return false
		}

		settings.Preflight = &preflight
	}

	result, httpResp, err := r.client.SDK().DDoSAPI.
		DdosSettingsUpdate(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		DdosSettings(settings).
		Execute()
	if err != nil {
		diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update DDoS settings: %s", client.SDKError(err, httpResp)),
		)
		return false
	}

	updated := result.GetData()
	flattenDdosSettings(&updated, data)

	return true
}

func flattenDdosSettings(settings *cdn.DdosSettings, data *ddosSettingsModel) {
	data.ID = data.DomainName

	if settings == nil {
		return
	}

	data.IsEnabled = tfhelper.BoolValue(settings.IsEnabled)
	data.ProtectionMode = tfhelper.StringValue(settings.ProtectionMode)
	data.CaptchaService = tfhelper.StringValue(settings.CaptchaService)
	data.SiteKey = tfhelper.StringValue(settings.SiteKey)
	data.SecretKey = tfhelper.StringValue(settings.SecretKey)
	data.TTL = tfhelper.Int32Value(settings.Ttl)
	data.HttpsOnly = tfhelper.BoolValue(settings.HttpsOnly)
	data.Preflight = tfhelper.JSONStringOrNull(settings.Preflight)
}
