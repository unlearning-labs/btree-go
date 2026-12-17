package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

// walk visits our B-tree in order, only where [lo, hi] can be.
func walk(n *btree.Node, lo, hi int, trail *[][]int) []int {
	*trail = append(*trail, n.Keys)
	var found []int
	for j := 0; j <= len(n.Keys); j++ {
		left, right := j > 0, j < len(n.Keys)
		if !n.IsLeaf() && (!left || n.Keys[j-1] < hi) &&
			(!right || n.Keys[j] > lo) {
			found = append(found, walk(n.Children[j], lo, hi, trail)...)
			*trail = append(*trail, n.Keys) // back up
		}
		if right && lo <= n.Keys[j] && n.Keys[j] <= hi {
			found = append(found, n.Keys[j])
		}
	}
	return found
}

// bplusWalk counts the trays a B+ range reads: signposts down,
// then leaves along the chain, up to the one with a key past hi.
func bplusWalk(tree *btree.BPlusTree, lo, hi int) (int, int) {
	down, node := 0, tree.Root
	for {
		inner, ok := node.(*btree.Inner)
		if !ok {
			break
		}
		i, found := slices.BinarySearch(inner.Keys, lo)
		if found {
			i++ // equal: go right
		}
		down, node = down+1, inner.Children[i]
	}
	leaves := 0
	for leaf := node.(*btree.Leaf); leaf != nil; leaf = leaf.Next {
		leaves++ // Range reads this leaf
		if leaf.Keys[len(leaf.Keys)-1] > hi {
			break // a key past hi: Range stops in this leaf
		}
	}
	return down, leaves
}

func build(keys []int) (*btree.BPlusTree, *btree.BTree) {
	plus, ours := btree.NewBPlus(5), btree.New(5)
	for _, key := range keys {
		plus.Insert(key, fmt.Sprint("row ", key))
		ours.Insert(key)
	}
	return plus, ours
}

func rangeKeys(tree *btree.BPlusTree, lo, hi int) []int {
	var found []int
	for key := range tree.Range(lo, hi) {
		found = append(found, key)
	}
	return found
}

// spaced writes [20 22 24] as 20 22 24.
func spaced(keys []int) string {
	return strings.Trim(fmt.Sprint(keys), "[]")
}

func main() {
	plus, ours := build(first15)
	down, leaves := bplusWalk(plus, 20, 45)
	fmt.Println("B+ tree, 20 to 45:", spaced(rangeKeys(plus, 20, 45)))
	fmt.Printf("  %d signpost trays down, then %d leaves along the chain\n",
		down, leaves)
	var trail [][]int
	found := walk(ours.Root, 20, 45, &trail)
	fmt.Println("B-tree,  20 to 45:", spaced(found))
	trays := make([]string, len(trail))
	for j, keys := range trail {
		trays[j] = fmt.Sprint(keys)
	}
	fmt.Printf("  %d tray visits: %s\n", len(trail), strings.Join(trays, " "))

	var upTo100 []int
	for key := 1; key <= 100; key++ {
		upTo100 = append(upTo100, key)
	}
	plus, ours = build(upTo100)
	down, leaves = bplusWalk(plus, 20, 60)
	trail = nil
	if !slices.Equal(walk(ours.Root, 20, 60, &trail), rangeKeys(plus, 20, 60)) {
		panic("the two walks found different keys")
	}
	fmt.Printf("1 to 100, 20 to 60: B+ tree %d down + %d leaves,"+
		" B-tree %d tray visits\n", down, leaves, len(trail))
}
