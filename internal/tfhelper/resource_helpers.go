// Package tfhelper contains shared Terraform Plugin Framework helpers.
package tfhelper

import "fmt"

// CreateClientTypeErrorMessage creates a consistent error message for client type mismatches.
func CreateClientTypeErrorMessage(providerData any) string {
	return fmt.Sprintf(
		"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
		providerData,
	)
}
