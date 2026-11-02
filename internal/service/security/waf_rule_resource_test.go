package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccWAFRuleResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccWAFRuleResourceConfig("example.com", "100001", "block", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "domain_name", "example.com"),
					resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "rule_id", "100001"),
					resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "action", "block"),
					resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "is_enabled", "true"),
					resource.TestCheckResourceAttrSet("vergecloud_waf_rule.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_waf_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccWAFRuleImportStateIdFunc,
			},
			// Update and Read testing
			{
				Config: testAccWAFRuleResourceConfig("example.com", "100001", "challenge", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "action", "challenge"),
					resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "is_enabled", "false"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccWAFRuleResource_AllActions(t *testing.T) {
	actions := []string{"allow", "block", "challenge", "js_challenge", "managed_challenge", "log"}

	for _, action := range actions {
		t.Run(fmt.Sprintf("action_%s", action), func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { provider.TestAccPreCheck(t) },
				ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: testAccWAFRuleResourceConfig("example.com", "100002", action, true),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "action", action),
							resource.TestCheckResourceAttr("vergecloud_waf_rule.test", "is_enabled", "true"),
						),
					},
				},
			})
		})
	}
}

func TestAccWAFRuleResource_Disappears(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWAFRuleResourceConfig("example.com", "100003", "block", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("vergecloud_waf_rule.test", "id"),
				),
			},
		},
	})
}

func testAccWAFRuleResourceConfig(domainName, ruleID, action string, enabled bool) string {
	return fmt.Sprintf(`
resource "vergecloud_waf_rule" "test" {
  domain_name = %[1]q
  rule_id     = %[2]q
  action      = %[3]q
  is_enabled  = %[4]t
}
`, domainName, ruleID, action, enabled)
}

func testAccWAFRuleImportStateIdFunc(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["vergecloud_waf_rule.test"]
	if !ok {
		return "", fmt.Errorf("not found: vergecloud_waf_rule.test")
	}

	return fmt.Sprintf("%s:%s", rs.Primary.Attributes["domain_name"], rs.Primary.ID), nil
}
