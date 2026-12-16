package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	var tree btree.BST
	for _, key := range []int{4, 2, 6, 1, 3, 5, 7} {
		tree.Insert(key)
	}
	root := tree.Root
	fmt.Println("root:", root.Key)
	fmt.Println("left:", root.Left.Key, " right:", root.Right.Key)
}
