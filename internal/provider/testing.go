package provider

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"vergecloud": providerserver.NewProtocol6WithError(New("test")()),
}

// testAccPreCheck verifies and sets up necessary conditions for acceptance tests
func testAccPreCheck(t *testing.T) {
	// Check for required environment variables
	if v := os.Getenv("VERGECLOUD_TOKEN"); v == "" {
		t.Fatal("VERGECLOUD_TOKEN must be set for acceptance tests")
	}

	if v := os.Getenv("VERGECLOUD_ENDPOINT"); v == "" {
		t.Fatal("VERGECLOUD_ENDPOINT must be set for acceptance tests")
	}
}

// testAccCheckResourceExists is a generic function to check if a resource exists
func testAccCheckResourceExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("resource ID not set")
		}

		return nil
	}
}

// testAccCheckResourceDestroy is a generic function to check if a resource was destroyed
func testAccCheckResourceDestroy(resourceType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}

			// If we reach here, the resource still exists
			return fmt.Errorf("resource %s still exists", resourceType)
		}

		return nil
	}
}

// TestAccProvider tests that the provider can be instantiated
func TestAccProvider(t *testing.T) {
	provider := New("test")()
	if provider == nil {
		t.Fatal("Provider should not be nil")
	}
}

// TestAccProviderConfigure tests provider configuration
func TestAccProviderConfigure(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(),
				Check:  resource.ComposeTestCheckFunc(
				// Add checks here if needed
				),
			},
		},
	})
}

// testAccProviderConfig returns a basic provider configuration for testing
func testAccProviderConfig() string {
	return `
provider "vergecloud" {
  # Configuration will be provided via environment variables
}
`
}

// testAccRandomName generates a random name for testing resources
func testAccRandomName(prefix string) string {
	return fmt.Sprintf("%s-test-%d", prefix, rand.Intn(100000))
}

// testAccCheckResourceAttr is a helper to check resource attributes
func testAccCheckResourceAttr(name, key, value string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttr(name, key, value)
}

// testAccCheckResourceAttrSet is a helper to check that a resource attribute is set
func testAccCheckResourceAttrSet(name, key string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrSet(name, key)
}

// MockClient creates a mock client for unit testing
type MockClient struct {
	// Add mock methods and responses here
	responses map[string]interface{}
	errors    map[string]error
}

// NewMockClient creates a new mock client
func NewMockClient() *MockClient {
	return &MockClient{
		responses: make(map[string]interface{}),
		errors:    make(map[string]error),
	}
}

// SetResponse sets a mock response for a given path
func (m *MockClient) SetResponse(path string, response interface{}) {
	m.responses[path] = response
}

// SetError sets a mock error for a given path
func (m *MockClient) SetError(path string, err error) {
	m.errors[path] = err
}

// Get implements a mock GET request
func (m *MockClient) Get(ctx context.Context, path string, result interface{}) error {
	if err, exists := m.errors[path]; exists {
		return err
	}

	if response, exists := m.responses[path]; exists {
		// In a real implementation, you would marshal/unmarshal the response
		// For now, this is a placeholder
		_ = response
		return nil
	}

	return fmt.Errorf("no mock response configured for path: %s", path)
}

// Post implements a mock POST request
func (m *MockClient) Post(ctx context.Context, path string, body interface{}, result interface{}) error {
	if err, exists := m.errors[path]; exists {
		return err
	}

	if response, exists := m.responses[path]; exists {
		// In a real implementation, you would marshal/unmarshal the response
		// For now, this is a placeholder
		_ = response
		return nil
	}

	return fmt.Errorf("no mock response configured for path: %s", path)
}

// Put implements a mock PUT request
func (m *MockClient) Put(ctx context.Context, path string, body interface{}, result interface{}) error {
	if err, exists := m.errors[path]; exists {
		return err
	}

	if response, exists := m.responses[path]; exists {
		// In a real implementation, you would marshal/unmarshal the response
		// For now, this is a placeholder
		_ = response
		return nil
	}

	return fmt.Errorf("no mock response configured for path: %s", path)
}

// Delete implements a mock DELETE request
func (m *MockClient) Delete(ctx context.Context, path string) error {
	if err, exists := m.errors[path]; exists {
		return err
	}

	return nil
}

// BuildPath implements the BuildPath method
func (m *MockClient) BuildPath(pathTemplate string, params map[string]string) string {
	path := pathTemplate
	for _, value := range params {
		path = fmt.Sprintf(path, value)
	}
	return path
}
