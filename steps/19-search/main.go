package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	// the tree from chapter 4's worked example, built by hand for now
	tree := btree.New(5)
	tree.Root = &btree.Node{
		Keys: []int{15, 30, 45},
		Children: []*btree.Node{
			{Keys: []int{5, 10}},
			{Keys: []int{20, 22, 24, 25}},
			{Keys: []int{35, 40}},
			{Keys: []int{50, 60, 70, 80}},
		},
	}
	for _, key := range []int{22, 23, 80, 65} {
		fmt.Printf("search %d: %v\n", key, tree.Search(key))
	}
}
