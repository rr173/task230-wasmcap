package analysis

import (
	"sort"
	"strings"
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/policy"
)

// Impact groups the external surface reached by a module. Grouping is useful
// for policy reviews because a single denied capability may be part of a
// larger namespace exposure rather than an isolated import.
type Impact struct {
	Namespaces           []string `json:"namespaces"`
	Capabilities         []string `json:"capabilities"`
	Denied               []string `json:"denied"`
	ReachableImportCount int      `json:"reachable_import_count"`
}

func BuildImpact(paths []graph.Path, violations []policy.Violation) Impact {
	result := Impact{}
	namespaceSeen := map[string]bool{}
	capSeen := map[string]bool{}
	deniedSeen := map[string]bool{}
	for _, path := range paths {
		result.ReachableImportCount++
		if capSeen[path.Capability] {
			continue
		}
		capSeen[path.Capability] = true
		result.Capabilities = append(result.Capabilities, path.Capability)
		parts := strings.Split(path.Capability, ".")
		if len(parts) > 0 {
			namespaceSeen[parts[0]] = true
		}
	}
	for _, v := range violations {
		deniedSeen[v.Capability] = true
	}
	for n := range namespaceSeen {
		result.Namespaces = append(result.Namespaces, n)
	}
	for c := range deniedSeen {
		result.Denied = append(result.Denied, c)
	}
	sort.Strings(result.Namespaces)
	sort.Strings(result.Capabilities)
	sort.Strings(result.Denied)
	return result
}
func (i Impact) NamespaceCount() int { return len(i.Namespaces) }
func (i Impact) HasDenied() bool     { return len(i.Denied) > 0 }
func (i Impact) ExposureScore() int {
	score := len(i.Capabilities)*4 + i.NamespaceCount()*7
	if i.HasDenied() {
		score += 35
	}
	if score > 100 {
		return 100
	}
	return score
}

func (i Impact) HasCapability(target string) bool {
	for _, value := range i.Capabilities {
		if value == target {
			return true
		}
	}
	return false
}
func (i Impact) NamespaceList() string { return strings.Join(i.Namespaces, ",") }
func (i Impact) SortedCapabilities() []string {
	values := append([]string(nil), i.Capabilities...)
	sort.Strings(values)
	return values
}
func MergeImpact(left, right Impact) Impact {
	result := Impact{ReachableImportCount: left.ReachableImportCount + right.ReachableImportCount}
	seen := map[string]bool{}
	for _, value := range append(append([]string{}, left.Capabilities...), right.Capabilities...) {
		if !seen[value] {
			seen[value] = true
			result.Capabilities = append(result.Capabilities, value)
		}
	}
	for _, value := range append(append([]string{}, left.Denied...), right.Denied...) {
		if !seen["deny:"+value] {
			seen["deny:"+value] = true
			result.Denied = append(result.Denied, value)
		}
	}
	for _, value := range append(append([]string{}, left.Namespaces...), right.Namespaces...) {
		if !seen["ns:"+value] {
			seen["ns:"+value] = true
			result.Namespaces = append(result.Namespaces, value)
		}
	}
	sort.Strings(result.Capabilities)
	sort.Strings(result.Denied)
	sort.Strings(result.Namespaces)
	return result
}
