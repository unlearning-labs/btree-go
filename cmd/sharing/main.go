// Chapter 4: why split uses slices.Clone. Two slices cut from one
// row of memory share it: what one writes, the other can see.
package main

import (
	"fmt"
	"slices"
)

func main() {
	keys := []int{10, 20, 30, 40, 50} // a tray that just overflowed
	left, right := keys[:2], keys[3:] // split WITHOUT Clone
	fmt.Println("memory:", keys, " left:", left, " right:", right)
	left = slices.Insert(left, 2, 25)
	fmt.Println("insert 25 left:", keys, " left:", left, " right:", right)
	left = slices.Insert(left, 0, 5)
	fmt.Println("insert 5 left: ", keys, " left:", left, " right:", right)

	keys = []int{10, 20, 30, 40, 50}
	left, right = keys[:2], slices.Clone(keys[3:]) // WITH Clone
	left = slices.Insert(left, 2, 25)
	left = slices.Insert(left, 0, 5)
	fmt.Println("with Clone:    ", " left:", left, " right:", right)
}
