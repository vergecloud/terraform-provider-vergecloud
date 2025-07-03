resource "vergecloud_firewall_rule" "example_firewall_rule" {
  domain_name = "example.com"
  name        = "Block High Threat Traffic"
  filter_expr = "(cf.threat_score gt 10)"
  action      = "block"
  is_enabled  = true
  priority    = 1
  note        = "Block traffic with high threat score"
}
