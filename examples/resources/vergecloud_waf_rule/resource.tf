resource "vergecloud_waf_rule" "example_waf_rule" {
  domain_name = "example.com"
  package_id  = "owasp"
  rule_id     = "100001"
  mode        = "on"
}
