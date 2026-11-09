vergecloud_endpoint   = "https://api.vergecloud.dev"
vergecloud_api_key    = ""  # Leave empty to read from VERGECLOUD_API_KEY env var
domain_name           = "sajad.run.place"
record_ip             = "192.0.2.10"
manage_cache_settings = false

# Data source query toggles (set to true to enable problematic queries on dev endpoint)
query_dns_records        = false
query_lb_regions         = false
query_firewall_templates = false
query_waf_presets        = false
query_domain             = false
manage_load_balancer_settings = false
manage_firewall_settings = false
manage_waf_settings = false
manage_rate_limit_settings = false
manage_ddos_settings = false
