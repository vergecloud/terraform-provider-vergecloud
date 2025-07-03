resource "vergecloud_dns_record" "example_dns_record" {
  domain_name = "example.com"
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
  proxied     = true
}
