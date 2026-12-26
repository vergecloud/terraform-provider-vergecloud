package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn"
)

// Gate for generated code: fails the build when the generator emits a broken,
// duplicated or unusable resource. Run via `make validate-generated`.

func TestGeneratedResources(t *testing.T) {
	ctx := context.Background()
	seen := map[string]bool{}
	for _, f := range cdn.Resources() {
		r := f()
		var m resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "vergecloud"}, &m)
		name := m.TypeName
		if !strings.HasPrefix(name, "vergecloud_") || seen[name] {
			t.Errorf("%q: bad or duplicate type name", name)
		}
		seen[name] = true

		var s resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &s)
		if s.Diagnostics.HasError() {
			t.Errorf("%s: schema error: %v", name, s.Diagnostics)
			continue
		}
		if d := s.Schema.ValidateImplementation(ctx); d.HasError() {
			t.Errorf("%s: invalid schema: %v", name, d)
		}
		configurable := false
		for k, a := range s.Schema.Attributes {
			if a.IsRequired() || a.IsOptional() {
				configurable = true
			}
			if a.IsRequired() && a.IsComputed() {
				t.Errorf("%s.%s: required and computed", name, k)
			}
		}
		if !configurable {
			t.Errorf("%s: no configurable attribute (should be a data source)", name)
		}
	}
	if len(seen) == 0 {
		t.Fatal("no generated resources under internal/sources/")
	}
}

func TestGeneratedDataSources(t *testing.T) {
	ctx := context.Background()
	seen := map[string]bool{}
	for _, f := range cdn.DataSources() {
		d := f()
		var m datasource.MetadataResponse
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "vergecloud"}, &m)
		name := m.TypeName
		if !strings.HasPrefix(name, "vergecloud_") || seen[name] {
			t.Errorf("%q: bad or duplicate type name", name)
		}
		seen[name] = true

		var s datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &s)
		if s.Diagnostics.HasError() {
			t.Errorf("%s: schema error: %v", name, s.Diagnostics)
			continue
		}
		if dg := s.Schema.ValidateImplementation(ctx); dg.HasError() {
			t.Errorf("%s: invalid schema: %v", name, dg)
		}
		for k, a := range s.Schema.Attributes {
			if a.IsRequired() && a.IsComputed() {
				t.Errorf("%s.%s: required and computed", name, k)
			}
			if k == "domain" && !a.IsRequired() && !a.IsOptional() {
				t.Errorf("%s: domain is computed-only, so lookup is impossible", name)
			}
		}
	}
}
