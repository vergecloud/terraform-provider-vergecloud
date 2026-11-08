package main

import (
	"fmt"
	"os"
	"sort"

	"gopkg.in/yaml.v3"
)

// Spec is the provider surface contract stored in provider_spec.yaml.
type Spec struct {
	SDKVersion string    `yaml:"sdk_version"`
	Services   []Service `yaml:"services"`
}

// Service maps one OpenAPI tag to one internal/service package.
type Service struct {
	Tag     string    `yaml:"tag"`
	Package string    `yaml:"package"`
	Types   []Type    `yaml:"types,omitempty"`
	Ignored []Ignored `yaml:"ignored,omitempty"`
}

// Type is a single Terraform resource or data source.
type Type struct {
	Name       string   `yaml:"name"`
	Kind       string   `yaml:"kind"`
	Operations []string `yaml:"operations"`
}

// Ignored records an SDK operation that is deliberately not exposed.
type Ignored struct {
	Operation string `yaml:"operation"`
	Reason    string `yaml:"reason"`
}

const (
	kindResource   = "resource"
	kindDataSource = "data-source"
)

func loadSpec(path string) (*Spec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var spec Spec
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	for _, svc := range spec.Services {
		for _, t := range svc.Types {
			if t.Kind != kindResource && t.Kind != kindDataSource {
				return nil, fmt.Errorf("service %q type %q: kind must be %q or %q, got %q",
					svc.Tag, t.Name, kindResource, kindDataSource, t.Kind)
			}

			if svc.Package == "" {
				return nil, fmt.Errorf("service %q declares type %q but has no package", svc.Tag, t.Name)
			}
		}
	}

	return &spec, nil
}

// serviceByTag indexes services by their OpenAPI tag.
func (s *Spec) serviceByTag() map[string]*Service {
	index := make(map[string]*Service, len(s.Services))
	for i := range s.Services {
		index[s.Services[i].Tag] = &s.Services[i]
	}

	return index
}

// coveredOperations returns every operation claimed by a type or marked ignored.
func (svc *Service) coveredOperations() map[string]bool {
	covered := make(map[string]bool)
	for _, t := range svc.Types {
		for _, op := range t.Operations {
			covered[op] = true
		}
	}

	for _, ig := range svc.Ignored {
		covered[ig.Operation] = true
	}

	return covered
}

// typeNames returns the sorted Terraform type names of the given kind.
func (s *Spec) typeNames(kind string) []string {
	var names []string

	for _, svc := range s.Services {
		for _, t := range svc.Types {
			if t.Kind == kind {
				names = append(names, t.Name)
			}
		}
	}

	sort.Strings(names)

	return names
}
