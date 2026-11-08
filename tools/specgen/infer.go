package main

import (
	"sort"
	"strings"
	"unicode"
)

// Candidate is a Terraform type inferred from a group of uncovered SDK operations.
type Candidate struct {
	Tag        string
	Package    string
	Name       string // vergecloud_waf_rule
	Kind       string // resource | data-source
	Resource   string // waf_rule
	Operations []string
	SDKService string // WAFAPI
	SDKMethods map[string]string
}

// CRUD action suffixes used by the VergeCloud API operationId convention
// (`<noun>.<action>`, Laravel style).
const (
	actionIndex   = "index"
	actionShow    = "show"
	actionStore   = "store"
	actionUpdate  = "update"
	actionDestroy = "destroy"
)

// splitOperationID splits `waf.rules.store` into noun `waf.rules` and action `store`.
func splitOperationID(id string) (noun, action string) {
	idx := strings.LastIndex(id, ".")
	if idx < 0 {
		return id, ""
	}

	return id[:idx], id[idx+1:]
}

// isCRUDAction reports whether the action participates in Terraform lifecycle mapping.
func isCRUDAction(action string) bool {
	switch action {
	case actionIndex, actionShow, actionStore, actionUpdate, actionDestroy:
		return true
	default:
		return false
	}
}

// inferCandidates groups uncovered operations by noun and derives Terraform types.
//
// The mapping follows directly from the action set present on the noun:
//
//	store+show+update+destroy -> managed resource + singular data source
//	show/index+update         -> singleton settings resource + data source
//	index or show only        -> data source
//	anything else             -> reported as unmapped, never silently dropped
func inferCandidates(svc *Service, ops []Operation) (candidates []Candidate, unmapped []Operation) {
	byNoun := make(map[string][]Operation)
	nouns := make([]string, 0)

	for _, op := range ops {
		noun, action := splitOperationID(op.ID)
		if !isCRUDAction(action) {
			unmapped = append(unmapped, op)
			continue
		}

		if _, seen := byNoun[noun]; !seen {
			nouns = append(nouns, noun)
		}

		byNoun[noun] = append(byNoun[noun], op)
	}

	sort.Strings(nouns)

	for _, noun := range nouns {
		group := byNoun[noun]
		actions := make(map[string]Operation, len(group))

		for _, op := range group {
			_, action := splitOperationID(op.ID)
			actions[action] = op
		}

		base := resourceBaseName(noun)
		sdkService := sdkServiceName(svc.Tag)

		_, hasStore := actions[actionStore]
		_, hasDestroy := actions[actionDestroy]
		_, hasUpdate := actions[actionUpdate]
		showOp, hasShow := actions[actionShow]
		indexOp, hasIndex := actions[actionIndex]

		switch {
		case hasStore && hasDestroy:
			candidates = append(candidates, Candidate{
				Tag: svc.Tag, Package: svc.Package,
				Name: "vergecloud_" + singular(base), Kind: kindResource,
				Resource: singular(base),
				Operations: operationIDs(
					group,
					actionStore,
					actionShow,
					actionUpdate,
					actionDestroy,
				),
				SDKService: sdkService,
				SDKMethods: sdkMethods(actions),
			})

			if hasShow {
				candidates = append(candidates, Candidate{
					Tag: svc.Tag, Package: svc.Package,
					Name: "vergecloud_" + singular(base), Kind: kindDataSource,
					Resource:   singular(base),
					Operations: []string{showOp.ID},
					SDKService: sdkService,
					SDKMethods: sdkMethods(actions),
				})
			}

			if hasIndex {
				candidates = append(candidates, Candidate{
					Tag: svc.Tag, Package: svc.Package,
					Name: "vergecloud_" + plural(base), Kind: kindDataSource,
					Resource:   plural(base),
					Operations: []string{indexOp.ID},
					SDKService: sdkService,
					SDKMethods: sdkMethods(actions),
				})
			}

		case hasUpdate && (hasShow || hasIndex):
			// Singleton settings: no create/delete, read is show or index.
			readOp := showOp
			if !hasShow {
				readOp = indexOp
			}

			candidates = append(candidates,
				Candidate{
					Tag: svc.Tag, Package: svc.Package,
					Name: "vergecloud_" + base, Kind: kindResource,
					Resource:   base,
					Operations: []string{readOp.ID, actions[actionUpdate].ID},
					SDKService: sdkService,
					SDKMethods: sdkMethods(actions),
				},
				Candidate{
					Tag: svc.Tag, Package: svc.Package,
					Name: "vergecloud_" + base, Kind: kindDataSource,
					Resource:   base,
					Operations: []string{readOp.ID},
					SDKService: sdkService,
					SDKMethods: sdkMethods(actions),
				})

		case hasIndex:
			candidates = append(candidates, Candidate{
				Tag: svc.Tag, Package: svc.Package,
				Name: "vergecloud_" + plural(base), Kind: kindDataSource,
				Resource:   plural(base),
				Operations: []string{indexOp.ID},
				SDKService: sdkService,
				SDKMethods: sdkMethods(actions),
			})

		case hasShow:
			candidates = append(candidates, Candidate{
				Tag: svc.Tag, Package: svc.Package,
				Name: "vergecloud_" + singular(base), Kind: kindDataSource,
				Resource:   singular(base),
				Operations: []string{showOp.ID},
				SDKService: sdkService,
				SDKMethods: sdkMethods(actions),
			})

		default:
			unmapped = append(unmapped, group...)
		}
	}

	return candidates, unmapped
}

// operationIDs returns the IDs of the requested actions, in the order given.
func operationIDs(group []Operation, actions ...string) []string {
	index := make(map[string]string, len(group))
	for _, op := range group {
		_, action := splitOperationID(op.ID)
		index[action] = op.ID
	}

	ids := make([]string, 0, len(actions))

	for _, action := range actions {
		if id, ok := index[action]; ok {
			ids = append(ids, id)
		}
	}

	return ids
}

// sdkMethods maps CRUD actions to the generated SDK method names.
func sdkMethods(actions map[string]Operation) map[string]string {
	methods := make(map[string]string, len(actions))
	for action, op := range actions {
		methods[action] = sdkMethodName(op.ID)
	}

	return methods
}

// sdkMethodName converts `waf.rules.store` to the generated `WafRulesStore`.
func sdkMethodName(operationID string) string {
	var b strings.Builder

	for _, part := range strings.FieldsFunc(operationID, func(r rune) bool {
		return r == '.' || r == '-' || r == '_'
	}) {
		b.WriteString(upperFirst(part))
	}

	return b.String()
}

// sdkServiceName converts an OpenAPI tag to the generated `<Name>API` field on the client.
func sdkServiceName(tag string) string {
	switch tag {
	case "WAF":
		return "WAFAPI"
	case "DDoS":
		return "DDoSAPI"
	case "SSL/TLS":
		return "SSLTLSAPI"
	case "DNS Management":
		return "DNSManagementAPI"
	case "Organization-level Firewall":
		return "OrganizationLevelFirewallAPI"
	}

	var b strings.Builder

	for _, part := range strings.FieldsFunc(tag, func(r rune) bool {
		return r == ' ' || r == '-' || r == '/'
	}) {
		b.WriteString(upperFirst(part))
	}

	b.WriteString("API")

	return b.String()
}

// resourceBaseName converts an operation noun to a Terraform name fragment,
// dropping the API-only prefixes that carry no meaning in Terraform.
func resourceBaseName(noun string) string {
	parts := strings.FieldsFunc(noun, func(r rune) bool {
		return r == '.' || r == '-'
	})

	cleaned := make([]string, 0, len(parts))

	for i, part := range parts {
		// `global` and `account` are API scoping prefixes, not part of the type name.
		if i == 0 && (part == "global" || part == "account") {
			continue
		}

		cleaned = append(cleaned, strings.ToLower(part))
	}

	return strings.Join(cleaned, "_")
}

// singular trims a trailing plural `s` from the last word of a name.
func singular(name string) string {
	idx := strings.LastIndex(name, "_")
	last := name[idx+1:]

	switch {
	case strings.HasSuffix(last, "ies"):
		last = strings.TrimSuffix(last, "ies") + "y"
	case strings.HasSuffix(last, "sses"), strings.HasSuffix(last, "ches"):
		last = strings.TrimSuffix(last, "es")
	case strings.HasSuffix(last, "s") && !strings.HasSuffix(last, "ss"):
		last = strings.TrimSuffix(last, "s")
	}

	return name[:idx+1] + last
}

// plural appends a plural suffix to the last word of a name.
func plural(name string) string {
	idx := strings.LastIndex(name, "_")
	last := name[idx+1:]

	switch {
	case strings.HasSuffix(last, "y"):
		last = strings.TrimSuffix(last, "y") + "ies"
	case strings.HasSuffix(last, "s"), strings.HasSuffix(last, "ch"):
		last += "es"
	default:
		last += "s"
	}

	return name[:idx+1] + last
}

// upperFirst upper-cases the first rune and lower-cases nothing else.
func upperFirst(s string) string {
	if s == "" {
		return s
	}

	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}

// goTypeName converts `waf_rule` to `wafRule` for unexported Go identifiers.
func goTypeName(resource string) string {
	parts := strings.Split(resource, "_")
	for i := 1; i < len(parts); i++ {
		parts[i] = upperFirst(parts[i])
	}

	return strings.Join(parts, "")
}

// goExportedName converts `waf_rule` to `WafRule` for exported Go identifiers.
func goExportedName(resource string) string {
	parts := strings.Split(resource, "_")
	for i := range parts {
		parts[i] = upperFirst(parts[i])
	}

	return strings.Join(parts, "")
}

// titleName converts `waf_rule` to `Waf rule` for documentation strings.
func titleName(resource string) string {
	return upperFirst(strings.ReplaceAll(resource, "_", " "))
}
