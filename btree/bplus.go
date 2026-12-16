package btree

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

// A Leaf holds keys and their values, and points to the next leaf.
type Leaf struct {
	Keys   []int
	Values []string
	Next   *Leaf // the leaf to the right
}

// An Inner tray holds signposts (copies of keys) and doors.
type Inner struct {
	Keys     []int
	Children []bpNode
}

// A bpNode is a *Leaf or an *Inner.
type bpNode interface{ isLeaf() bool }

func (*Leaf) isLeaf() bool  { return true }
func (*Inner) isLeaf() bool { return false }

// A BPlusTree keeps every key and its value in a leaf.
//
// Inside trays hold signposts that steer the walk down. Each
// leaf points to the next one, so a range of keys is one walk
// down, then a walk along the bottom.
type BPlusTree struct {
	MaxKeys int
	Root    bpNode
}

// NewBPlus returns an empty B+ tree of the given order.
func NewBPlus(order int) *BPlusTree {
	return &BPlusTree{MaxKeys: order - 1, Root: &Leaf{}}
}

// upper is the door to take: a key equal to a signpost goes right.
func upper(keys []int, key int) int {
	i, found := slices.BinarySearch(keys, key)
	if found {
		i++
	}
	return i
}

func (b *BPlusTree) leaf(key int) *Leaf {
	node := b.Root
	for {
		inner, ok := node.(*Inner)
		if !ok {
			return node.(*Leaf)
		}
		node = inner.Children[upper(inner.Keys, key)]
	}
}

// Get returns the value for key, and whether key was found.
func (b *BPlusTree) Get(key int) (string, bool) {
	leaf := b.leaf(key)
	i, found := slices.BinarySearch(leaf.Keys, key)
	if !found {
		return "", false
	}
	return leaf.Values[i], true
}

// Insert stores value under key (a key already there is updated).
func (b *BPlusTree) Insert(key int, value string) {
	sign, right := b.insert(b.Root, key, value)
	if right != nil { // the root split
		b.Root = &Inner{
			Keys:     []int{sign},
			Children: []bpNode{b.Root, right},
		}
	}
}

func (b *BPlusTree) insert(node bpNode, key int, value string) (
	int, bpNode) {
	if leaf, ok := node.(*Leaf); ok {
		i, found := slices.BinarySearch(leaf.Keys, key)
		if found {
			leaf.Values[i] = value // already there
			return 0, nil
		}
		leaf.Keys = slices.Insert(leaf.Keys, i, key)
		leaf.Values = slices.Insert(leaf.Values, i, value)
		if len(leaf.Keys) <= b.MaxKeys {
			return 0, nil
		}
		mid := len(leaf.Keys) / 2
		right := &Leaf{
			Keys:   slices.Clone(leaf.Keys[mid:]),
			Values: slices.Clone(leaf.Values[mid:]),
			Next:   leaf.Next,
		}
		leaf.Keys, leaf.Values = leaf.Keys[:mid], leaf.Values[:mid]
		leaf.Next = right           // keep the chain
		return right.Keys[0], right // a COPY goes up
	}
	inner := node.(*Inner)
	i := upper(inner.Keys, key)
	sign, right := b.insert(inner.Children[i], key, value)
	if right == nil {
		return 0, nil
	}
	inner.Keys = slices.Insert(inner.Keys, i, sign)
	inner.Children = slices.Insert(inner.Children, i+1, right)
	if len(inner.Keys) <= b.MaxKeys {
		return 0, nil
	}
	mid := len(inner.Keys) / 2
	up := inner.Keys[mid]
	half := &Inner{
		Keys:     slices.Clone(inner.Keys[mid+1:]),
		Children: slices.Clone(inner.Children[mid+1:]),
	}
	inner.Keys = inner.Keys[:mid]
	inner.Children = inner.Children[:mid+1]
	return up, half // the key moves up
}

// ---- range: one walk down, then along the leaves ------------

// Range yields every key from lo to hi, with its value.
func (b *BPlusTree) Range(lo, hi int) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for leaf := b.leaf(lo); leaf != nil; leaf = leaf.Next {
			for j, key := range leaf.Keys {
				if key > hi {
					return
				}
				if key >= lo && !yield(key, leaf.Values[j]) {
					return
				}
			}
		}
	}
}

// String draws the tree as text, like a Node.
func (b *BPlusTree) String() string { return draw(b.Root) }

func draw(node bpNode) string {
	switch n := node.(type) {
	case *Leaf:
		return fmt.Sprint(n.Keys)
	case *Inner:
		kids := make([]string, len(n.Children))
		for j, c := range n.Children {
			kids[j] = draw(c)
		}
		return fmt.Sprint(n.Keys) + "{" + strings.Join(kids, " ") + "}"
	}
	return "?"
}
