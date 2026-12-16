package btree

import "slices"

// CLRS is the textbook B-tree (CLRS chapter 18), fixed on the
// way down.
//
// Minimum degree t: every node but the root holds t-1 to 2t-1
// keys. Insert splits every full node before stepping into it.
// Delete makes every child it steps into hold at least t keys
// first. Both go down the tree once and never come back up.
type CLRS struct {
	T       int
	MaxKeys int
	MinKeys int
	Root    *Node
}

// NewCLRS returns an empty textbook B-tree (t at least 2).
func NewCLRS(t int) *CLRS {
	if t < 2 {
		panic("btree: t must be at least 2")
	}
	return &CLRS{
		T:       t,
		MaxKeys: 2*t - 1, // t = 3: 5 keys
		MinKeys: t - 1,   // t = 3: 2 keys
		Root:    &Node{},
	}
}

// Search reports whether key is in the tree.
func (c *CLRS) Search(key int) bool {
	n := c.Root
	for {
		i, found := slices.BinarySearch(n.Keys, key)
		if found {
			return true
		}
		if n.IsLeaf() {
			return false
		}
		n = n.Children[i]
	}
}
