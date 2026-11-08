package tfhelper

import (
	"fmt"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

// ClientFromProviderData extracts the VergeCloud client from Terraform provider data.
func ClientFromProviderData(providerData any) (*client.Client, error) {
	if providerData == nil {
		return nil, nil //nolint:nilnil // Terraform calls Configure before provider data is available
	}

	apiClient, ok := providerData.(*client.Client)
	if !ok {
		return nil, fmt.Errorf("%s", CreateClientTypeErrorMessage(providerData))
	}

	return apiClient, nil
}
