package btree

import "slices"

// A BTree of order m: trays of sorted keys, all leaves on one floor.
type BTree struct {
	MaxKeys int
	MinKeys int
	Root    *Node
}

// New returns an empty B-tree of the given order (at least 3).
func New(order int) *BTree {
	if order < 3 {
		panic("btree: order must be at least 3")
	}
	return &BTree{
		MaxKeys: order - 1,       // order 5: 4 keys
		MinKeys: (order+1)/2 - 1, // order 5: 2 keys
		Root:    &Node{},
	}
}

// ---- search -------------------------------------------------

// Search reports whether key is in the tree.
func (t *BTree) Search(key int) bool {
	n := t.Root
	for {
		i, found := slices.BinarySearch(n.Keys, key)
		if found {
			return true
		}
		if n.IsLeaf() {
			return false
		}
		n = n.Children[i] // go through door i
	}
}

// ---- insert -------------------------------------------------

// Insert adds key to the tree (a key already there is ignored).
func (t *BTree) Insert(key int) {
	t.insert(t.Root, key)
}

func (t *BTree) insert(n *Node, key int) {
	i, found := slices.BinarySearch(n.Keys, key)
	if found {
		return // no duplicates
	}
	if n.IsLeaf() {
		n.Keys = slices.Insert(n.Keys, i, key)
	}
}
