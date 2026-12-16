package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	for _, order := range []int{3, 5, 100} {
		tree := btree.New(order)
		fmt.Printf("order %d: at most %d keys, at least %d"+
			" (not the root)\n", order, tree.MaxKeys, tree.MinKeys)
	}
}
