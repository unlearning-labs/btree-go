package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

func main() {
	ours, textbook := btree.New(5), btree.NewCLRS(3)
	fmt.Printf("bottom-up, order 5: %d to %d keys a tray\n",
		ours.MinKeys, ours.MaxKeys)
	fmt.Printf("textbook,  t = 3:   %d to %d keys a tray\n",
		textbook.MinKeys, textbook.MaxKeys)
}
