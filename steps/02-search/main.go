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
	fmt.Println("search 5:", tree.Search(5))
	fmt.Println("search 8:", tree.Search(8))
}
