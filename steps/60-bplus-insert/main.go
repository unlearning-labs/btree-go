package main

import (
	"fmt"
	"strings"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

func chain(tree *btree.BPlusTree) string {
	node := tree.Root
	for {
		inner, ok := node.(*btree.Inner)
		if !ok {
			break
		}
		node = inner.Children[0]
	}
	var links []string
	for leaf := node.(*btree.Leaf); leaf != nil; leaf = leaf.Next {
		links = append(links, fmt.Sprint(leaf.Keys))
	}
	return strings.Join(links, " -> ")
}

func main() {
	tree := btree.NewBPlus(5)
	for _, key := range first15[:5] {
		tree.Insert(key, fmt.Sprint("row ", key))
	}
	fmt.Println("after 50:", tree)
	for _, key := range first15[5:] {
		tree.Insert(key, fmt.Sprint("row ", key))
	}
	fmt.Println("after 24:", tree)
	fmt.Println("leaves:  ", chain(tree))
	value, ok := tree.Get(35)
	fmt.Println("get 35:  ", value, ok)
	value, ok = tree.Get(36)
	fmt.Printf("get 36:   %q %v\n", value, ok)
}
