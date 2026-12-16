package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

func ch4Tree() *btree.BTree {
	tree := btree.New(5)
	for _, key := range first15 {
		tree.Insert(key)
	}
	return tree
}

func main() {
	floors, _ := ch4Tree().Check()
	fmt.Println("good tree:", floors, "floors")

	tree := ch4Tree()
	leaf := tree.Root.Children[0]
	leaf.Keys = append(leaf.Keys, 99) // 99 in the wrong tray
	if _, err := tree.Check(); err != nil {
		fmt.Println("caught:", err)
	}
}
