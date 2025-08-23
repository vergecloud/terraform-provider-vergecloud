package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccOrganizationResource(t *testing.T) {
	orgName := "Test Organization"
	orgDescription := "Test organization for Terraform provider"
	orgWebsite := "https://test.example.com"
	orgIndustry := "Technology"
	orgSize := "medium"
	orgCountry := "US"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccOrganizationResourceConfig(orgName, orgDescription, orgWebsite, orgIndustry, orgSize, orgCountry),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_organization.test", "name", orgName),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "description", orgDescription),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "website", orgWebsite),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "industry", orgIndustry),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "size", orgSize),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "country", orgCountry),
					resource.TestCheckResourceAttrSet("vergecloud_organization.test", "id"),
					resource.TestCheckResourceAttrSet("vergecloud_organization.test", "created_at"),
					resource.TestCheckResourceAttrSet("vergecloud_organization.test", "updated_at"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_organization.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccOrganizationResourceConfig(orgName+" Updated", orgDescription+" Updated", orgWebsite, orgIndustry, "large", orgCountry),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_organization.test", "name", orgName+" Updated"),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "description", orgDescription+" Updated"),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "size", "large"),
				),
			},
		},
	})
}

func TestAccOrganizationResourceMinimal(t *testing.T) {
	orgName := "Minimal Organization"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with minimal configuration
			{
				Config: testAccOrganizationResourceConfigMinimal(orgName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_organization.test", "name", orgName),
					resource.TestCheckResourceAttrSet("vergecloud_organization.test", "id"),
					resource.TestCheckResourceAttrSet("vergecloud_organization.test", "created_at"),
				),
			},
		},
	})
}

func TestAccOrganizationResourceEnterprise(t *testing.T) {
	orgName := "Enterprise Organization"
	orgDescription := "Large enterprise organization"
	orgWebsite := "https://enterprise.example.com"
	orgIndustry := "Financial Services"
	orgSize := "enterprise"
	orgCountry := "US"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create enterprise organization
			{
				Config: testAccOrganizationResourceConfig(orgName, orgDescription, orgWebsite, orgIndustry, orgSize, orgCountry),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_organization.test", "name", orgName),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "description", orgDescription),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "website", orgWebsite),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "industry", orgIndustry),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "size", orgSize),
					resource.TestCheckResourceAttr("vergecloud_organization.test", "country", orgCountry),
				),
			},
		},
	})
}

func testAccOrganizationResourceConfig(name, description, website, industry, size, country string) string {
	return fmt.Sprintf(`
resource "vergecloud_organization" "test" {
  name        = %[1]q
  description = %[2]q
  website     = %[3]q
  industry    = %[4]q
  size        = %[5]q
  country     = %[6]q
}
`, name, description, website, industry, size, country)
}

func testAccOrganizationResourceConfigMinimal(name string) string {
	return fmt.Sprintf(`
resource "vergecloud_organization" "test" {
  name = %[1]q
}
`, name)
}
