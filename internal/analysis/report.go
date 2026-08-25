package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/policy"
)

// Report is the persisted-facing summary of a graph analysis. It deliberately
// contains derived values that help an operator compare policy runs without
// re-reading the complete proof document.
type Report struct {
	ReachableNodes      int    `json:"reachable_nodes"`
	CapabilityCount     int    `json:"capability_count"`
	ViolationCount      int    `json:"violation_count"`
	MaxPathDepth        int    `json:"max_path_depth"`
	ExternalImportCount int    `json:"external_import_count"`
	RiskScore           int    `json:"risk_score"`
	CapabilityDigest    string `json:"capability_digest"`
}

func Summarize(reachable map[string][]string, paths []graph.Path, violations []policy.Violation) Report {
	report := Report{ReachableNodes: len(reachable), CapabilityCount: len(graph.Capabilities(paths)), ViolationCount: len(violations)}
	seen := map[string]bool{}
	for _, path := range paths {
		if len(path.Nodes) > report.MaxPathDepth {
			report.MaxPathDepth = len(path.Nodes)
		}
		if len(path.Nodes) > 0 {
			seen[path.Nodes[len(path.Nodes)-1]] = true
		}
	}
	report.ExternalImportCount = len(seen)
	report.RiskScore = RiskScore(report)
	report.CapabilityDigest = DigestCapabilities(paths)
	return report
}

func RiskScore(r Report) int {
	score := r.ViolationCount*40 + r.ExternalImportCount*5
	if r.MaxPathDepth > 4 {
		score += (r.MaxPathDepth - 4) * 3
	}
	if score > 100 {
		return 100
	}
	return score
}

func DigestCapabilities(paths []graph.Path) string {
	caps := graph.Capabilities(paths)
	sort.Strings(caps)
	b, _ := json.Marshal(caps)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func Encode(r Report) string { b, _ := json.Marshal(r); return string(b) }
