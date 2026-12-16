package main

import "fmt"

// splitChild is not exported, so this step runs its test:
//
//	go test -v -run TestSplitChild ./btree
func main() {
	fmt.Println("run: go test -v -run TestSplitChild ./btree")
}
