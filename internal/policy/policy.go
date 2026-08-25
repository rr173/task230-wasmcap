package policy

import (
	"sort"
	"task230-wasmcap/internal/graph"
	"task230-wasmcap/internal/model"
)

type Rules struct {
	Allow         []string `json:"allow"`
	Deny          []string `json:"deny"`
	RejectUnknown bool     `json:"reject_unknown"`
}

type Violation struct {
	Capability  string   `json:"capability"`
	Kind        string   `json:"kind"`
	Path        []string `json:"path"`
	Explanation string   `json:"explanation"`
}

func Normalize(r Rules) Rules {
	r.Allow = uniqueSorted(r.Allow)
	r.Deny = uniqueSorted(r.Deny)
	return r
}

func Evaluate(paths []graph.Path, r Rules) []Violation {
	r = Normalize(r)
	violations := make([]Violation, 0)
	for _, path := range paths {
		kind, explanation := Classify(path.Capability, r.Allow, r.Deny, r.RejectUnknown)
		if kind == "" {
			continue
		}
		violations = append(violations, Violation{Capability: path.Capability, Kind: kind, Path: path.Nodes, Explanation: explanation})
	}
	sort.Slice(violations, func(i, j int) bool {
		if violations[i].Capability != violations[j].Capability {
			return violations[i].Capability < violations[j].Capability
		}
		return violations[i].Kind < violations[j].Kind
	})
	return violations
}

func ToModel(r Rules) model.Policy {
	r = Normalize(r)
	return model.Policy{Allow: r.Allow, Deny: r.Deny, RejectUnknown: r.RejectUnknown}
}

func uniqueSorted(values []string) []string {
	seen := map[string]bool{}
	for _, value := range values {
		if value != "" {
			seen[value] = true
		}
	}
	out := make([]string, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
