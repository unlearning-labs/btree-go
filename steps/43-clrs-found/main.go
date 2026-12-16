package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

func main() {
	tree := btree.NewCLRS(3)
	for _, key := range first15 {
		tree.Insert(key)
	}
	fmt.Println("start:     ", tree.Root)
	for _, key := range []int{70, 30} {
		tree.Delete(key)
		fmt.Printf("delete %2d: %v\n", key, tree.Root)
	}

	tree = btree.NewCLRS(3)
	for key := 1; key <= 20; key++ {
		tree.Insert(key)
	}
	fmt.Println("1 to 20:   ", tree.Root)
	tree.Delete(9)
	fmt.Println("delete  9: ", tree.Root)
}
