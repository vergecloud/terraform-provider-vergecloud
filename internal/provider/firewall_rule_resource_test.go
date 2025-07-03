package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccFirewallRuleResource(t *testing.T) {
	resource.Test(
		t, resource.TestCase{
			PreCheck:                 func() { provider.TestAccPreCheck(t) },
			ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				// Create and Read testing
				{
					Config: testAccFirewallRuleResourceConfig(
						"example.com", "Block Bad Bots",
						"(cf.client.bot) and not (cf.verified_bot)", "block",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"domain_name",
							"example.com",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"name",
							"Block Bad Bots",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test", "filter_expr",
							"(cf.client.bot) and not (cf.verified_bot)",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"action",
							"block",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"is_enabled",
							"true",
						),
						resource.TestCheckResourceAttrSet("vergecloud_firewall_rule.test", "id"),
					),
				},
				// ImportState testing
				{
					ResourceName:      "vergecloud_firewall_rule.test",
					ImportState:       true,
					ImportStateVerify: true,
				},
				// Update and Read testing
				{
					Config: testAccFirewallRuleResourceConfig(
						"example.com", "Block Bad Bots Updated",
						"(cf.client.bot) and not (cf.verified_bot)", "challenge",
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"name",
							"Block Bad Bots Updated",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"action",
							"challenge",
						),
					),
				},
				// Delete testing automatically occurs in TestCase
			},
		},
	)
}

func TestAccFirewallRuleResource_WithActionDetails(t *testing.T) {
	resource.Test(
		t, resource.TestCase{
			PreCheck:                 func() { provider.TestAccPreCheck(t) },
			ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{
					Config: testAccFirewallRuleResourceConfigWithActionDetails("example.com"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"domain_name",
							"example.com",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"name",
							"Rate Limit Rule",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"action",
							"rate_limit",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"action_details.rate",
							"100",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"action_details.period",
							"60",
						),
					),
				},
			},
		},
	)
}

func TestAccFirewallRuleResource_WithPriorityAndNote(t *testing.T) {
	resource.Test(
		t, resource.TestCase{
			PreCheck:                 func() { provider.TestAccPreCheck(t) },
			ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{
					Config: testAccFirewallRuleResourceConfigWithPriorityAndNote("example.com"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"priority",
							"1",
						),
						resource.TestCheckResourceAttr(
							"vergecloud_firewall_rule.test",
							"note",
							"High priority security rule",
						),
					),
				},
			},
		},
	)
}

func testAccFirewallRuleResourceConfig(domainName, name, filterExpr, action string) string {
	return fmt.Sprintf(
		`
resource "vergecloud_firewall_rule" "test" {
  domain_name = %[1]q
  name        = %[2]q
  filter_expr = %[3]q
  action      = %[4]q
  is_enabled  = true
}
`, domainName, name, filterExpr, action,
	)
}

func testAccFirewallRuleResourceConfigWithActionDetails(domainName string) string {
	return fmt.Sprintf(
		`
resource "vergecloud_firewall_rule" "test" {
  domain_name = %[1]q
  name        = "Rate Limit Rule"
  filter_expr = "http.request.uri.path matches \"^/api/\""
  action      = "rate_limit"
  is_enabled  = true
  
  action_details = {
    rate   = "100"
    period = "60"
  }
}
`, domainName,
	)
}

func testAccFirewallRuleResourceConfigWithPriorityAndNote(domainName string) string {
	return fmt.Sprintf(
		`
resource "vergecloud_firewall_rule" "test" {
  domain_name = %[1]q
  name        = "High Priority Block"
  filter_expr = "ip.src in {192.0.2.0/24}"
  action      = "block"
  is_enabled  = true
  priority    = 1
  note        = "High priority security rule"
}
`, domainName,
	)
}
