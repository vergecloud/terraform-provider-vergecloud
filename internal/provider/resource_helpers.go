// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

// ResourceReadConfig contains configuration for the generic read operation.
type ResourceReadConfig struct {
	PathParams   func(data any) map[string]string
	MapToModel   func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics)
	APIPath      string
	ResourceName string
}

// GenericResourceRead performs a generic read operation for resources.
// This eliminates code duplication across multiple resource Read methods.
func GenericResourceRead(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
	client *client.Client,
	config ResourceReadConfig,
	data any,
	apiResponse any,
) {
	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build API path with parameters
	pathParams := config.PathParams(data)
	path := client.BuildPath(config.APIPath, pathParams)

	// Call API to get resource
	err := client.Get(ctx, path, apiResponse)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read %s, got error: %s", config.ResourceName, err),
		)

		return
	}

	// Map response back to schema
	config.MapToModel(ctx, apiResponse, data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

// ImportStateConfig contains configuration for the generic import operation.
type ImportStateConfig struct {
	// ResourceName is the human-readable name of the resource for error messages
	ResourceName string
	// IDFormat describes the expected import ID format for error messages
	IDFormat string
	// DomainAttribute is the name of the domain attribute in the resource
	DomainAttribute string
	// IDAttribute is the name of the ID attribute in the resource
	IDAttribute string
}

// GenericImportState performs a generic import operation for resources.
// This eliminates code duplication across multiple resource ImportState methods.
func GenericImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
	config ImportStateConfig,
) {
	// Parse import ID (format: domain_name:resource_id)
	parts, err := splitImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: "+config.IDFormat,
		)

		return
	}

	// Set domain and ID attributes
	resp.Diagnostics.Append(
		resp.State.SetAttribute(
			ctx,
			getAttributePath(config.DomainAttribute), parts[0],
		)...,
	)
	resp.Diagnostics.Append(
		resp.State.SetAttribute(
			ctx,
			getAttributePath(config.IDAttribute), parts[1],
		)...,
	)
}

// Helper functions

// splitImportID splits an import ID by colon separator and validates components.
func splitImportID(id string) ([]string, error) {
	parts := strings.Split(id, ":")
	if len(parts) != ImportIDPartsCount {
		return nil, fmt.Errorf("invalid format")
	}
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
		if parts[i] == "" {
			return nil, fmt.Errorf("missing component")
		}
	}

	return parts, nil
}

// getAttributePath returns the attribute path for setting state.
func getAttributePath(attributeName string) path.Path {
	return path.Root(attributeName)
}

// Import the ClientConfigurable interface from data_source_helpers.go
// This eliminates code duplication between data sources and resources.

// ConfigureResource is a shared helper function for configuring resources with the provider client.
// It handles the common boilerplate of checking provider data and setting the client.
func ConfigureResource(
	_ context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
	r ClientConfigurable,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			CreateClientTypeErrorMessage(req.ProviderData),
		)

		return
	}

	r.SetClient(client)
}

// ResourceReadHelper provides common functionality for resource Read operations.
type ResourceReadHelper struct {
	client *client.Client
}

// NewResourceReadHelper creates a new resource read helper.
func NewResourceReadHelper(client *client.Client) *ResourceReadHelper {
	return &ResourceReadHelper{client: client}
}

// ReadResource performs a generic resource read operation.
func (h *ResourceReadHelper) ReadResource(
	ctx context.Context,
	path string,
	result any,
	resp *resource.ReadResponse,
	resourceType string,
) bool {
	err := h.client.Get(ctx, path, result)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return false
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read %s, got error: %s", resourceType, err),
		)

		return false
	}

	return true
}

// SimpleResourceReadConfig contains configuration for simple resource read operations.
type SimpleResourceReadConfig struct {
	APIPath      string
	ResourceName string
}

// PerformSimpleResourceRead performs a standardized resource read operation.
// This function eliminates code duplication across resource Read methods.
func PerformSimpleResourceRead(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
	client *client.Client,
	config SimpleResourceReadConfig,
	data any,
	apiResponse any,
	mapToModel func(ctx context.Context, apiResponse, data any, diags *diag.Diagnostics),
) {
	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Call API to get resource
	err := client.Get(ctx, config.APIPath, apiResponse)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read %s, got error: %s", config.ResourceName, err),
		)

		return
	}

	// Map response back to schema
	mapToModel(ctx, apiResponse, data, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

// CreateClientTypeErrorMessage creates a consistent error message for client type mismatches.
func CreateClientTypeErrorMessage(providerData any) string {
	return fmt.Sprintf(
		"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
		providerData,
	)
}
