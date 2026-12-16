package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

func floors(n *btree.Node) int {
	if n.IsLeaf() {
		return 1
	}
	return 1 + floors(n.Children[0])
}

func main() {
	tree := btree.New(5)
	for _, key := range first15 {
		tree.Insert(key)
	}
	fmt.Println("start:     ", tree.Root)
	for _, key := range []int{70, 5, 15, 40, 30} {
		tree.Delete(key)
		fmt.Printf("delete %2d: %v\n", key, tree.Root)
	}

	tree = btree.New(5)
	for key := 1; key <= 20; key++ {
		tree.Insert(key)
	}
	for _, key := range []int{20, 19, 18, 17} {
		tree.Delete(key)
	}
	fmt.Printf("after 20 19 18 17: %v (%d floors)\n", tree.Root,
		floors(tree.Root))

	tree = btree.New(5) // a fresh 1 to 20 tree
	for key := 1; key <= 20; key++ {
		tree.Insert(key)
	}
	for _, key := range []int{6, 2, 9, 16} {
		tree.Delete(key)
		fmt.Printf("delete %2d: %v (%d floors)\n", key, tree.Root,
			floors(tree.Root))
	}
}
