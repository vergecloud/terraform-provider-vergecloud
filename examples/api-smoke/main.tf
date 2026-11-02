# Smoke test: Look up existing domain and create DNS record
data "vergecloud_domain" "example" {
  name = "example.com"
}

# Create an A DNS record
resource "vergecloud_dns_record" "www" {
  domain_name = data.vergecloud_domain.example.name
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
}