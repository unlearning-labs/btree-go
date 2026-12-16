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

// ---- insert: split full nodes on the way down -----------------

// Insert adds key to the tree (a key already there is ignored).
func (c *CLRS) Insert(key int) {
	if c.Search(key) {
		return // no duplicates
	}
	if len(c.Root.Keys) == c.MaxKeys {
		c.Root = &Node{Children: []*Node{c.Root}} // a new root
		c.splitChild(c.Root, 0)
	}
	n := c.Root
	for !n.IsLeaf() {
		i, _ := slices.BinarySearch(n.Keys, key)
		if len(n.Children[i].Keys) == c.MaxKeys {
			c.splitChild(n, i) // full: split first
			if key > n.Keys[i] {
				i++
			}
		}
		n = n.Children[i]
	}
	i, _ := slices.BinarySearch(n.Keys, key)
	n.Keys = slices.Insert(n.Keys, i, key)
}

func (c *CLRS) splitChild(parent *Node, i int) {
	t, full := c.T, parent.Children[i]
	right := &Node{Keys: slices.Clone(full.Keys[t:])}
	if !full.IsLeaf() {
		right.Children = slices.Clone(full.Children[t:])
		full.Children = full.Children[:t]
	}
	parent.Keys = slices.Insert(parent.Keys, i, full.Keys[t-1])
	parent.Children = slices.Insert(parent.Children, i+1, right)
	full.Keys = full.Keys[:t-1] // the middle went up
}
