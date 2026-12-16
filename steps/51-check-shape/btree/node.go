// Package btree builds a B-tree from scratch, two ways: fixed from
// the bottom up, and the textbook (CLRS) way, fixed on the way down.
package btree

import (
	"fmt"
	"slices"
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

// minKey is the smallest key under n: keep taking the first door.
func minKey(n *Node) int {
	for !n.IsLeaf() {
		n = n.Children[0]
	}
	return n.Keys[0]
}

// borrowFromLeft rotates one key from the left sibling,
// through the parent.
func borrowFromLeft(parent *Node, i int) {
	child, left := parent.Children[i], parent.Children[i-1]
	child.Keys = slices.Insert(child.Keys, 0, parent.Keys[i-1])
	last := len(left.Keys) - 1
	parent.Keys[i-1] = left.Keys[last]
	left.Keys = left.Keys[:last]
	if !left.IsLeaf() {
		door := len(left.Children) - 1
		child.Children = slices.Insert(child.Children, 0,
			left.Children[door])
		left.Children = left.Children[:door]
	}
}

// borrowFromRight rotates one key from the right sibling,
// through the parent.
func borrowFromRight(parent *Node, i int) {
	child, right := parent.Children[i], parent.Children[i+1]
	child.Keys = append(child.Keys, parent.Keys[i])
	parent.Keys[i] = right.Keys[0]
	right.Keys = right.Keys[1:]
	if !right.IsLeaf() {
		child.Children = append(child.Children, right.Children[0])
		right.Children = right.Children[1:]
	}
}

// merge joins children i and i+1; the parent key between them
// drops in.
func merge(parent *Node, i int) {
	left, right := parent.Children[i], parent.Children[i+1]
	left.Keys = append(left.Keys, parent.Keys[i])
	left.Keys = append(left.Keys, right.Keys...)
	left.Children = append(left.Children, right.Children...)
	parent.Keys = slices.Delete(parent.Keys, i, i+1)
	parent.Children = slices.Delete(parent.Children, i+1, i+2)
}
