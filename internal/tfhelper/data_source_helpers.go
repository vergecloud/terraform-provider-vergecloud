// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

// ClientConfigurable represents a component that can be configured with a client.
// This interface is used by both data sources and resources to provide a consistent
// way to inject the API client during provider configuration.
type ClientConfigurable interface {
	// SetClient configures the API client for the component.
	// This method is called during the Configure phase of the Terraform lifecycle.
	SetClient(client *client.Client)
}

// ConfigureDataSource is a shared helper function for configuring data sources with the provider client.
// It handles the common boilerplate of checking provider data and setting the client.
func ConfigureDataSource(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse, ds ClientConfigurable,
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

	ds.SetClient(client)
}

// BasicDataSourceImplementation provides a common implementation for basic data sources.
type BasicDataSourceImplementation struct {
	client      *client.Client
	typeName    string
	description string
}

// BasicDataSourceImplementationFactory creates a basic data source implementation.
func BasicDataSourceImplementationFactory(typeName, description string) *BasicDataSourceImplementation {
	return &BasicDataSourceImplementation{
		typeName:    typeName,
		description: description,
	}
}

// SetClient sets the client for the data source.
func (d *BasicDataSourceImplementation) SetClient(client *client.Client) {
	d.client = client
}

// Metadata sets the data source type name.
func (d *BasicDataSourceImplementation) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_" + d.typeName
}

// Schema defines the schema for the data source.
func (d *BasicDataSourceImplementation) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = CreateBasicDomainSchema(d.description)
}

// Configure sets up the data source with the provider client.
func (d *BasicDataSourceImplementation) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	ConfigureDataSource(ctx, req, resp, d)
}

// Read fetches data (placeholder implementation).
func (d *BasicDataSourceImplementation) Read(_ context.Context, _ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	NotImplementedRead(d.description, resp)
}

// CreateBasicDomainSchema creates a basic schema with just a domain_name attribute.
// This is used by many data sources that only require a domain name input.
func CreateBasicDomainSchema(description string) schema.Schema {
	return schema.Schema{
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
		},
	}
}

// NotImplementedRead is a shared helper for data sources that are not yet implemented.
// It adds a consistent "Not Implemented" error message.
func NotImplementedRead(resourceType string, resp *datasource.ReadResponse) {
	resp.Diagnostics.AddError(
		"Not Implemented",
		resourceType+" data source is not yet implemented",
	)
}

// CreateGenericDataSource creates a generic data source with the specified type name and description.
// This function eliminates code duplication by providing a standard implementation for simple data sources.
func CreateGenericDataSource(typeName, description string) datasource.DataSource {
	return BasicDataSourceImplementationFactory(typeName, description)
}
