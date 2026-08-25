package graph

import "strings"

func CanonicalPath(nodes []string) string { return strings.Join(nodes, "->") }
func ContainsNode(path []string, node string) bool {
	for _, n := range path {
		if n == node {
			return true
		}
	}
	return false
}
