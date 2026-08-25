package analysis

import (
	"fmt"
	"sort"
	"strings"
	"task230-wasmcap/internal/graph"
)

// GuardIssue records an invariant failure in the derived graph. These checks
// protect the proof layer from silently certifying a malformed closure when a
// descriptor is edited or a future parser accepts a new edge form.
type GuardIssue struct {
	Code   string   `json:"code"`
	Detail string   `json:"detail"`
	Path   []string `json:"path,omitempty"`
}

func ValidateClosure(g graph.Graph, paths []graph.Path) []GuardIssue {
	issues := []GuardIssue{}
	entries := map[string]bool{}
	for _, entry := range g.Entries {
		entries[entry] = true
	}
	// A capability may be exposed by more than one namespace (e.g. host.log and
	// wasi.log both provide io.write); those are distinct imports that must each
	// be retained. We only flag a duplicate when the SAME reachable import is
	// reached by more than one retained path, so the key is the path's terminal
	// node (the import), not the capability string.
	seenTerminals := map[string]bool{}
	for _, path := range paths {
		if len(path.Nodes) == 0 {
			issues = append(issues, GuardIssue{Code: "empty_path", Detail: "capability path has no nodes"})
			continue
		}
		if !entries[path.Nodes[0]] {
			issues = append(issues, GuardIssue{Code: "orphan_path", Detail: "path does not start at an exported entry", Path: path.Nodes})
		}
		if path.Capability == "" {
			issues = append(issues, GuardIssue{Code: "missing_capability", Detail: "import path has no capability", Path: path.Nodes})
		}
		terminal := path.Nodes[len(path.Nodes)-1]
		if seenTerminals[terminal] {
			issues = append(issues, GuardIssue{Code: "duplicate_capability_path", Detail: "more than one shortest path was retained for a capability", Path: path.Nodes})
		}
		seenTerminals[terminal] = true
		if repeated(path.Nodes) {
			issues = append(issues, GuardIssue{Code: "cycle_in_path", Detail: "a reachable path contains a cycle", Path: path.Nodes})
		}
		for i := 0; i+1 < len(path.Nodes); i++ {
			targets := g.Edges[path.Nodes[i]]
			if !containsNode(targets, path.Nodes[i+1]) {
				issues = append(issues, GuardIssue{Code: "missing_edge", Detail: fmt.Sprintf("%s does not reach %s", path.Nodes[i], path.Nodes[i+1]), Path: path.Nodes})
				break
			}
		}
	}
	return issues
}

func ExplainPaths(paths []graph.Path) []string {
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		out = append(out, fmt.Sprintf("capability %s reachable via %s", path.Capability, strings.Join(path.Nodes, " -> ")))
	}
	sort.Strings(out)
	return out
}
func repeated(nodes []string) bool {
	seen := map[string]bool{}
	for _, node := range nodes {
		if seen[node] {
			return true
		}
		seen[node] = true
	}
	return false
}
func containsNode(nodes []string, target string) bool {
	for _, node := range nodes {
		if node == target {
			return true
		}
	}
	return false
}
