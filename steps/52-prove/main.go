package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	total := 0
	for _, order := range []int{3, 4, 5, 6, 7} {
		done, err := btree.Prove(func() btree.Tree {
			return btree.New(order)
		}, 20, 600)
		if err != nil {
			panic(err)
		}
		total += done
		fmt.Printf("bottom-up, order %d: %d steps, every rule held\n",
			order, done)
	}
	for _, t := range []int{2, 3, 4} {
		done, err := btree.Prove(func() btree.Tree {
			return btree.NewCLRS(t)
		}, 20, 600)
		if err != nil {
			panic(err)
		}
		total += done
		fmt.Printf("textbook,  t = %d: %d steps, every rule held\n",
			t, done)
	}
	fmt.Println("total:", total, "random steps")
}
