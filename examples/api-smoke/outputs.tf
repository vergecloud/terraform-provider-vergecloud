output "dns_record_created" {
  description = "The created DNS record"
  value       = vergecloud_dns_record.www.id
}

output "dns_record_name" {
  description = "DNS record name"
  value       = vergecloud_dns_record.www.name
}

output "dns_record_type" {
  description = "DNS record type"
  value       = vergecloud_dns_record.www.type
}

output "dns_record_content" {
  description = "DNS record content/value"
  value       = vergecloud_dns_record.www.content
}