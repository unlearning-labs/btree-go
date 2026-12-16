package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	tree := btree.New(5)
	for _, key := range []int{10, 20, 30, 40, 50, 25} {
		tree.Insert(key)
		fmt.Printf("insert %2d: %v\n", key, tree.Root)
	}
	fmt.Println("search 25:", tree.Search(25))
}
