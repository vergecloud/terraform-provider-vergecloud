resource "vergecloud_load_balancer" "example_load_balancer" {
  domain_name = "example.com"
  name        = "api-lb"
  is_enabled  = true
}
