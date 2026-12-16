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

// ---- delete: fatten thin children on the way down -------------

// Delete removes key and reports whether it was in the tree.
func (c *CLRS) Delete(key int) bool {
	found := c.delete(c.Root, key)
	if len(c.Root.Keys) == 0 && !c.Root.IsLeaf() {
		c.Root = c.Root.Children[0] // the tree shrinks
	}
	return found
}

func (c *CLRS) delete(n *Node, key int) bool {
	t := c.T
	i, found := slices.BinarySearch(n.Keys, key)
	if found {
		if n.IsLeaf() { // case 1
			n.Keys = slices.Delete(n.Keys, i, i+1)
			return true
		}
		left, right := n.Children[i], n.Children[i+1]
		if len(left.Keys) >= t { // case 2a
			n.Keys[i] = maxKey(left)
			return c.delete(left, n.Keys[i])
		}
		if len(right.Keys) >= t { // case 2b
			n.Keys[i] = minKey(right)
			return c.delete(right, n.Keys[i])
		}
		merge(n, i) // case 2c
		return c.delete(left, key)
	}
	if n.IsLeaf() {
		return false // not in the tree
	}
	if len(n.Children[i].Keys) == t-1 {
		i = c.fatten(n, i) // case 3
	}
	return c.delete(n.Children[i], key)
}

func (c *CLRS) fatten(parent *Node, i int) int {
	kids, t := parent.Children, c.T
	switch {
	case i > 0 && len(kids[i-1].Keys) >= t:
		borrowFromLeft(parent, i) // case 3a
	case i+1 < len(kids) && len(kids[i+1].Keys) >= t:
		borrowFromRight(parent, i) // case 3a
	case i+1 < len(kids):
		merge(parent, i) // case 3b
	default:
		merge(parent, i-1) // case 3b
		i--
	}
	return i
}
