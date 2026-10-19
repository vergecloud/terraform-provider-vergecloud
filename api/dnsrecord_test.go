// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package vergecloud_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/stainless-sdks/vergecloud-go"
	"github.com/stainless-sdks/vergecloud-go/internal/testutil"
	"github.com/stainless-sdks/vergecloud-go/option"
)

func TestDNSRecordNewWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.New(
		context.TODO(),
		"example.com",
		vergecloud.DNSRecordNewParams{
			DNSRecord: vergecloud.DNSRecordUnionParam{
				OfDNSRecordARecord: &vergecloud.DNSRecordARecordParam{
					BaseDNSRecordParam: vergecloud.BaseDNSRecordParam{
						Cloud: vergecloud.Bool(true),
						IPFilterMode: vergecloud.BaseDNSRecordIPFilterModeParam{
							Count:     "single",
							GeoFilter: "none",
							Order:     "none",
						},
						Name:          vergecloud.String("name"),
						Ttl:           120,
						UpstreamHTTPS: vergecloud.BaseDNSRecordUpstreamHTTPSDefault,
					},
					Type: "a",
					Value: []vergecloud.DNSRecordARecordValueParam{{
						IP:      "192.168.1.1",
						Country: vergecloud.String("US"),
						Port:    vergecloud.Int(1),
						Weight:  vergecloud.Int(0),
					}},
				},
			},
		},
	)
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDNSRecordGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.Get(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		vergecloud.DNSRecordGetParams{
			Domain: "example.com",
		},
	)
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDNSRecordUpdateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.Update(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		vergecloud.DNSRecordUpdateParams{
			Domain: "example.com",
			DNSRecord: vergecloud.DNSRecordUnionParam{
				OfDNSRecordARecord: &vergecloud.DNSRecordARecordParam{
					BaseDNSRecordParam: vergecloud.BaseDNSRecordParam{
						Cloud: vergecloud.Bool(true),
						IPFilterMode: vergecloud.BaseDNSRecordIPFilterModeParam{
							Count:     "single",
							GeoFilter: "none",
							Order:     "none",
						},
						Name:          vergecloud.String("name"),
						Ttl:           120,
						UpstreamHTTPS: vergecloud.BaseDNSRecordUpstreamHTTPSDefault,
					},
					Type: "a",
					Value: []vergecloud.DNSRecordARecordValueParam{{
						IP:      "192.168.1.1",
						Country: vergecloud.String("US"),
						Port:    vergecloud.Int(1),
						Weight:  vergecloud.Int(0),
					}},
				},
			},
		},
	)
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDNSRecordListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.List(
		context.TODO(),
		"example.com",
		vergecloud.DNSRecordListParams{
			Page:    vergecloud.Int(0),
			PerPage: vergecloud.Int(0),
			Search:  vergecloud.String("search"),
			Type:    vergecloud.String("type"),
		},
	)
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDNSRecordDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.Delete(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		vergecloud.DNSRecordDeleteParams{
			Domain: "example.com",
		},
	)
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDNSRecordExport(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.Export(context.TODO(), "example.com")
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDNSRecordImportWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.Import(
		context.TODO(),
		"example.com",
		vergecloud.DNSRecordImportParams{
			FZoneFile: io.Reader(bytes.NewBuffer([]byte("Example data"))),
		},
	)
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestDNSRecordToggleCloud(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := vergecloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithBearerToken("My Bearer Token"),
	)
	_, err := client.DNS.Records.ToggleCloud(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		vergecloud.DNSRecordToggleCloudParams{
			Domain: "example.com",
			Cloud:  true,
		},
	)
	if err != nil {
		var apierr *vergecloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
