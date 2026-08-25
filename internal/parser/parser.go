package parser

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"task230-wasmcap/internal/model"
)

// ModuleSpec is the portable descriptor accepted by the service. It models the
// semantically relevant portions of a WASM module without requiring a native
// WebAssembly runtime in the evaluator.
type ModuleSpec struct {
	Imports      []ImportSpec   `json:"imports"`
	Functions    []FunctionSpec `json:"functions"`
	Edges        []EdgeSpec     `json:"edges"`
	Capabilities []string       `json:"capabilities,omitempty"`
}

type ImportSpec struct {
	Namespace  string `json:"namespace"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Capability string `json:"capability"`
}

type FunctionSpec struct {
	Name     string `json:"name"`
	Exported bool   `json:"exported"`
	Entry    bool   `json:"entry"`
}

type EdgeSpec struct {
	From    string   `json:"from"`
	To      string   `json:"to"`
	Kind    string   `json:"kind"`
	Site    string   `json:"site"`
	Targets []string `json:"targets,omitempty"`
}

type Parsed struct {
	Spec   ModuleSpec
	Digest string
}

func Parse(source string) (Parsed, error) {
	if strings.TrimSpace(source) == "" {
		return Parsed{}, model.ErrInvalid
	}
	var spec ModuleSpec
	if err := json.Unmarshal([]byte(source), &spec); err != nil {
		return Parsed{}, fmt.Errorf("parse module descriptor: %w", err)
	}
	if err := Validate(spec); err != nil {
		return Parsed{}, err
	}
	canonical, err := json.Marshal(spec)
	if err != nil {
		return Parsed{}, err
	}
	sum := sha256.Sum256(canonical)
	spec.Capabilities = StableCapabilities(spec)
	return Parsed{Spec: spec, Digest: hex.EncodeToString(sum[:])}, nil
}

func Validate(spec ModuleSpec) error {
	if len(spec.Functions) == 0 {
		return fmt.Errorf("%w: no functions", model.ErrInvalid)
	}
	functions := map[string]bool{}
	entries := 0
	for _, fn := range spec.Functions {
		if fn.Name == "" || functions[fn.Name] {
			return fmt.Errorf("%w: duplicate or empty function", model.ErrInvalid)
		}
		functions[fn.Name] = true
		if fn.Entry || fn.Exported {
			entries++
		}
	}
	if entries == 0 {
		return model.ErrEmptyEntry
	}
	imports := map[string]bool{}
	for _, in := range spec.Imports {
		key := in.Namespace + "." + in.Name
		if in.Namespace == "" || in.Name == "" || imports[key] || in.Capability == "" {
			return fmt.Errorf("%w: invalid import %s", model.ErrInvalid, key)
		}
		imports[key] = true
	}
	edges := map[string]bool{}
	for _, edge := range spec.Edges {
		if !functions[edge.From] || edge.To == "" {
			return fmt.Errorf("%w: edge from %s", model.ErrUnknownTarget, edge.From)
		}
		if edge.Kind == "" {
			edge.Kind = "direct"
		}
		key := edge.From + "->" + edge.To + "@" + edge.Site
		if edges[key] {
			return fmt.Errorf("%w: duplicate edge %s", model.ErrInvalid, key)
		}
		edges[key] = true
		if edge.Kind == "indirect" && len(edge.Targets) == 0 {
			return fmt.Errorf("%w: indirect edge %s has no targets", model.ErrInvalid, key)
		}
		for _, target := range edge.Targets {
			if !functions[target] && !isImportName(target, spec.Imports) {
				return fmt.Errorf("%w: indirect target %s", model.ErrUnknownTarget, target)
			}
		}
	}
	return nil
}

func isImportName(name string, imports []ImportSpec) bool {
	for _, in := range imports {
		if in.Namespace+"."+in.Name == name || in.Name == name {
			return true
		}
	}
	return false
}

func StableCapabilities(spec ModuleSpec) []string {
	seen := map[string]bool{}
	for _, cap := range spec.Capabilities {
		if cap != "" {
			seen[cap] = true
		}
	}
	for _, in := range spec.Imports {
		if in.Capability != "" {
			seen[in.Capability] = true
		}
	}
	out := make([]string, 0, len(seen))
	for cap := range seen {
		out = append(out, cap)
	}
	sort.Strings(out)
	return out
}
