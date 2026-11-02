package client

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

func TestDNSRecordFromRequestA(t *testing.T) {
	record, err := dnsRecordFromRequest(models.CreateDNSRecordRequest{
		Name:          "www",
		Type:          "A",
		Ttl:           300,
		Cloud:         true,
		UpstreamHTTPS: "default",
		IPFilterMode: models.DNSRecordIPFilterMode{
			Count:     "single",
			GeoFilter: "none",
			Order:     "none",
		},
		Value: []map[string]any{{
			"ip":      "192.0.2.1",
			"port":    1,
			"weight":  0,
			"country": "US",
		}},
	})
	require.NoError(t, err)
	require.NotNil(t, record.ARecord)
	require.Equal(t, "192.0.2.1", record.ARecord.Value[0].Ip)

	payload, err := json.Marshal(record)
	require.NoError(t, err)
	require.Contains(t, string(payload), `"ip":"192.0.2.1"`)
}

func TestSDKServerURLAppendsCDNPath(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-api-key")
	require.NoError(t, err)
	require.Equal(t, "https://api.example.com/cdn/v1", client.SDK().GetConfig().Servers[0].URL)
}
