package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWAFPackageResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccWAFPackageResourceConfig("example.com", "owasp_core_ruleset"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"domain_name",
						"example.com",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"package_id",
						"owasp_core_ruleset",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"is_enabled",
						"true",
					),
					resource.TestCheckResourceAttrSet("vergecloud_waf_package.test", "id"),
					resource.TestCheckResourceAttrSet("vergecloud_waf_package.test", "name"),
					resource.TestCheckResourceAttrSet(
						"vergecloud_waf_package.test",
						"package_provider",
					),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_waf_package.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccWAFPackageResourceConfigDisabled(
					"example.com",
					"owasp_core_ruleset",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"is_enabled",
						"false",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccWAFPackageResource_WithDisabledRules(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWAFPackageResourceConfigWithDisabledRules("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"domain_name",
						"example.com",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"disabled_rules.#",
						"2",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"disabled_rules.0",
						"rule_001",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"disabled_rules.1",
						"rule_002",
					),
				),
			},
		},
	})
}

func TestAccWAFPackageResource_WithParams(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWAFPackageResourceConfigWithParams("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"params.paranoia_level",
						"2",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_waf_package.test",
						"params.anomaly_threshold",
						"5",
					),
				),
			},
		},
	})
}

func testAccWAFPackageResourceConfig(domainName, packageID string) string {
	return fmt.Sprintf(`
resource "vergecloud_waf_package" "test" {
  domain_name = %[1]q
  package_id  = %[2]q
  is_enabled  = true
}
`, domainName, packageID)
}

func testAccWAFPackageResourceConfigDisabled(domainName, packageID string) string {
	return fmt.Sprintf(`
resource "vergecloud_waf_package" "test" {
  domain_name = %[1]q
  package_id  = %[2]q
  is_enabled  = false
}
`, domainName, packageID)
}

func testAccWAFPackageResourceConfigWithDisabledRules(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_waf_package" "test" {
  domain_name = %[1]q
  package_id  = "owasp_core_ruleset"
  is_enabled  = true
  
  disabled_rules = [
    "rule_001",
    "rule_002"
  ]
}
`, domainName)
}

func testAccWAFPackageResourceConfigWithParams(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_waf_package" "test" {
  domain_name = %[1]q
  package_id  = "owasp_core_ruleset"
  is_enabled  = true
  
  params = {
    paranoia_level     = "2"
    anomaly_threshold  = "5"
  }
}
`, domainName)
}
