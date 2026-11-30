package protokit

// lint.go runs validate-on-generate checks: proto shapes that produce valid
// output but usually signal a mistake, surfaced as "lint" diagnostics before
// Prisma ever sees the schema. Severity is governed by the strict spec like any
// other rule (default: warn).

import (
	"maps"
	"slices"
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
)

// lint emits advisory diagnostics for resource messages:
//   - a package whose resource types use more than one host: the schema name
//     comes from the host, so its tables split across schemas (the bug that
//     produced two divergent "calendar" schemas in the evaluation),
//   - a resource type whose host is neither its package nor a declared
//     google.api.default_host (AIP-123 names the type {Service Name}/{Type},
//     the service name being the API's DNS name, so either is accepted), and
//   - a resource with no IDENTIFIER field (AIP-122 expects a `name`).
func lint(p *protogen.Plugin, diags *diagnostics) {
	declared := defaultHosts(p)
	hosts := map[string][]string{} // package -> distinct hosts, in order
	for _, f := range p.Files {
		if !f.Generate {
			continue
		}
		pkg := string(f.Desc.Package())
		for _, msg := range f.Messages {
			res := resourceOf(msg)
			if res == nil {
				continue
			}
			if host := typeHost(res.GetType()); host != "" {
				if !slices.Contains(hosts[pkg], host) {
					hosts[pkg] = append(hosts[pkg], host)
				}
				if host != pkg && !declared[host] {
					diags.warnf("lint", "message %q: resource type host %q is neither package %q "+
						"nor a declared google.api.default_host", msg.Desc.Name(), host, pkg)
				}
			}
			if !hasIdentifier(msg) {
				diags.warnf("lint", "message %q: resource has no IDENTIFIER field (AIP-122 expects `name`)",
					msg.Desc.Name())
			}
		}
	}
	for _, pkg := range slices.Sorted(maps.Keys(hosts)) {
		if hs := hosts[pkg]; len(hs) > 1 {
			diags.warnf("lint", "package %q: resource types use several hosts %q; "+
				"its tables split across one schema per host", pkg, hs)
		}
	}
}

// defaultHosts is every google.api.default_host declared on a service in the
// request, without a port.
func defaultHosts(p *protogen.Plugin) map[string]bool {
	out := map[string]bool{}
	for _, f := range p.Files {
		for _, svc := range f.Services {
			opts := svc.Desc.Options()
			if opts == nil || !proto.HasExtension(opts, annotations.E_DefaultHost) {
				continue
			}
			host, _ := proto.GetExtension(opts, annotations.E_DefaultHost).(string)
			if host, _, _ = strings.Cut(host, ":"); host != "" {
				out[host] = true
			}
		}
	}
	return out
}

// typeHost is the service-host portion of a resource type
// ("bookstore.v1/Book" → "bookstore.v1").
func typeHost(resourceType string) string {
	if i := strings.IndexByte(resourceType, '/'); i >= 0 {
		return resourceType[:i]
	}
	return ""
}

// hasIdentifier reports whether any field carries IDENTIFIER field_behavior.
func hasIdentifier(msg *protogen.Message) bool {
	for _, fld := range msg.Fields {
		for _, b := range fieldBehaviors(fld) {
			if b == annotations.FieldBehavior_IDENTIFIER {
				return true
			}
		}
	}
	return false
}
