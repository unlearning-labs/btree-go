package main

// The end-of-part-1 exercise: one to ten into an empty order five
// tree, then delete four, five and six. Draw each tree first, then
// run this to check your drawings.

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	tree := btree.New(5)
	for key := 1; key <= 10; key++ {
		tree.Insert(key)
	}
	fmt.Println("insert 1 to 10:", tree.Root)
	for _, key := range []int{4, 5, 6} {
		tree.Delete(key)
		fmt.Printf("delete %d:       %v\n", key, tree.Root)
	}
}
