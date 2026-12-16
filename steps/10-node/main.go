package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	// the tree from the picture, built by hand:
	// a root tray over four leaves
	root := &btree.Node{
		Keys: []int{15, 30, 45},
		Children: []*btree.Node{
			{Keys: []int{5, 10}},
			{Keys: []int{20, 22, 24, 25}},
			{Keys: []int{35, 40}},
			{Keys: []int{50, 60, 70, 80}},
		},
	}
	fmt.Println("root keys:", root.Keys)
	fmt.Println("root doors:", len(root.Children))
	fmt.Println("root is a leaf:", root.IsLeaf())
	fmt.Println("first leaf:", root.Children[0].Keys)
	fmt.Println("first leaf is a leaf:", root.Children[0].IsLeaf())
	fmt.Println("the whole tree:", root)
}
