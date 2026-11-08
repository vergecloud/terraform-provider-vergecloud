output "dns_txt_record_id" {
  description = "ID of the smoke TXT record"
  value       = vergecloud_dns_record.smoke_txt.id
}

output "dns_a_record_id" {
  description = "ID of the smoke A record"
  value       = vergecloud_dns_record.smoke_a.id
}

output "dns_a_record_fqdn" {
  description = "FQDN of the smoke A record"
  value       = "${vergecloud_dns_record.smoke_a.name}.${var.domain_name}"
}

output "page_rule_id" {
  description = "ID of the smoke page rule"
  value       = vergecloud_page_rule.smoke.id
}

output "existing_dns_record_count" {
  description = "DNS records already present on the domain (only if query_dns_records=true)"
  value       = var.query_dns_records ? length(data.vergecloud_dns_records.all[0].records) : null
}

output "existing_page_rule_count" {
  description = "Page rules already present on the domain"
  value       = length(data.vergecloud_page_rules.all.page_rules)
}

output "current_cache_status" {
  description = "Cache key granularity currently configured on the domain"
  value       = data.vergecloud_cache_settings.current.cache_status
}

output "managed_cache_status" {
  description = "Cache status after Terraform manages settings, or 'not-managed'"
  value       = var.manage_cache_settings ? one(vergecloud_cache_settings.this[*].cache_status) : "not-managed"
}

output "load_balancer_id" {
  description = "ID of the smoke load balancer"
  value       = vergecloud_load_balancer.smoke.id
}

output "load_balancer_pool_id" {
  description = "ID of the additional load balancer pool"
  value       = vergecloud_load_balancer_pool.smoke.id
}

output "advanced_load_balancer_id" {
  description = "ID of the smoke advanced load balancer"
  value       = vergecloud_advanced_load_balancer.smoke.id
}

output "firewall_rule_allow_id" {
  description = "ID of the smoke firewall allow rule"
  value       = vergecloud_firewall_rule.smoke_allow.id
}

output "firewall_rule_block_id" {
  description = "ID of the smoke firewall deny rule"
  value       = vergecloud_firewall_rule.smoke_block.id
}

output "waf_rule_protect_id" {
  description = "ID of the smoke WAF protect rule"
  value       = vergecloud_waf_rule.smoke_protect.id
}

output "waf_package_id" {
  description = "ID of the smoke WAF package"
  value       = vergecloud_waf_package.smoke.id
}

output "health_check_http_id" {
  description = "ID of the smoke HTTP health check"
  value       = vergecloud_health_check.smoke_http.id
}

output "health_check_tcp_id" {
  description = "ID of the smoke TCP health check"
  value       = vergecloud_health_check.smoke_tcp.id
}

output "rate_limit_rule_challenge_id" {
  description = "ID of the smoke rate limit challenge rule"
  value       = vergecloud_rate_limit_rule.smoke_challenge.id
}

output "rate_limit_rule_block_id" {
  description = "ID of the smoke rate limit block rule"
  value       = vergecloud_rate_limit_rule.smoke_block.id
}

output "ddos_rule_passthrough_id" {
  description = "ID of the smoke DDoS passthrough rule"
  value       = vergecloud_ddos_rule.smoke_passthrough.id
}

output "ddos_rule_protect_id" {
  description = "ID of the smoke DDoS protect rule"
  value       = vergecloud_ddos_rule.smoke_protect.id
}
