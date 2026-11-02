package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccDomainResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDomainResourceConfig("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_domain.test", "name", "example.com"),
					resource.TestCheckResourceAttrSet("vergecloud_domain.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_domain.test",
				ImportState:       true,
				ImportStateVerify: true,
				// This is not normally necessary, but is here because this
				// example code does not have an actual upstream service.
				// Once the Read method is able to refresh information from
				// the upstream service, this can be removed.
				ImportStateVerifyIgnore: []string{"domain_type"},
			},
			// Update and Read testing
			{
				Config: testAccDomainResourceConfig("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_domain.test", "name", "example.com"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDomainResourceConfig(name string) string {
	return fmt.Sprintf(`
resource "vergecloud_domain" "test" {
  name        = %[1]q
  domain_type = "full"
}
`, name)
}
