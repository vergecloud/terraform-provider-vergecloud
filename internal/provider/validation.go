package provider

import (
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

// ValidateDomainName validates a domain name format.
func ValidateDomainName(domain string) error {
	if domain == "" {
		return fmt.Errorf("domain name cannot be empty")
	}

	// Basic domain name regex pattern
	domainRegex := regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?)*$`)
	
	if !domainRegex.MatchString(domain) {
		return fmt.Errorf("invalid domain name format: %s", domain)
	}

	// Check length constraints
	if len(domain) > 253 {
		return fmt.Errorf("domain name too long: %s (max 253 characters)", domain)
	}

	// Check for valid TLD
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return fmt.Errorf("domain name must have at least one dot: %s", domain)
	}

	return nil
}

// ValidateIPAddress validates an IP address (IPv4 or IPv6).
func ValidateIPAddress(ip string) error {
	if ip == "" {
		return fmt.Errorf("IP address cannot be empty")
	}

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return fmt.Errorf("invalid IP address format: %s", ip)
	}

	return nil
}

// ValidateCIDR validates a CIDR notation.
func ValidateCIDR(cidr string) error {
	if cidr == "" {
		return fmt.Errorf("CIDR cannot be empty")
	}

	_, _, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("invalid CIDR format: %s", cidr)
	}

	return nil
}

// ValidateEmail validates an email address format.
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email address cannot be empty")
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email address format: %s", email)
	}

	return nil
}

// ValidateURL validates a URL format.
func ValidateURL(urlStr string) error {
	if urlStr == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL format: %s", urlStr)
	}

	if parsedURL.Scheme == "" {
		return fmt.Errorf("URL must include scheme (http/https): %s", urlStr)
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("URL must include host: %s", urlStr)
	}

	return nil
}

// ValidateURLPattern validates a URL pattern for rules.
func ValidateURLPattern(pattern string) error {
	if pattern == "" {
		return fmt.Errorf("URL pattern cannot be empty")
	}

	// Allow wildcards and basic path patterns
	validPatternRegex := regexp.MustCompile(`^[a-zA-Z0-9\-._~:/?#[\]@!$&'()*+,;=*%]+$`)
	
	if !validPatternRegex.MatchString(pattern) {
		return fmt.Errorf("invalid URL pattern format: %s", pattern)
	}

	return nil
}

// ValidateHTTPMethod validates an HTTP method.
func ValidateHTTPMethod(method string) error {
	validMethods := map[string]bool{
		"GET":     true,
		"POST":    true,
		"PUT":     true,
		"DELETE":  true,
		"PATCH":   true,
		"HEAD":    true,
		"OPTIONS": true,
		"TRACE":   true,
		"CONNECT": true,
	}

	upperMethod := strings.ToUpper(method)
	if !validMethods[upperMethod] {
		return fmt.Errorf("invalid HTTP method: %s", method)
	}

	return nil
}

// ValidateCountryCode validates an ISO 3166-1 alpha-2 country code.
func ValidateCountryCode(code string) error {
	if code == "" {
		return fmt.Errorf("country code cannot be empty")
	}

	if len(code) != 2 {
		return fmt.Errorf("country code must be 2 characters: %s", code)
	}

	// Basic validation - should be uppercase letters
	countryRegex := regexp.MustCompile(`^[A-Z]{2}$`)
	if !countryRegex.MatchString(code) {
		return fmt.Errorf("invalid country code format: %s (must be 2 uppercase letters)", code)
	}

	return nil
}

// ValidateOrganizationSize validates organization size values.
func ValidateOrganizationSize(size string) error {
	validSizes := map[string]bool{
		"small":      true,
		"medium":     true,
		"large":      true,
		"enterprise": true,
	}

	if !validSizes[strings.ToLower(size)] {
		return fmt.Errorf("invalid organization size: %s (must be one of: small, medium, large, enterprise)", size)
	}

	return nil
}

// ValidateRole validates user/member role values.
func ValidateRole(role string) error {
	validRoles := map[string]bool{
		"admin":  true,
		"member": true,
		"viewer": true,
	}

	if !validRoles[strings.ToLower(role)] {
		return fmt.Errorf("invalid role: %s (must be one of: admin, member, viewer)", role)
	}

	return nil
}

// ValidateScope validates member scope values.
func ValidateScope(scope string) error {
	validScopes := map[string]bool{
		"organization": true,
		"domain":       true,
	}

	if !validScopes[strings.ToLower(scope)] {
		return fmt.Errorf("invalid scope: %s (must be one of: organization, domain)", scope)
	}

	return nil
}

// ValidateDDoSProtectionMode validates DDoS protection mode values.
func ValidateDDoSProtectionMode(mode string) error {
	validModes := map[string]bool{
		"off":     true,
		"detect":  true,
		"protect": true,
	}

	if !validModes[strings.ToLower(mode)] {
		return fmt.Errorf("invalid DDoS protection mode: %s (must be one of: off, detect, protect)", mode)
	}

	return nil
}

// ValidateDDoSAction validates DDoS rule action values.
func ValidateDDoSAction(action string) error {
	validActions := map[string]bool{
		"allow":     true,
		"block":     true,
		"challenge": true,
	}

	if !validActions[strings.ToLower(action)] {
		return fmt.Errorf("invalid DDoS action: %s (must be one of: allow, block, challenge)", action)
	}

	return nil
}

// ValidateCaptchaService validates captcha service values.
func ValidateCaptchaService(service string) error {
	validServices := map[string]bool{
		"recaptcha": true,
		"hcaptcha":  true,
	}

	if !validServices[strings.ToLower(service)] {
		return fmt.Errorf("invalid captcha service: %s (must be one of: recaptcha, hcaptcha)", service)
	}

	return nil
}

// ValidatePurgeType validates cache purge type values.
func ValidatePurgeType(purgeType string) error {
	validTypes := map[string]bool{
		"all":  true,
		"tags": true,
		"urls": true,
	}

	if !validTypes[strings.ToLower(purgeType)] {
		return fmt.Errorf("invalid purge type: %s (must be one of: all, tags, urls)", purgeType)
	}

	return nil
}

// ValidateCustomPageType validates custom page type values.
func ValidateCustomPageType(pageType string) error {
	validTypes := map[string]bool{
		"ddos_captcha":        true,
		"ddos_js":             true,
		"error_500":           true,
		"firewall_error":      true,
		"rate_limit_exceeded": true,
		"secure_link_expired": true,
		"secure_link_invalid": true,
		"under_construction":  true,
		"waf_protection":      true,
	}

	if !validTypes[strings.ToLower(pageType)] {
		return fmt.Errorf("invalid custom page type: %s", pageType)
	}

	return nil
}

// ValidateHTTPStatusCode validates HTTP status codes.
func ValidateHTTPStatusCode(code int) error {
	if code < 100 || code > 599 {
		return fmt.Errorf("invalid HTTP status code: %d (must be between 100-599)", code)
	}

	return nil
}

// ValidateTTL validates TTL values (in seconds).
func ValidateTTL(ttl int) error {
	if ttl < 0 {
		return fmt.Errorf("TTL cannot be negative: %d", ttl)
	}

	if ttl > 86400 { // 24 hours
		return fmt.Errorf("TTL too large: %d (max 86400 seconds)", ttl)
	}

	return nil
}
