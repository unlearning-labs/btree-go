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

func caught(tree *btree.BTree) {
	if _, err := tree.Check(); err != nil {
		fmt.Println("caught:", err)
	}
}

func main() {
	floors, _ := ch4Tree().Check()
	fmt.Println("good tree:", floors, "floors")

	tree := ch4Tree()
	leaf := tree.Root.Children[3]
	leaf.Keys = append(leaf.Keys, 85) // a fifth key in a leaf
	caught(tree)

	tree = ch4Tree()
	leaf = tree.Root.Children[0]
	leaf.Keys = leaf.Keys[:1] // a leaf left with one key
	caught(tree)

	tree = ch4Tree() // one leaf a floor lower
	tree.Root.Children[0] = &btree.Node{
		Keys: []int{5, 10},
		Children: []*btree.Node{
			{Keys: []int{1, 2}}, {Keys: []int{6, 7}}, {Keys: []int{11, 12}},
		},
	}
	caught(tree)
}
