// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// AccelerationSettingsDataSource provides access to acceleration settings for a domain.
type AccelerationSettingsDataSource struct {
	client *client.Client
}

// AccelerationSettingsDataSourceModel describes the data source data model.
type AccelerationSettingsDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Status     types.String `tfsdk:"status"`
	Extensions types.List   `tfsdk:"extensions"`
}

// NewAccelerationSettingsDataSource creates a new acceleration settings data source.
func NewAccelerationSettingsDataSource() datasource.DataSource {
	return &AccelerationSettingsDataSource{}
}

// Metadata sets the data source type name
// Metadata sets the data source type name.
func (d *AccelerationSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_acceleration_settings"
}

// Schema defines the schema for the acceleration settings data source.
func (d *AccelerationSettingsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch acceleration settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch acceleration settings for.",
				Required:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Acceleration status (enabled, disabled).",
				Computed:            true,
			},
			"extensions": schema.ListAttribute{
				MarkdownDescription: "List of file extensions to accelerate.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *AccelerationSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	d.client = client
}

// Read fetches acceleration settings data.
func (d *AccelerationSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data AccelerationSettingsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/acceleration/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get acceleration settings
	var apiResponse struct {
		Body models.AccelerationSettings `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read acceleration settings, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	settings := apiResponse.Body
	data.Status = types.StringValue(settings.Status)

	// Convert extensions to list
	if settings.Extensions != nil {
		extensions := make([]types.String, len(settings.Extensions))
		for i, ext := range settings.Extensions {
			extensions[i] = types.StringValue(ext)
		}

		extensionsList, diags := types.ListValueFrom(ctx, types.StringType, extensions)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.Extensions = extensionsList
	} else {
		data.Extensions = types.ListNull(types.StringType)
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
