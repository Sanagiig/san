package san

import "strings"

type node struct {
	pattern  string
	part     string
	isWild   bool
	children []*node
}

func (n *node) insertPattern(pattern string) {
	parts := strings.Split(pattern, "/")
	children := n.children

	for _, part := range parts {
		for _, child := range children {
			if child.part == part {
				children = child.children
				break
			}
		}
	}
}

func (n *node) insertParts(parts []string) *node {
	children := n.children

	return n.matchChild(parts, 0)
}

func (n *node) search(path string) *node {
	parts := strings.Split(path, "/")

}

func searchChild(nodes []*node, parts []string, idx int) *node {
	matchedChildren := []*node{}

	for _, n := range nodes {
		if n.part == parts[idx] || n.isWild {
			return n
		}
	}
	return nil
}
