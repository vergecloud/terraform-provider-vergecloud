package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
)

var (
	_ resource.Resource                = &DomainResource{}
	_ resource.ResourceWithImportState = &DomainResource{}
)

func NewDomainResource() resource.Resource {
	return &DomainResource{}
}

type DomainResource struct {
	client *vergecloud.VergeCloud
}

type DomainResourceModel struct {
	NameServers types.List   `tfsdk:"name_servers"`
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DomainType  types.String `tfsdk:"domain_type"`
	Status      types.String `tfsdk:"status"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	IsActive    types.Bool   `tfsdk:"is_active"`
}

func (r *DomainResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (r *DomainResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Adopts an existing VergeCloud domain into Terraform state.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Domain identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Domain name.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"domain_type": schema.StringAttribute{
				MarkdownDescription: "Type of domain (for example `full`, `partial`).",
				Optional:            true,
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Domain status.",
				Computed:            true,
			},
			"is_active": schema.BoolAttribute{
				MarkdownDescription: "Whether the domain is active.",
				Computed:            true,
			},
			"name_servers": schema.ListAttribute{
				MarkdownDescription: "Name server keys associated with the domain.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Domain creation timestamp.",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Domain last update timestamp.",
				Computed:            true,
			},
		},
	}
}

func (r *DomainResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = client
}

func (r *DomainResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data DomainResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	name := data.Name.ValueString()
	if name == "" {
		resp.Diagnostics.AddError(
			"Missing Domain Name",
			"A domain name must be provided to adopt an existing VergeCloud domain.",
		)
		return
	}

	domain, diags := r.lookupDomain(ctx, name)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyAPIDomain(ctx, domain, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data DomainResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	name := data.Name.ValueString()
	domain, diags := r.lookupDomain(ctx, name)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if domain == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	r.applyAPIDomain(ctx, domain, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainResource) Update(
	_ context.Context,
	_ resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"VergeCloud domains cannot be managed via Terraform. Update the domain in VergeCloud and re-run Terraform to refresh state.",
	)
}

func (r *DomainResource) Delete(
	_ context.Context,
	_ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
	// Deletion is intentionally a no-op to avoid removing the remote domain.
	// Terraform state will drop the resource automatically.
}

func (r *DomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func (r *DomainResource) lookupDomain(
	ctx context.Context,
	name string,
) (*components.Domain, diag.Diagnostics) {
	var diags diag.Diagnostics

	apiResp, err := r.client.Domains.Get(
		ctx,
		name,
	)
	if err != nil {
		if isDomainNotFound(err) {
			return nil, diags
		}

		diags.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read domain %q: %v", name, err),
		)
		return nil, diags
	}

	if apiResp == nil || apiResp.HumaResponseDomainBody == nil {
		diags.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read domain %q: empty response payload.", name),
		)
		return nil, diags
	}

	domain := apiResp.HumaResponseDomainBody.Data
	return &domain, diags
}

func (r *DomainResource) applyAPIDomain(
	ctx context.Context,
	domain *components.Domain,
	data *DomainResourceModel,
	diags *diag.Diagnostics,
) {
	if domain == nil {
		return
	}

	data.ID = types.StringValue(domain.GetID())
	data.Name = types.StringValue(domain.GetName())
	data.DomainType = types.StringValue(domain.GetType())
	data.Status = types.StringValue(domain.GetStatus())
	data.IsActive = types.BoolValue(strings.EqualFold(domain.GetStatus(), "active"))

	if list, listDiags := types.ListValueFrom(ctx, types.StringType, domain.GetNsKeys()); listDiags.HasError() {
		diags.Append(listDiags...)
	} else {
		data.NameServers = list
	}

	data.CreatedAt = timestampToString(domain.GetCreatedAt())
	data.UpdatedAt = timestampToString(domain.GetUpdatedAt())
}

func timestampToString(ts *int64) types.String {
	if ts == nil {
		return types.StringNull()
	}

	value := *ts
	var t time.Time
	switch {
	case value > 1_000_000_000_000: // Assume milliseconds
		t = time.UnixMilli(value).UTC()
	default: // Assume seconds
		t = time.Unix(value, 0).UTC()
	}

	return types.StringValue(t.Format(time.RFC3339))
}

func isDomainNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}

	return IsNotFoundError(err)
}
