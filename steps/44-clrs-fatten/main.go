package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	tree := btree.NewCLRS(3)
	for key := 1; key <= 20; key++ {
		tree.Insert(key)
	}
	fmt.Println("1 to 20:  ", tree.Root)
	for _, key := range []int{15, 3, 6, 8, 14} {
		tree.Delete(key)
		fmt.Printf("delete %2d: %v\n", key, tree.Root)
	}
}
