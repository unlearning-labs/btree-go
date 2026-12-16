package main

import (
	"fmt"

	"github.com/unlearning-labs/btree-go/btree"
)

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

func same(a, b *btree.Node) string {
	if a.String() == b.String() {
		return "same"
	}
	return "different"
}

func main() {
	ours, textbook := btree.New(5), btree.NewCLRS(3)
	for _, key := range first15 {
		ours.Insert(key)
		textbook.Insert(key)
	}
	fmt.Println("start:    ", ours.Root, same(ours.Root, textbook.Root))
	for _, key := range []int{70, 5, 15, 40, 30} {
		ours.Delete(key)
		textbook.Delete(key)
		fmt.Printf("delete %2d: %s\n", key, same(ours.Root, textbook.Root))
	}
	f1, err1 := ours.Check()
	f2, err2 := textbook.Check()
	if err1 != nil || err2 != nil {
		panic("a rule broke")
	}
	fmt.Println("bottom-up:", ours.Root, "rules ok,", f1, "floors")
	fmt.Println("textbook: ", textbook.Root, "rules ok,", f2, "floors")
}
