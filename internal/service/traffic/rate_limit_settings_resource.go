package traffic

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &rateLimitSettingsResource{}
	_ resource.ResourceWithImportState = &rateLimitSettingsResource{}
)

// RateLimitSettingsResource manages domain-level rate limiting settings.
func RateLimitSettingsResource() resource.Resource {
	return &rateLimitSettingsResource{}
}

type rateLimitSettingsResource struct {
	client *client.Client
}

type rateLimitSettingsModel struct {
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	DdosDetection  types.Bool   `tfsdk:"ddos_detection"`
	ExcludeSources types.List   `tfsdk:"exclude_sources"`
}

func (r *rateLimitSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_rate_limit_settings"
}

func (r *rateLimitSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain-level rate limiting settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ddos_detection": schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"exclude_sources": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
			},
		},
	}
}

func (r *rateLimitSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *rateLimitSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data rateLimitSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *rateLimitSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data rateLimitSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *rateLimitSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data rateLimitSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().RateLimitingAPI.
		RateLimitingSettingsIndex(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read rate limiting settings: %s", sdkErr),
		)
		return
	}

	settings := result.GetData()
	flattenRateLimitSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *rateLimitSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
	// Settings cannot be deleted; removing them from state leaves the API values untouched.
}

func (r *rateLimitSettingsResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *rateLimitSettingsResource) apply(
	ctx context.Context,
	data *rateLimitSettingsModel,
	diagnostics *diag.Diagnostics,
) bool {
	settings := cdn.RateLimitSettings{
		DdosDetection:  tfhelper.BoolPtr(data.DdosDetection),
		ExcludeSources: expandStringList(data.ExcludeSources),
	}

	result, httpResp, err := r.client.SDK().RateLimitingAPI.
		RateLimitingSettingsUpdate(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		RateLimitSettings(settings).
		Execute()
	if err != nil {
		diagnostics.AddError(
			"Client Error",
			fmt.Sprintf(
				"Unable to update rate limiting settings: %s",
				client.SDKError(err, httpResp),
			),
		)
		return false
	}

	updated := result.GetData()
	flattenRateLimitSettings(&updated, data)

	return true
}

func flattenRateLimitSettings(settings *cdn.RateLimitSettings, data *rateLimitSettingsModel) {
	data.ID = data.DomainName

	if settings == nil {
		return
	}

	data.DdosDetection = tfhelper.BoolValue(settings.DdosDetection)
	data.ExcludeSources = flattenStringList(settings.ExcludeSources)
}
