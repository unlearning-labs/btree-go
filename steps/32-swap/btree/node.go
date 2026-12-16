// Package btree builds a B-tree from scratch, two ways: fixed from
// the bottom up, and the textbook (CLRS) way, fixed on the way down.
package btree

import (
	"fmt"
	"strings"
)

// A Node is a tray of sorted keys and the doors below it.
type Node struct {
	Keys     []int
	Children []*Node
}

// IsLeaf reports whether the node has no doors below it.
func (n *Node) IsLeaf() bool {
	return len(n.Children) == 0
}

// String draws the tree as text: [15 30]{[5 10] [20 25] [35 40]}.
func (n *Node) String() string {
	own := fmt.Sprint(n.Keys)
	if n.IsLeaf() {
		return own
	}
	kids := make([]string, len(n.Children))
	for j, c := range n.Children {
		kids[j] = c.String()
	}
	return own + "{" + strings.Join(kids, " ") + "}"
}

// maxKey is the biggest key under n: keep taking the last door.
func maxKey(n *Node) int {
	for !n.IsLeaf() {
		n = n.Children[len(n.Children)-1]
	}
	return n.Keys[len(n.Keys)-1]
}
