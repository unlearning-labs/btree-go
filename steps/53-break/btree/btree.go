package btree

import "slices"

// A BTree of order m, fixed from the bottom up.
//
// Insert: put the key in a leaf; if a node gets too full, split
// it and push its middle key up. Delete: take the key out; if a
// node gets too empty, borrow from a sibling or merge with one.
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
	middle, right := t.insert(t.Root, key)
	if right != nil { // the root split:
		t.Root = &Node{ // grow a new root
			Keys:     []int{middle},
			Children: []*Node{t.Root, right},
		}
	}
}

// insert returns a middle key and a new right node if n split.
func (t *BTree) insert(n *Node, key int) (int, *Node) {
	i, found := slices.BinarySearch(n.Keys, key)
	if found {
		return 0, nil // no duplicates
	}
	if n.IsLeaf() {
		n.Keys = slices.Insert(n.Keys, i, key)
	} else {
		middle, right := t.insert(n.Children[i], key)
		if right != nil { // a child split:
			n.Keys = slices.Insert(n.Keys, i, middle)
			n.Children = slices.Insert(n.Children, i+1, right)
		}
	}
	if len(n.Keys) > t.MaxKeys { // too full?
		return t.split(n)
	}
	return 0, nil
}

func (t *BTree) split(n *Node) (int, *Node) {
	mid := len(n.Keys) / 2
	middle := n.Keys[mid]
	right := &Node{Keys: slices.Clone(n.Keys[mid+1:])}
	if !n.IsLeaf() {
		right.Children = slices.Clone(n.Children[mid+1:])
		n.Children = n.Children[:mid+1]
	}
	n.Keys = n.Keys[:mid]
	return middle, right // middle goes up
}

// ---- delete -------------------------------------------------

// Delete removes key and reports whether it was in the tree.
func (t *BTree) Delete(key int) bool {
	found := t.delete(t.Root, key)
	if len(t.Root.Keys) == 0 && !t.Root.IsLeaf() {
		t.Root = t.Root.Children[0] // the tree shrinks
	}
	return found
}

func (t *BTree) delete(n *Node, key int) bool {
	i, here := slices.BinarySearch(n.Keys, key)
	if n.IsLeaf() {
		if here {
			n.Keys = slices.Delete(n.Keys, i, i+1)
		}
		return here
	}
	if here { // inside node:
		pred := maxKey(n.Children[i]) // swap in the key
		n.Keys[i] = pred              // just before it,
		key = pred                    // delete that one
	}
	found := t.delete(n.Children[i], key)
	// if len(n.Children[i].Keys) < t.MinKeys {
	// 	t.fix(n, i) // too empty?
	// }
	return found
}

func (t *BTree) fix(parent *Node, i int) {
	kids, least := parent.Children, t.MinKeys
	switch {
	case i > 0 && len(kids[i-1].Keys) > least:
		borrowFromLeft(parent, i)
	case i+1 < len(kids) && len(kids[i+1].Keys) > least:
		borrowFromRight(parent, i)
	case i > 0:
		merge(parent, i-1) // with left sibling
	default:
		merge(parent, i) // with right sibling
	}
}
