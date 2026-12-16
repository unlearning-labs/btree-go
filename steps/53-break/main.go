package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	done, err := btree.Prove(func() btree.Tree {
		return btree.New(5)
	}, 20, 600)
	if err != nil {
		fmt.Println("caught at", err)
		return
	}
	fmt.Println(done, "steps, every rule held")
}
