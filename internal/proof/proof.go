package proof

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/policy"
)

type Document struct {
	ModuleDigest  string             `json:"module_digest"`
	PolicyVersion int                `json:"policy_version"`
	Reachable     []string           `json:"reachable"`
	Capabilities  []string           `json:"capabilities"`
	Violations    []policy.Violation `json:"violations"`
	Paths         []graph.Path       `json:"paths"`
}

func Build(moduleDigest string, policyVersion int, reachable []string, paths []graph.Path, violations []policy.Violation) (string, string, error) {
	sort.Strings(reachable)
	caps := graph.Capabilities(paths)
	doc := Document{ModuleDigest: moduleDigest, PolicyVersion: policyVersion, Reachable: reachable, Capabilities: caps, Violations: violations, Paths: paths}
	data, err := json.Marshal(doc)
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(data)
	return string(data), hex.EncodeToString(sum[:]), nil
}

func Verify(document, expected string) bool {
	sum := sha256.Sum256([]byte(document))
	return hex.EncodeToString(sum[:]) == expected
}
