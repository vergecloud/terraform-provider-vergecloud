package acceleration

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource              = &accelerationSettingsResource{}
	_ resource.ResourceWithConfigure = &accelerationSettingsResource{}
)

func AccelerationSettingsResource() resource.Resource {
	return &accelerationSettingsResource{}
}

type accelerationSettingsResource struct {
	client *client.Client
}

type AccelerationSettingsResourceModel struct {
	ID         types.String `tfsdk:"id"`
	DomainName types.String `tfsdk:"domain_name"`
	// TODO: Add other acceleration settings fields based on SDK model
}

func (r *accelerationSettingsResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_acceleration_settings"
}

func (r *accelerationSettingsResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "TODO: Acceleration settings resource",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Acceleration settings identifier",
			},
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "Domain name for acceleration settings",
				Required:            true,
			},
			// TODO: Add other acceleration settings fields
		},
	}
}

func (r *accelerationSettingsResource) Configure(
	_ context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			tfhelper.CreateClientTypeErrorMessage(req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *accelerationSettingsResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data AccelerationSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO: Implement Create operation using SDK AccelerationUpdate or relevant method
	// sdkResp, _, err := r.client.APIClient.AccelerationAPI.AccelerationUpdate(ctx, data.DomainName.ValueString()).Execute()

	resp.Diagnostics.AddError(
		"Not Implemented",
		"Create operation for acceleration settings not yet implemented",
	)
}

func (r *accelerationSettingsResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data AccelerationSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO: Implement Read operation using SDK AccelerationShow method
	// sdkResp, _, err := r.client.APIClient.AccelerationAPI.AccelerationShow(ctx, data.DomainName.ValueString()).Execute()

	resp.Diagnostics.AddError(
		"Not Implemented",
		"Read operation for acceleration settings not yet implemented",
	)
}

func (r *accelerationSettingsResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data AccelerationSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO: Implement Update operation using SDK AccelerationUpdate method
	// sdkResp, _, err := r.client.APIClient.AccelerationAPI.AccelerationUpdate(ctx, data.DomainName.ValueString()).Execute()

	resp.Diagnostics.AddError(
		"Not Implemented",
		"Update operation for acceleration settings not yet implemented",
	)
}

func (r *accelerationSettingsResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// TODO: Implement Delete if needed, or indicate it's a read-only resource
	// Acceleration settings typically cannot be deleted, only updated
}
