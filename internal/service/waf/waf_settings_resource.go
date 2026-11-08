package waf

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &wafSettingsResource{}
	_ resource.ResourceWithImportState = &wafSettingsResource{}
)

// WafSettingsResource manages domain-level WAF settings.
func WafSettingsResource() resource.Resource {
	return &wafSettingsResource{}
}

type wafSettingsResource struct {
	client *client.Client
}

type wafSettingsModel struct {
	ID           types.String `tfsdk:"id"`
	DomainName   types.String `tfsdk:"domain_name"`
	IsEnabled    types.Bool   `tfsdk:"is_enabled"`
	Mode         types.String `tfsdk:"mode"`
	LogRedaction types.String `tfsdk:"log_redaction"`
	Packages     types.String `tfsdk:"packages"`
}

func (r *wafSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_settings"
}

func (r *wafSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain-level WAF settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WAF settings identifier (the domain name).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the settings belong to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether WAF is enabled for the domain.",
			},
			"mode": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "WAF mode.",
			},
			"log_redaction": tfhelper.JSONAttribute("Log redaction settings object."),
			"packages": tfhelper.JSONAttribute(
				"Domain WAF packages and their configurations array.",
			),
		},
	}
}

func (r *wafSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *wafSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data wafSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data wafSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data wafSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().WAFAPI.
		WafSettingsIndex(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read WAF settings: %s", sdkErr),
		)
		return
	}

	settings := result.GetData()
	flattenWafSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *wafSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
	// Settings cannot be deleted; removing them from state leaves the API values untouched.
}

func (r *wafSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *wafSettingsResource) apply(
	ctx context.Context,
	data *wafSettingsModel,
	diagnostics *diag.Diagnostics,
) bool {
	settings := cdn.WafSettings{
		IsEnabled: tfhelper.BoolPtr(data.IsEnabled),
		Mode:      tfhelper.StringPtr(data.Mode),
	}

	if !data.LogRedaction.IsNull() && !data.LogRedaction.IsUnknown() {
		var redaction cdn.WafSettingsLogRedaction
		if err := tfhelper.UnmarshalJSON(data.LogRedaction, &redaction); err != nil {
			diagnostics.AddError("Invalid Configuration", err.Error())
			return false
		}

		settings.LogRedaction = &redaction
	}

	if !data.Packages.IsNull() && !data.Packages.IsUnknown() {
		var packages []cdn.DomainWafPackage
		if err := tfhelper.UnmarshalJSON(data.Packages, &packages); err != nil {
			diagnostics.AddError("Invalid Configuration", err.Error())
			return false
		}

		settings.Packages = packages
	}

	result, httpResp, err := r.client.SDK().WAFAPI.
		WafSettingsUpdate(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		WafSettings(settings).
		Execute()
	if err != nil {
		diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update WAF settings: %s", client.SDKError(err, httpResp)),
		)
		return false
	}

	updated := result.GetData()
	flattenWafSettings(&updated, data)

	return true
}

func flattenWafSettings(settings *cdn.WafSettings, data *wafSettingsModel) {
	data.ID = data.DomainName

	if settings == nil {
		return
	}

	data.IsEnabled = tfhelper.BoolValue(settings.IsEnabled)
	data.Mode = tfhelper.StringValue(settings.Mode)
	data.LogRedaction = tfhelper.JSONStringOrNull(settings.LogRedaction)
	data.Packages = tfhelper.JSONStringOrNull(settings.Packages)
}
