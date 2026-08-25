package analysis

import (
	"sort"
	"task230-wasmcap/internal/model"
)

// PolicyDelta explains what changed between two policy versions. It is useful
// when an analysis flips from violating to verified and keeps the reason in the
// operator-facing summary rather than hiding it in an implementation log.
type PolicyDelta struct {
	AddedAllow     []string `json:"added_allow"`
	RemovedAllow   []string `json:"removed_allow"`
	AddedDeny      []string `json:"added_deny"`
	RemovedDeny    []string `json:"removed_deny"`
	UnknownChanged bool     `json:"unknown_changed"`
}

func ComparePolicies(previous, current model.Policy) PolicyDelta {
	return PolicyDelta{AddedAllow: difference(current.Allow, previous.Allow), RemovedAllow: difference(previous.Allow, current.Allow), AddedDeny: difference(current.Deny, previous.Deny), RemovedDeny: difference(previous.Deny, current.Deny), UnknownChanged: previous.RejectUnknown != current.RejectUnknown}
}
func (d PolicyDelta) ChangeCount() int {
	return len(d.AddedAllow) + len(d.RemovedAllow) + len(d.AddedDeny) + len(d.RemovedDeny) + boolInt(d.UnknownChanged)
}
func difference(left, right []string) []string {
	seen := map[string]bool{}
	for _, v := range right {
		seen[v] = true
	}
	out := []string{}
	for _, v := range left {
		if !seen[v] {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
