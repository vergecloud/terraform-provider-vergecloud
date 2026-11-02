package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccHealthCheckResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccHealthCheckResourceConfig("example.com", "test-health-check", "http", "192.0.2.1", 80),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "domain_name", "example.com"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "name", "test-health-check"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "type", "http"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "address", "192.0.2.1"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "port", "80"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "enabled", "true"),
					resource.TestCheckResourceAttrSet("vergecloud_health_check.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_health_check.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccHealthCheckImportStateIdFunc,
			},
			// Update and Read testing
			{
				Config: testAccHealthCheckResourceConfigWithPath("example.com", "test-health-check", "http", "192.0.2.1", 80, "/health"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "path", "/health"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "interval", "30"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "timeout", "10"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccHealthCheckResource_Types(t *testing.T) {
	types := []string{"http", "https", "tcp", "icmp"}

	for _, checkType := range types {
		t.Run(fmt.Sprintf("type_%s", checkType), func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { provider.TestAccPreCheck(t) },
				ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: testAccHealthCheckResourceConfig("example.com", "test-check", checkType, "192.0.2.1", 80),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("vergecloud_health_check.test", "type", checkType),
						),
					},
				},
			})
		})
	}
}

func TestAccHealthCheckResource_HTTPS(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccHealthCheckResourceConfig("example.com", "https-check", "https", "example.com", 443),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "type", "https"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "port", "443"),
				),
			},
		},
	})
}

func TestAccHealthCheckResource_WithZone(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccHealthCheckResourceConfigWithZone("example.com", "zone-check", "us-east-1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "zone", "us-east-1"),
					resource.TestCheckResourceAttr("vergecloud_health_check.test", "description", "Health check with zone"),
				),
			},
		},
	})
}

func testAccHealthCheckResourceConfig(domainName, name, checkType, address string, port int) string {
	return fmt.Sprintf(`
resource "vergecloud_health_check" "test" {
  domain_name = %[1]q
  name        = %[2]q
  type        = %[3]q
  address     = %[4]q
  port        = %[5]d
  enabled     = true
}
`, domainName, name, checkType, address, port)
}

func testAccHealthCheckResourceConfigWithPath(domainName, name, checkType, address string, port int, path string) string {
	return fmt.Sprintf(`
resource "vergecloud_health_check" "test" {
  domain_name = %[1]q
  name        = %[2]q
  type        = %[3]q
  address     = %[4]q
  port        = %[5]d
  path        = %[6]q
  interval    = 30
  timeout     = 10
  retries     = 3
  enabled     = true
}
`, domainName, name, checkType, address, port, path)
}

func testAccHealthCheckResourceConfigWithZone(domainName, name, zone string) string {
	return fmt.Sprintf(`
resource "vergecloud_health_check" "test" {
  domain_name = %[1]q
  name        = %[2]q
  type        = "http"
  address     = "192.0.2.1"
  port        = 80
  zone        = %[3]q
  description = "Health check with zone"
  enabled     = true
}
`, domainName, name, zone)
}

func testAccHealthCheckImportStateIdFunc(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["vergecloud_health_check.test"]
	if !ok {
		return "", fmt.Errorf("not found: vergecloud_health_check.test")
	}

	return fmt.Sprintf("%s:%s", rs.Primary.Attributes["domain_name"], rs.Primary.ID), nil
}
