package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/provider"
)

func TestAccLogForwarderResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccLogForwarderResourceConfig("example.com", "test-forwarder", "syslog", "syslog.example.com:514"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "domain_name", "example.com"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "name", "test-forwarder"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "type", "syslog"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "destination", "syslog.example.com:514"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "enabled", "true"),
					resource.TestCheckResourceAttrSet("vergecloud_log_forwarder.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "vergecloud_log_forwarder.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLogForwarderImportStateIdFunc,
			},
			// Update and Read testing
			{
				Config: testAccLogForwarderResourceConfigWithConfig("example.com", "test-forwarder", "elasticsearch", "https://elastic.example.com:9200"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "type", "elasticsearch"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "destination", "https://elastic.example.com:9200"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "config.index", "vergecloud-logs"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccLogForwarderResource_Types(t *testing.T) {
	types := []string{"syslog", "elasticsearch", "s3", "webhook"}

	for _, forwarderType := range types {
		t.Run(fmt.Sprintf("type_%s", forwarderType), func(t *testing.T) {
			var destination string
			switch forwarderType {
			case "syslog":
				destination = "syslog.example.com:514"
			case "elasticsearch":
				destination = "https://elastic.example.com:9200"
			case "s3":
				destination = "s3://my-bucket/logs/"
			case "webhook":
				destination = "https://webhook.example.com/logs"
			}

			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { provider.TestAccPreCheck(t) },
				ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: testAccLogForwarderResourceConfig("example.com", "test-forwarder", forwarderType, destination),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "type", forwarderType),
							resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "destination", destination),
						),
					},
				},
			})
		})
	}
}

func TestAccLogForwarderResource_S3WithConfig(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccLogForwarderResourceConfigS3("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "type", "s3"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "config.region", "us-east-1"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "config.access_key_id", "AKIAIOSFODNN7EXAMPLE"),
				),
			},
		},
	})
}

func TestAccLogForwarderResource_Disabled(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { provider.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccLogForwarderResourceConfigDisabled("example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "enabled", "false"),
					resource.TestCheckResourceAttr("vergecloud_log_forwarder.test", "description", "Disabled log forwarder"),
				),
			},
		},
	})
}

func testAccLogForwarderResourceConfig(domainName, name, forwarderType, destination string) string {
	return fmt.Sprintf(`
resource "vergecloud_log_forwarder" "test" {
  domain_name = %[1]q
  name        = %[2]q
  type        = %[3]q
  destination = %[4]q
  enabled     = true
}
`, domainName, name, forwarderType, destination)
}

func testAccLogForwarderResourceConfigWithConfig(domainName, name, forwarderType, destination string) string {
	return fmt.Sprintf(`
resource "vergecloud_log_forwarder" "test" {
  domain_name = %[1]q
  name        = %[2]q
  type        = %[3]q
  destination = %[4]q
  enabled     = true
  
  config = {
    index = "vergecloud-logs"
    doc_type = "log"
  }
}
`, domainName, name, forwarderType, destination)
}

func testAccLogForwarderResourceConfigS3(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_log_forwarder" "test" {
  domain_name = %[1]q
  name        = "s3-forwarder"
  type        = "s3"
  destination = "s3://my-logs-bucket/vergecloud/"
  enabled     = true
  
  config = {
    region = "us-east-1"
    access_key_id = "AKIAIOSFODNN7EXAMPLE"
    secret_access_key = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
  }
}
`, domainName)
}

func testAccLogForwarderResourceConfigDisabled(domainName string) string {
	return fmt.Sprintf(`
resource "vergecloud_log_forwarder" "test" {
  domain_name = %[1]q
  name        = "disabled-forwarder"
  type        = "syslog"
  destination = "syslog.example.com:514"
  enabled     = false
  description = "Disabled log forwarder"
}
`, domainName)
}

func testAccLogForwarderImportStateIdFunc(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["vergecloud_log_forwarder.test"]
	if !ok {
		return "", fmt.Errorf("not found: vergecloud_log_forwarder.test")
	}

	return fmt.Sprintf("%s:%s", rs.Primary.Attributes["domain_name"], rs.Primary.ID), nil
}
