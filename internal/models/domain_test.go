package models

import (
	"encoding/json"
	"testing"
)

func TestDomainUnmarshalJSON_APITypeAndNsKeys(t *testing.T) {
	const raw = `{
		"id": "550e8400-e29b-41d4-a716-446655440000",
		"name": "example.com",
		"type": "full",
		"plan_level": 4,
		"status": "active",
		"ns_keys": ["ns1.example.net", "ns2.example.net"]
	}`

	var d Domain
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatal(err)
	}

	if d.DomainType != "full" {
		t.Fatalf("domain_type: got %q want full", d.DomainType)
	}

	if d.PlanLevel != 4 {
		t.Fatalf("plan_level: got %d want 4", d.PlanLevel)
	}

	if len(d.NameServers) != 2 || d.NameServers[0] != "ns1.example.net" {
		t.Fatalf("name_servers: %+v", d.NameServers)
	}
}

func TestDomainUnmarshalJSON_DeprecatedDomainField(t *testing.T) {
	const raw = `{"domain": "legacy.example.com", "type": "partial"}`

	var d Domain
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatal(err)
	}

	if d.Name != "legacy.example.com" {
		t.Fatalf("name: got %q", d.Name)
	}

	if d.DomainType != "partial" {
		t.Fatalf("type: got %q", d.DomainType)
	}
}
