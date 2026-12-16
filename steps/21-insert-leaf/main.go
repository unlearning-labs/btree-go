package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

func main() {
	tree := btree.New(5)
	for _, key := range first15 {
		tree.Insert(key)
		fmt.Printf("insert %2d: %v\n", key, tree.Root)
	}
	fmt.Printf("one tray, %d keys (the most is %d)\n",
		len(tree.Root.Keys), tree.MaxKeys)
}
