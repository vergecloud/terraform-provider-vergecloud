resource "vergecloud_page_rule" "example_page_rule" {
  domain_name = "example.com"
  url         = "example.com/static/*"
  cache_level = "uri"
  status      = true
}
