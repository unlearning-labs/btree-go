package main

import (
	"fmt"
	"slices"
)

func main() {
	keys := []int{15, 30, 45} // the root tray
	for _, key := range []int{22, 15, 5, 50} {
		i, found := slices.BinarySearch(keys, key)
		fmt.Printf("BinarySearch(%v, %d) -> %d %v\n",
			keys, key, i, found)
	}
}
