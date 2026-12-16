package main

import (
	"fmt"
	"strings"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

// tooEmpty lists trays (not the root) with fewer keys than allowed.
func tooEmpty(tree *btree.BTree, n *btree.Node, top bool) []string {
	var bad []string
	if !top && len(n.Keys) < tree.MinKeys {
		bad = append(bad, n.String())
	}
	for _, c := range n.Children {
		bad = append(bad, tooEmpty(tree, c, false)...)
	}
	return bad
}

func run(tree *btree.BTree, keys ...int) {
	for _, key := range keys {
		found := tree.Delete(key)
		fmt.Printf("delete %2d: %-5v %v\n", key, found, tree.Root)
		if bad := tooEmpty(tree, tree.Root, true); len(bad) > 0 {
			fmt.Println("   too empty:", strings.Join(bad, " "))
		}
	}
}

func build(keys []int) *btree.BTree {
	tree := btree.New(5)
	for _, key := range keys {
		tree.Insert(key)
	}
	return tree
}

func main() {
	tree := build(first15)
	fmt.Println("start:      ", tree.Root)
	run(tree, 70, 5, 15, 40, 30)
	var upTo20 []int
	for key := 1; key <= 20; key++ {
		upTo20 = append(upTo20, key)
	}
	tree = build(upTo20)
	fmt.Println("1 to 20:    ", tree.Root)
	run(tree, 20, 19, 18, 17)
	fmt.Println("root keys:", tree.Root.Keys,
		"children:", len(tree.Root.Children))
}
