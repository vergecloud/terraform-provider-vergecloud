package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// specgen reconciles provider_spec.yaml against the OpenAPI document shipped
// with github.com/vergecloud/cdn-go-sdk and either reports gaps (`check`) or
// scaffolds the missing Terraform types in the correct service package
// (`scaffold`). The categorization mirrors the SDK: one OpenAPI tag per
// internal/service/<package> directory.
func main() {
	os.Exit(run())
}

// run executes the requested command and returns the process exit code.
func run() int {
	fs := flag.NewFlagSet("specgen", flag.ExitOnError)
	specPath := fs.String("spec", "provider_spec.yaml", "path to provider_spec.yaml")
	openapiPath := fs.String(
		"openapi",
		"",
		"path to SDK openapi.yaml (defaults to the module pinned in go.mod)",
	)
	root := fs.String("root", ".", "repository root used to resolve generated file paths")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: specgen [flags] <check|scaffold|list>")
		fs.PrintDefaults()
	}

	if len(os.Args) < 2 {
		fs.Usage()

		return 2
	}

	if err := fs.Parse(os.Args[2:]); err != nil {
		return 2
	}

	cmd := os.Args[1]

	spec, err := loadSpec(*specPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "specgen:", err)
		return 1
	}

	resolved := *openapiPath
	if resolved == "" {
		resolved, err = sdkSpecPath()
		if err != nil {
			fmt.Fprintln(os.Stderr, "specgen:", err)
			return 1
		}
	}

	ops, err := loadOperations(resolved)
	if err != nil {
		fmt.Fprintln(os.Stderr, "specgen:", err)
		return 1
	}

	switch cmd {
	case "check":
		return runCheck(spec, ops)
	case "scaffold":
		return runScaffold(spec, ops, *root)
	case "list":
		runList(ops)
		return 0
	default:
		fs.Usage()

		return 2
	}
}

// runCheck reports every SDK operation not covered by a type or ignored list,
// plus any tag the spec declares that the SDK no longer exports.
func runCheck(spec *Spec, ops []Operation) int {
	sdkVersion, err := goModVersion(sdkModule)
	if err == nil && sdkVersion != "" && sdkVersion != spec.SDKVersion {
		fmt.Fprintf(
			os.Stderr,
			"warn: spec sdk_version=%s but go.mod pins %s\n",
			spec.SDKVersion,
			sdkVersion,
		)
	}

	byTag := operationsByTag(ops)
	services := spec.serviceByTag()

	var gaps int

	for tag, svcOps := range byTag {
		svc, ok := services[tag]
		if !ok {
			fmt.Fprintf(
				os.Stderr,
				"gap: tag %q has %d operations but no service entry\n",
				tag,
				len(svcOps),
			)
			gaps += len(svcOps)

			continue
		}

		covered := svc.coveredOperations()
		for _, op := range svcOps {
			if !covered[op.ID] {
				fmt.Fprintf(os.Stderr, "gap: %s [%s %s] uncovered under tag %q (package %q)\n",
					op.ID, op.Method, op.Path, tag, svc.Package)

				gaps++
			}
		}
	}

	for _, svc := range spec.Services {
		if _, ok := byTag[svc.Tag]; !ok {
			fmt.Fprintf(os.Stderr, "warn: spec tag %q no longer exists in the SDK\n", svc.Tag)
		}
	}

	if gaps == 0 {
		fmt.Println("spec-check: every SDK operation is covered or ignored")
		return 0
	}

	fmt.Fprintf(
		os.Stderr,
		"\nspec-check: %d uncovered operation(s); run `make spec-scaffold` to generate stubs\n",
		gaps,
	)

	return 1
}

// runScaffold writes service, example, and import stubs for every uncovered
// operation group. Existing files are never overwritten.
func runScaffold(spec *Spec, ops []Operation, root string) int {
	byTag := operationsByTag(ops)
	services := spec.serviceByTag()

	var (
		written     []string
		skipped     []string
		registerRes []Candidate
		registerDS  []Candidate
		specPatch   = map[string][]Candidate{}
		unmapped    []Operation
	)

	for tag, svcOps := range byTag {
		svc, ok := services[tag]
		if !ok {
			fmt.Fprintf(
				os.Stderr,
				"skip: tag %q has no service entry; add it to provider_spec.yaml first\n",
				tag,
			)
			continue
		}

		covered := svc.coveredOperations()

		var pending []Operation
		for _, op := range svcOps {
			if !covered[op.ID] {
				pending = append(pending, op)
			}
		}

		if len(pending) == 0 {
			continue
		}

		candidates, leftover := inferCandidates(svc, pending)
		unmapped = append(unmapped, leftover...)

		for _, c := range candidates {
			paths, err := writeCandidate(root, c)
			if err != nil {
				fmt.Fprintln(os.Stderr, "specgen:", err)
				return 1
			}

			written = append(written, paths.written...)
			skipped = append(skipped, paths.skipped...)
			specPatch[svc.Tag] = append(specPatch[svc.Tag], c)

			if c.Kind == kindResource {
				registerRes = append(registerRes, c)
			} else {
				registerDS = append(registerDS, c)
			}
		}
	}

	for _, line := range written {
		fmt.Println("wrote  ", line)
	}

	for _, line := range skipped {
		fmt.Println("exists ", line)
	}

	printFollowUps(specPatch, registerRes, registerDS, unmapped)

	if len(unmapped) > 0 {
		return 1
	}

	return 0
}

type scaffoldPaths struct {
	written []string
	skipped []string
}

// writeCandidate renders every file that belongs to a candidate in the
// repository layout: internal/service/<package>/<resource>_{resource,data_source}.go
// plus the examples/resources/<type_name>/{resource.tf,import.sh} pair for a resource.
func writeCandidate(root string, c Candidate) (scaffoldPaths, error) {
	data := scaffoldData{
		Package:    c.Package,
		TypeName:   c.Name,
		Kind:       c.Kind,
		Resource:   c.Resource,
		GoType:     goTypeName(c.Resource),
		GoExported: goExportedName(c.Resource),
		Title:      titleName(c.Resource),
		SDKService: c.SDKService,
		Show:       c.SDKMethods[actionShow],
		Index:      c.SDKMethods[actionIndex],
		Store:      c.SDKMethods[actionStore],
		Update:     c.SDKMethods[actionUpdate],
		Destroy:    c.SDKMethods[actionDestroy],
	}

	data.Read = data.Show
	if data.Read == "" {
		data.Read = data.Index
	}

	var paths scaffoldPaths

	suffix := "_resource.go"
	tmpl := resourceTemplate

	if c.Kind == kindDataSource {
		suffix = "_data_source.go"
		tmpl = dataSourceTemplate
	}

	servicePath := filepath.Join(root, "internal", "service", c.Package, c.Resource+suffix)
	if err := renderFile(servicePath, tmpl, data, &paths); err != nil {
		return paths, err
	}

	if c.Kind == kindResource {
		examplePath := filepath.Join(root, "examples", "resources", c.Name, "resource.tf")
		if err := renderFile(examplePath, exampleTemplate, data, &paths); err != nil {
			return paths, err
		}

		importPath := filepath.Join(root, "examples", "resources", c.Name, "import.sh")
		if err := renderFile(importPath, importTemplate, data, &paths); err != nil {
			return paths, err
		}
	} else {
		examplePath := filepath.Join(root, "examples", "data-sources", c.Name, "data-source.tf")
		if err := renderFile(examplePath, exampleTemplate, data, &paths); err != nil {
			return paths, err
		}
	}

	return paths, nil
}

// renderFile writes a template to disk, creating parent directories but never
// overwriting an existing file.
func renderFile(
	path string,
	tmpl *template.Template,
	data scaffoldData,
	paths *scaffoldPaths,
) error {
	if _, err := os.Stat(path); err == nil {
		paths.skipped = append(paths.skipped, path)
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("render %s: %w", path, err)
	}

	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	paths.written = append(paths.written, path)

	return nil
}

// printFollowUps prints the manual steps a human must take after scaffolding:
// append to provider_spec.yaml, register in provider.go, and address any
// operation whose shape did not fit a CRUD mapping.
func printFollowUps(
	specPatch map[string][]Candidate,
	resources, dataSources []Candidate,
	unmapped []Operation,
) {
	if len(specPatch) > 0 {
		fmt.Println("\n# Append to provider_spec.yaml under the matching service:")

		tags := make([]string, 0, len(specPatch))
		for tag := range specPatch {
			tags = append(tags, tag)
		}

		sort.Strings(tags)

		for _, tag := range tags {
			fmt.Printf("# tag: %q\n", tag)

			for _, c := range specPatch[tag] {
				fmt.Printf("  - name: %s\n    kind: %s\n    operations: [%s]\n",
					c.Name, c.Kind, strings.Join(c.Operations, ", "))
			}
		}
	}

	if len(resources) > 0 || len(dataSources) > 0 {
		fmt.Println("\n# Register in internal/provider/provider.go:")

		for _, c := range resources {
			fmt.Printf("    %s.%sResource,\n", c.Package, goExportedName(c.Resource))
		}

		for _, c := range dataSources {
			fmt.Printf("    %s.%sDataSource,\n", c.Package, goExportedName(c.Resource))
		}
	}

	if len(unmapped) > 0 {
		fmt.Println("\n# Operations that did not fit a CRUD shape; model by hand:")

		for _, op := range unmapped {
			fmt.Printf("# %s [%s %s]\n", op.ID, op.Method, op.Path)
		}
	}
}

// goModVersion returns the version of a module as pinned in the current go.mod.
func goModVersion(module string) (string, error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Version}}", module).Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

// runList outputs every operation grouped by tag for discovery.
func runList(ops []Operation) {
	byTag := operationsByTag(ops)

	tags := make([]string, 0, len(byTag))
	for tag := range byTag {
		tags = append(tags, tag)
	}

	sort.Strings(tags)

	for _, tag := range tags {
		fmt.Printf("### %s (%d operations)\n", tag, len(byTag[tag]))

		for _, op := range byTag[tag] {
			fmt.Printf("   %-50s [%s] %s\n", op.ID, op.Method, op.Path)
		}

		fmt.Println()
	}
}
