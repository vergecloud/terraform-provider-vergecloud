package delivery_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccPageRuleResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccPageRuleResourceConfig("example.com", "/*", "query_string", "30m"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_page_rule.test",
						"domain_name",
						"example.com",
					),
					resource.TestCheckResourceAttr("vergecloud_page_rule.test", "url", "/*"),
					resource.TestCheckResourceAttr(
						"vergecloud_page_rule.test",
						"cache_level",
						"query_string",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_page_rule.test",
						"cache_max_age",
						"30m",
					),
					resource.TestCheckResourceAttr("vergecloud_page_rule.test", "status", "true"),
					resource.TestCheckResourceAttrSet("vergecloud_page_rule.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_page_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccPageRuleImportStateIdFunc,
			},
			// Update and Read testing
			{
				Config: testAccPageRuleResourceConfigWithWAF("example.com", "/api/*", "uri", "1h"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_page_rule.test", "url", "/api/*"),
					resource.TestCheckResourceAttr(
						"vergecloud_page_rule.test",
						"cache_level",
						"uri",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_page_rule.test",
						"cache_max_age",
						"1h",
					),
					resource.TestCheckResourceAttr(
						"vergecloud_page_rule.test",
						"waf_status",
						"true",
					),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccPageRuleResource_CacheLevels(t *testing.T) {
	cacheLevels := []string{"off", "uri", "query_string"}

	for _, level := range cacheLevels {
		t.Run(fmt.Sprintf("cache_level_%s", level), func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { provider.TestAccPreCheck(t) },
				ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: testAccPageRuleResourceConfig(
							"example.com",
							"/test/*",
							level,
							"7200",
						),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(
								"vergecloud_page_rule.test",
								"cache_level",
								level,
							),
						),
					},
				},
			})
		})
	}
}

func TestAccPageRuleResource_WithRewrite(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccPageRuleResourceConfigWithRewrite("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"vergecloud_page_rule.test",
						"rewrite_url",
						"/new-path/$1",
					),
					resource.TestCheckResourceAttr("vergecloud_page_rule.test", "cors_header", "*"),
				),
			},
		},
	})
}

func testAccPageRuleResourceConfig(domainName, url, cacheLevel, cacheMaxAge string) string {
	return fmt.Sprintf(`
resource "vergecloud_page_rule" "test" {
  domain_name    = %[1]q
  url            = %[2]q
  cache_level    = %[3]q
  cache_max_age  = %[4]q
  status         = true
}
`, domainName, url, cacheLevel, cacheMaxAge)
}

func testAccPageRuleResourceConfigWithWAF(domainName, url, cacheLevel, cacheMaxAge string) string {
	return fmt.Sprintf(`
resource "vergecloud_page_rule" "test" {
  domain_name    = %[1]q
  url            = %[2]q
  cache_level    = %[3]q
  cache_max_age  = %[4]q
  status         = true
  waf_status     = true
}
`, domainName, url, cacheLevel, cacheMaxAge)
}

func testAccPageRuleResourceConfigWithRewrite(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_page_rule" "test" {
  domain_name    = %[1]q
  url            = "/old-path/(.*)"
  cache_level    = "query_string"
  status         = true
  rewrite_url    = "/new-path/$1"
  cors_header    = "*"
}
`, domainName)
}

func testAccPageRuleImportStateIdFunc(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["vergecloud_page_rule.test"]
	if !ok {
		return "", errors.New("not found: vergecloud_page_rule.test")
	}

	return fmt.Sprintf("%s:%s", rs.Primary.Attributes["domain_name"], rs.Primary.ID), nil
}
