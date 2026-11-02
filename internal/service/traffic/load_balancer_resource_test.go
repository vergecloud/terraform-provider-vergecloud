package provider_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccLoadBalancerResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccLoadBalancerResourceConfig("example.com", "test-lb"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"domain_name",
						"example.com",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"name",
						"test-lb",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"enabled",
						"true",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.#",
						"2",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.0.name",
						"origin1",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.0.address",
						"192.168.1.1",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.1.name",
						"origin2",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.1.address",
						"192.168.1.2",
					),
					resource.TestCheckResourceAttrSet("vergecloud_load_balancer.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_load_balancer.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources["vergecloud_load_balancer.test"]
					if !ok {
						return "", errors.New("resource not found")
					}
					return fmt.Sprintf(
						"%s:%s",
						rs.Primary.Attributes["domain_name"],
						rs.Primary.ID,
					), nil
				},
			},
			// Update and Read testing
			{
				Config: testAccLoadBalancerResourceConfigUpdated("example.com", "test-lb-updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"domain_name",
						"example.com",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"name",
						"test-lb-updated",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"enabled",
						"false",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.#",
						"1",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.0.name",
						"origin1",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_load_balancer.test",
						"origins.0.address",
						"192.168.1.10",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccLoadBalancerResourceConfig(domainName, name string) string {
	return fmt.Sprintf(`
resource "vergecloud_load_balancer" "test" {
  domain_name = %[1]q
  name        = %[2]q
  description = "Test load balancer"
  enabled     = true
  region      = "us-east-1"

  origins {
    name    = "origin1"
    address = "192.168.1.1"
    weight  = 1
    enabled = true
  }

  origins {
    name    = "origin2"
    address = "192.168.1.2"
    weight  = 2
    enabled = true
  }

  health_check {
    enabled  = true
    path     = "/health"
    interval = 30
    timeout  = 5
    retries  = 3
  }
}
`, domainName, name)
}

func testAccLoadBalancerResourceConfigUpdated(domainName, name string) string {
	return fmt.Sprintf(`
resource "vergecloud_load_balancer" "test" {
  domain_name = %[1]q
  name        = %[2]q
  description = "Updated test load balancer"
  enabled     = false
  region      = "us-west-1"

  origins {
    name    = "origin1"
    address = "192.168.1.10"
    weight  = 5
    enabled = true
  }

  health_check {
    enabled  = false
    path     = "/status"
    interval = 60
    timeout  = 10
    retries  = 5
  }
}
`, domainName, name)
}
