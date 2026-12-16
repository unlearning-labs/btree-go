package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	runs := []struct {
		name string
		keys []int
	}{
		{"shuffled", []int{4, 2, 6, 1, 3, 5, 7}},
		{"in order", []int{1, 2, 3, 4, 5, 6, 7}},
	}
	for _, run := range runs {
		var tree btree.BST
		for _, key := range run.keys {
			tree.Insert(key)
		}
		fmt.Printf("%s: %v -> %d floors\n", run.name, run.keys,
			tree.Height())
	}
}
