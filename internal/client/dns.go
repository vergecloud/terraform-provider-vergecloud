package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	cdn "github.com/vergecloud/cdn-go-sdk"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// CreateDNSRecord creates a DNS record through the generated SDK.
func (c *Client) CreateDNSRecord(
	ctx context.Context,
	domain string,
	request models.CreateDNSRecordRequest,
) (*models.DNSRecord, error) {
	body, err := dnsRecordFromRequest(request)
	if err != nil {
		return nil, err
	}

	response, httpResponse, err := c.sdk.DNSManagementAPI.
		DnsRecordsStore(c.authContext(ctx), domain).
		DnsRecord(body).
		Execute()
	if err != nil {
		return nil, wrapSDKError(err, httpResponse)
	}

	if response == nil || response.Data == nil {
		return nil, errors.New("dns create response did not include a record")
	}

	return dnsRecordFromGeneric(response.Data)
}

// GetDNSRecord reads a DNS record through the generated SDK.
func (c *Client) GetDNSRecord(ctx context.Context, domain, id string) (*models.DNSRecord, error) {
	response, httpResponse, err := c.sdk.DNSManagementAPI.
		DnsRecordsShow(c.authContext(ctx), domain, id).
		Execute()
	if err != nil {
		return nil, wrapSDKError(err, httpResponse)
	}

	if response == nil || response.Data == nil {
		return nil, errors.New("dns read response did not include a record")
	}

	return dnsRecordFromGeneric(response.Data)
}

// UpdateDNSRecord updates a DNS record through the generated SDK.
func (c *Client) UpdateDNSRecord(
	ctx context.Context,
	domain, id string,
	request models.UpdateDNSRecordRequest,
) (*models.DNSRecord, error) {
	body, err := dnsRecordFromRequest(models.CreateDNSRecordRequest{
		Cloud:         request.Cloud,
		Name:          request.Name,
		Type:          request.Type,
		Ttl:           request.Ttl,
		Value:         request.Value,
		IPFilterMode:  request.IPFilterMode,
		UpstreamHTTPS: request.UpstreamHTTPS,
	})
	if err != nil {
		return nil, err
	}

	response, httpResponse, err := c.sdk.DNSManagementAPI.
		DnsRecordsUpdate(c.authContext(ctx), domain, id).
		DnsRecord(body).
		Execute()
	if err != nil {
		return nil, wrapSDKError(err, httpResponse)
	}

	if response == nil || response.Data == nil {
		return nil, errors.New("dns update response did not include a record")
	}

	return dnsRecordFromGeneric(response.Data)
}

// DeleteDNSRecord deletes a DNS record through the generated SDK.
func (c *Client) DeleteDNSRecord(ctx context.Context, domain, id string) error {
	_, httpResponse, err := c.sdk.DNSManagementAPI.
		DnsRecordsDestroy(c.authContext(ctx), domain, id).
		Execute()
	if err != nil {
		return wrapSDKError(err, httpResponse)
	}

	return nil
}

// ListDNSRecords lists DNS records through the generated SDK.
func (c *Client) ListDNSRecords(ctx context.Context, domain string) ([]models.DNSRecord, error) {
	response, httpResponse, err := c.sdk.DNSManagementAPI.
		DnsRecordsIndex(c.authContext(ctx), domain).
		Execute()
	if err != nil {
		return nil, wrapSDKError(err, httpResponse)
	}

	if response == nil {
		return nil, nil
	}

	records := make([]models.DNSRecord, 0, len(response.Data))
	for i := range response.Data {
		record, err := dnsRecordFromGeneric(&response.Data[i])
		if err != nil {
			return nil, err
		}

		records = append(records, *record)
	}

	return records, nil
}

func dnsRecordFromRequest(request models.CreateDNSRecordRequest) (cdn.DnsRecord, error) {
	recordType := strings.ToLower(request.Type)
	name := request.Name
	ttl := int32(request.Ttl)
	cloud := request.Cloud
	upstream := request.UpstreamHTTPS
	filter := &cdn.DnsRecordIpFilterMode{
		Count:     stringPtr(request.IPFilterMode.Count),
		GeoFilter: stringPtr(request.IPFilterMode.GeoFilter),
		Order:     stringPtr(request.IPFilterMode.Order),
	}

	switch recordType {
	case "a":
		ip, port, weight, country := addressValue(request.Value)
		record := cdn.NewARecord()
		record.Name = &name
		record.Ttl = &ttl
		record.Cloud = &cloud
		record.UpstreamHttps = &upstream
		record.IpFilterMode = filter
		record.Type = &recordType
		record.Value = []cdn.ARecordValue{{
			Ip:      ip,
			Port:    nullableInt32(port),
			Weight:  nullableInt32(weight),
			Country: nullableString(country),
		}}

		return cdn.ARecordAsDnsRecord(record), nil
	case "aaaa":
		ip, port, weight, country := addressValue(request.Value)
		record := cdn.NewAAAARecord()
		record.Name = &name
		record.Ttl = &ttl
		record.Cloud = &cloud
		record.UpstreamHttps = &upstream
		record.IpFilterMode = filter
		record.Type = &recordType
		record.Value = []cdn.AAAARecordValue{{
			Ip:      ip,
			Port:    nullableInt32(port),
			Weight:  nullableInt32(weight),
			Country: nullableString(country),
		}}

		return cdn.AAAARecordAsDnsRecord(record), nil
	case "cname", "ns":
		recordValue := cdn.NewCNAMERecordValue(contentString(request.Value, "host"), nullableString("source"))
		if recordType == "ns" {
			nsRecord := cdn.NewNSRecord()
			nsRecord.Name = &name
			nsRecord.Ttl = &ttl
			nsRecord.Cloud = &cloud
			nsRecord.UpstreamHttps = &upstream
			nsRecord.IpFilterMode = filter
			nsRecord.Type = &recordType
			nsRecord.Value = cdn.NewNSRecordValue(contentString(request.Value, "host"))

			return cdn.NSRecordAsDnsRecord(nsRecord), nil
		}

		record := cdn.NewCNAMERecord()
		record.Name = &name
		record.Ttl = &ttl
		record.Cloud = &cloud
		record.UpstreamHttps = &upstream
		record.IpFilterMode = filter
		record.Type = &recordType
		record.Value = recordValue

		return cdn.CNAMERecordAsDnsRecord(record), nil
	case "aname":
		record := cdn.NewANAMERecord()
		record.Name = &name
		record.Ttl = &ttl
		record.Cloud = &cloud
		record.UpstreamHttps = &upstream
		record.IpFilterMode = filter
		record.Type = &recordType
		record.Value = cdn.NewANAMERecordValue(contentString(request.Value, "host"), nullableString("source"))

		return cdn.ANAMERecordAsDnsRecord(record), nil
	case "txt", "spf", "dkim":
		text := contentString(request.Value, "text")
		value := cdn.NewTXTRecordValue(text)
		if recordType == "spf" {
			record := cdn.NewSPFRecord()
			record.Name = &name
			record.Ttl = &ttl
			record.Cloud = &cloud
			record.UpstreamHttps = &upstream
			record.IpFilterMode = filter
			record.Type = &recordType
			record.Value = value

			return cdn.SPFRecordAsDnsRecord(record), nil
		}
		if recordType == "dkim" {
			record := cdn.NewDKIMRecord()
			record.Name = &name
			record.Ttl = &ttl
			record.Cloud = &cloud
			record.UpstreamHttps = &upstream
			record.IpFilterMode = filter
			record.Type = &recordType
			record.Value = value

			return cdn.DKIMRecordAsDnsRecord(record), nil
		}

		record := cdn.NewTXTRecord()
		record.Name = &name
		record.Ttl = &ttl
		record.Cloud = &cloud
		record.UpstreamHttps = &upstream
		record.IpFilterMode = filter
		record.Type = &recordType
		record.Value = value

		return cdn.TXTRecordAsDnsRecord(record), nil
	case "mx":
		host, priority := mxValue(request.Value)
		record := cdn.NewMXRecord()
		record.Name = &name
		record.Ttl = &ttl
		record.Cloud = &cloud
		record.UpstreamHttps = &upstream
		record.IpFilterMode = filter
		record.Type = &recordType
		record.Value = cdn.NewMXRecordValue(host, nullableInt32(priority))

		return cdn.MXRecordAsDnsRecord(record), nil
	default:
		return cdn.DnsRecord{}, fmt.Errorf("unsupported DNS record type %q", recordType)
	}
}

func dnsRecordFromGeneric(record *cdn.DnsRecordGeneric) (*models.DNSRecord, error) {
	payload, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("encode DNS record: %w", err)
	}

	var decoded models.DNSRecord
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return nil, fmt.Errorf("decode DNS record: %w", err)
	}

	return &decoded, nil
}

func wrapSDKError(err error, response *http.Response) error {
	if err == nil {
		return nil
	}

	statusCode := 0
	if response != nil {
		statusCode = response.StatusCode
	}

	var openAPIError cdn.GenericOpenAPIError
	if errors.As(err, &openAPIError) || statusCode >= http.StatusBadRequest {
		message := err.Error()
		if statusCode == 0 {
			statusCode = http.StatusBadGateway
		}

		return &APIError{
			StatusCode: statusCode,
			Message:    message,
		}
	}

	return err
}

func addressValue(value any) (string, int, int, string) {
	items, ok := value.([]map[string]any)
	if !ok || len(items) == 0 {
		return "", 0, 0, ""
	}

	item := items[0]

	return stringField(item, "ip"), intField(item, "port"), intField(item, "weight"), stringField(item, "country")
}

func mxValue(value any) (string, int) {
	item, ok := value.(map[string]any)
	if !ok {
		return "", 0
	}

	return stringField(item, "host"), intField(item, "priority")
}

func contentString(value any, key string) string {
	item, ok := value.(map[string]any)
	if !ok {
		return ""
	}

	return stringField(item, key)
}

func stringField(item map[string]any, key string) string {
	field, _ := item[key].(string)

	return field
}

func intField(item map[string]any, key string) int {
	switch field := item[key].(type) {
	case int:
		return field
	case int32:
		return int(field)
	case int64:
		return int(field)
	case float64:
		return int(field)
	default:
		return 0
	}
}

func stringPtr(value string) *string {
	return &value
}

func nullableString(value string) cdn.NullableString {
	return *cdn.NewNullableString(&value)
}

func nullableInt32(value int) cdn.NullableInt32 {
	converted := int32(value)

	return *cdn.NewNullableInt32(&converted)
}
