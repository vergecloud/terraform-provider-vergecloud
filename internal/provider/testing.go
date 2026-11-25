package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// TestAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var TestAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"vergecloud": providerserver.NewProtocol6WithError(New("test")()),
}

// TestAccPreCheck verifies and sets up necessary conditions for acceptance tests.
func TestAccPreCheck(t *testing.T) {
	if v := os.Getenv("VERGECLOUD_API_KEY"); v == "" {
		t.Fatal("VERGECLOUD_API_KEY must be set for acceptance tests")
	}

	if v := os.Getenv("VERGECLOUD_ENDPOINT"); v == "" {
		t.Fatal("VERGECLOUD_ENDPOINT must be set for acceptance tests")
	}
}
