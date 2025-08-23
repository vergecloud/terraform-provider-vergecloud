package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccRateLimitRuleResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccRateLimitRuleResourceConfig("example.com", "/api/*", 100, 60),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "domain_name", "example.com"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "url_pattern", "/api/*"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "rate", "100"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "time_duration", "60"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "action", "block"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "is_enabled", "true"),
					resource.TestCheckResourceAttrSet("vergecloud_rate_limit_rule.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_rate_limit_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccRateLimitRuleImportStateIdFunc,
			},
			// Update and Read testing
			{
				Config: testAccRateLimitRuleResourceConfigWithBurst("example.com", "/api/*", 200, 120, 50),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "rate", "200"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "time_duration", "120"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "burst", "50"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccRateLimitRuleResource_Actions(t *testing.T) {
	actions := []string{"block", "challenge", "js_challenge", "managed_challenge", "log"}

	for _, action := range actions {
		t.Run(fmt.Sprintf("action_%s", action), func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { provider.TestAccPreCheck(t) },
				ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: testAccRateLimitRuleResourceConfigWithAction("example.com", "/test/*", action),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "action", action),
						),
					},
				},
			})
		})
	}
}

func TestAccRateLimitRuleResource_WithMethods(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRateLimitRuleResourceConfigWithMethods("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "allowed_methods.#", "2"),
					resource.TestCheckResourceAttr("vergecloud_rate_limit_rule.test", "exclude_sources.#", "1"),
				),
			},
		},
	})
}

func testAccRateLimitRuleResourceConfig(domainName, urlPattern string, rate, timeDuration int) string {
	return fmt.Sprintf(`
resource "vergecloud_rate_limit_rule" "test" {
  domain_name   = %[1]q
  url_pattern   = %[2]q
  rate          = %[3]d
  time_duration = %[4]d
  action        = "block"
  is_enabled    = true
  description   = "Test rate limit rule"
}
`, domainName, urlPattern, rate, timeDuration)
}

func testAccRateLimitRuleResourceConfigWithBurst(domainName, urlPattern string, rate, timeDuration, burst int) string {
	return fmt.Sprintf(`
resource "vergecloud_rate_limit_rule" "test" {
  domain_name   = %[1]q
  url_pattern   = %[2]q
  rate          = %[3]d
  time_duration = %[4]d
  burst         = %[5]d
  action        = "block"
  is_enabled    = true
  description   = "Test rate limit rule with burst"
}
`, domainName, urlPattern, rate, timeDuration, burst)
}

func testAccRateLimitRuleResourceConfigWithAction(domainName, urlPattern, action string) string {
	return fmt.Sprintf(`
resource "vergecloud_rate_limit_rule" "test" {
  domain_name   = %[1]q
  url_pattern   = %[2]q
  rate          = 50
  time_duration = 60
  action        = %[3]q
  is_enabled    = true
}
`, domainName, urlPattern, action)
}

func testAccRateLimitRuleResourceConfigWithMethods(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_rate_limit_rule" "test" {
  domain_name     = %[1]q
  url_pattern     = "/api/*"
  rate            = 100
  time_duration   = 60
  action          = "block"
  is_enabled      = true
  allowed_methods = ["GET", "POST"]
  exclude_sources = ["192.168.1.0/24"]
}
`, domainName)
}

func testAccRateLimitRuleImportStateIdFunc(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["vergecloud_rate_limit_rule.test"]
	if !ok {
		return "", fmt.Errorf("not found: vergecloud_rate_limit_rule.test")
	}

	return fmt.Sprintf("%s:%s", rs.Primary.Attributes["domain_name"], rs.Primary.ID), nil
}
