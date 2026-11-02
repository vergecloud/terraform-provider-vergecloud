package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccDdosSettingsResource(t *testing.T) {
	domainName := "example.com"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDdosSettingsResourceConfig(domainName, true, "protect"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "domain_name", domainName),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "is_enabled", "true"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "protection_mode", "protect"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "https_only", "false"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "ttl", "300"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "captcha_service", "recaptcha"),
					resource.TestCheckResourceAttrSet("vergecloud_ddos_settings.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_ddos_settings.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     domainName,
			},
			// Update and Read testing
			{
				Config: testAccDdosSettingsResourceConfig(domainName, true, "detect"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "domain_name", domainName),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "is_enabled", "true"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "protection_mode", "detect"),
				),
			},
			// Disable DDoS protection
			{
				Config: testAccDdosSettingsResourceConfig(domainName, false, "off"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "domain_name", domainName),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "is_enabled", "false"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "protection_mode", "off"),
				),
			},
		},
	})
}

func TestAccDdosSettingsResourceWithCaptcha(t *testing.T) {
	domainName := "example.com"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with captcha configuration
			{
				Config: testAccDdosSettingsResourceConfigWithCaptcha(domainName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "domain_name", domainName),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "is_enabled", "true"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "protection_mode", "protect"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "captcha_service", "hcaptcha"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "site_key", "test-site-key"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "secret_key", "test-secret-key"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "https_only", "true"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "ttl", "600"),
				),
			},
		},
	})
}

func TestAccDdosSettingsResourceWithCORS(t *testing.T) {
	domainName := "example.com"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with CORS configuration
			{
				Config: testAccDdosSettingsResourceConfigWithCORS(domainName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "domain_name", domainName),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "is_enabled", "true"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "access_origin", "*"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "access_headers", "Content-Type,Authorization"),
					resource.TestCheckResourceAttr("vergecloud_ddos_settings.test", "access_credentials", "true"),
					resource.TestCheckTypeSetElemAttr("vergecloud_ddos_settings.test", "access_methods.*", "GET"),
					resource.TestCheckTypeSetElemAttr("vergecloud_ddos_settings.test", "access_methods.*", "POST"),
				),
			},
		},
	})
}

func testAccDdosSettingsResourceConfig(domainName string, enabled bool, protectionMode string) string {
	return fmt.Sprintf(`
resource "vergecloud_ddos_settings" "test" {
  domain_name     = %[1]q
  is_enabled      = %[2]t
  protection_mode = %[3]q
  https_only      = false
  ttl             = 300
  captcha_service = "recaptcha"
}
`, domainName, enabled, protectionMode)
}

func testAccDdosSettingsResourceConfigWithCaptcha(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_ddos_settings" "test" {
  domain_name     = %[1]q
  is_enabled      = true
  protection_mode = "protect"
  https_only      = true
  ttl             = 600
  captcha_service = "hcaptcha"
  site_key        = "test-site-key"
  secret_key      = "test-secret-key"
}
`, domainName)
}

func testAccDdosSettingsResourceConfigWithCORS(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_ddos_settings" "test" {
  domain_name           = %[1]q
  is_enabled            = true
  protection_mode       = "protect"
  access_origin         = "*"
  access_methods        = ["GET", "POST", "PUT", "DELETE"]
  access_headers        = "Content-Type,Authorization"
  access_expose_headers = "X-Custom-Header"
  access_credentials    = "true"
}
`, domainName)
}

func testAccDdosSettingsImportStateIdFunc(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["vergecloud_ddos_settings.test"]
	if !ok {
		return "", fmt.Errorf("not found: vergecloud_ddos_settings.test")
	}

	return rs.Primary.Attributes["domain_name"], nil
}
