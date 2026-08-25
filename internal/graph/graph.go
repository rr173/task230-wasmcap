package graph

import (
	"sort"

	"task230-wasmcap/internal/parser"
)

type Node struct {
	Name       string
	Capability string
	Import     bool
}

type Graph struct {
	Nodes   map[string]Node
	Edges   map[string][]string
	Entries []string
}

type Path struct {
	Capability string   `json:"capability"`
	Nodes      []string `json:"nodes"`
}

func Build(spec parser.ModuleSpec) Graph {
	g := Graph{Nodes: map[string]Node{}, Edges: map[string][]string{}}
	for _, fn := range spec.Functions {
		g.Nodes[fn.Name] = Node{Name: fn.Name}
		if fn.Entry || fn.Exported {
			g.Entries = append(g.Entries, fn.Name)
		}
	}
	for _, in := range spec.Imports {
		// Imports are keyed by their fully-qualified "namespace.name" so that
		// two namespaces exposing the same function name remain distinct nodes,
		// each retaining its own capability. Aliasing the bare name would
		// collapse both imports onto a single node and lose one capability.
		name := in.Namespace + "." + in.Name
		g.Nodes[name] = Node{Name: name, Capability: in.Capability, Import: true}
	}
	for _, edge := range spec.Edges {
		if edge.Kind == "indirect" {
			for _, target := range edge.Targets {
				g.Edges[edge.From] = append(g.Edges[edge.From], target)
			}
			continue
		}
		g.Edges[edge.From] = append(g.Edges[edge.From], edge.To)
	}
	for key := range g.Edges {
		sort.Strings(g.Edges[key])
	}
	sort.Strings(g.Entries)
	return g
}

func (g Graph) Reachable() map[string][]string {
	paths := map[string][]string{}
	queue := make([]string, 0, len(g.Entries))
	for _, entry := range g.Entries {
		if _, ok := paths[entry]; ok {
			continue
		}
		paths[entry] = []string{entry}
		queue = append(queue, entry)
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range g.Edges[cur] {
			if ContainsNode(paths[cur], next) {
				continue
			}
			if _, seen := paths[next]; seen {
				continue
			}
			parent := append([]string(nil), paths[cur]...)
			parent = append(parent, next)
			paths[next] = parent
			queue = append(queue, next)
		}
	}
	return paths
}

func (g Graph) CapabilityPaths() []Path {
	reachable := g.Reachable()
	out := make([]Path, 0)
	for node, path := range reachable {
		if item, ok := g.Nodes[node]; ok && item.Import && item.Capability != "" {
			out = append(out, Path{Capability: item.Capability, Nodes: path})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Capability != out[j].Capability {
			return out[i].Capability < out[j].Capability
		}
		return CanonicalPath(out[i].Nodes) < CanonicalPath(out[j].Nodes)
	})
	return out
}

func Capabilities(paths []Path) []string {
	seen := map[string]bool{}
	for _, p := range paths {
		seen[p.Capability] = true
	}
	out := make([]string, 0, len(seen))
	for cap := range seen {
		out = append(out, cap)
	}
	sort.Strings(out)
	return out
}
