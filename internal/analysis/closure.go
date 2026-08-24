package analysis

import (
	"sort"
	"task230-wasmcap/internal/graph"
)

type Closure struct {
	Entries []string     `json:"entries"`
	Nodes   []string     `json:"nodes"`
	Paths   []graph.Path `json:"paths"`
}

func BuildClosure(g graph.Graph) Closure {
	paths := g.Reachable()
	nodes := make([]string, 0, len(paths))
	for node := range paths {
		nodes = append(nodes, node)
	}
	sort.Strings(nodes)
	entries := append([]string(nil), g.Entries...)
	sort.Strings(entries)
	return Closure{Entries: entries, Nodes: nodes, Paths: g.CapabilityPaths()}
}

func (c Closure) HasExternalCapability(capability string) bool {
	for _, p := range c.Paths {
		if p.Capability == capability {
			return true
		}
	}
	return false
}
func (c Closure) PathFor(capability string) []string {
	for _, p := range c.Paths {
		if p.Capability == capability {
			return append([]string(nil), p.Nodes...)
		}
	}
	return nil
}
func (c Closure) Depth() int {
	depth := 0
	for _, p := range c.Paths {
		if len(p.Nodes) > depth {
			depth = len(p.Nodes)
		}
	}
	return depth
}
