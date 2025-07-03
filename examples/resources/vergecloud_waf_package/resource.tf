resource "vergecloud_waf_package" "example_waf_package" {
  domain_name = "example.com"
  package_id  = "owasp"
  is_enabled  = true
}
