package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Operation is one OpenAPI operation as the SDK generator sees it.
type Operation struct {
	ID      string
	Tag     string
	Method  string
	Path    string
	Summary string
}

// openAPIDoc is the minimal subset of the OpenAPI document we need.
type openAPIDoc struct {
	Paths map[string]map[string]struct {
		OperationID string   `yaml:"operationId"` //nolint:tagliatelle // matches the OpenAPI spec key
		Summary     string   `yaml:"summary"`
		Tags        []string `yaml:"tags"`
	} `yaml:"paths"`
}

// sdkModule is the Go module that ships the OpenAPI document.
const sdkModule = "github.com/vergecloud/cdn-go-sdk"

// sdkSpecPath locates api/openapi.yaml inside the resolved SDK module directory,
// so the spec always matches the version pinned in go.mod.
func sdkSpecPath() (string, error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", sdkModule).Output()
	if err != nil {
		return "", fmt.Errorf("locate %s module: %w", sdkModule, err)
	}

	dir := strings.TrimSpace(string(out))
	if dir == "" {
		return "", fmt.Errorf("module %s has no local directory", sdkModule)
	}

	return filepath.Join(dir, "api", "openapi.yaml"), nil
}

// loadOperations parses every tagged operation from the OpenAPI document.
func loadOperations(path string) ([]Operation, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var doc openAPIDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	var ops []Operation

	for urlPath, methods := range doc.Paths {
		for method, op := range methods {
			if op.OperationID == "" || len(op.Tags) == 0 {
				continue
			}

			ops = append(ops, Operation{
				ID:      op.OperationID,
				Tag:     op.Tags[0],
				Method:  strings.ToUpper(method),
				Path:    urlPath,
				Summary: op.Summary,
			})
		}
	}

	sort.Slice(ops, func(i, j int) bool {
		if ops[i].Tag != ops[j].Tag {
			return ops[i].Tag < ops[j].Tag
		}

		return ops[i].ID < ops[j].ID
	})

	return ops, nil
}

// operationsByTag groups operations by their OpenAPI tag.
func operationsByTag(ops []Operation) map[string][]Operation {
	byTag := make(map[string][]Operation)
	for _, op := range ops {
		byTag[op.Tag] = append(byTag[op.Tag], op)
	}

	return byTag
}
