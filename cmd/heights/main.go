// Floors of a plain tree vs an order-5 B-tree, keys sorted and
// shuffled. Writes ../out/heights.json for chapter 1's picture.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/unlearning-labs/btree-go/btree"
)

type row struct {
	N           int `json:"n"`
	BSTSorted   int `json:"bst_sorted"`
	BTreeSorted int `json:"btree_sorted"`
	BSTRandom   int `json:"bst_random"`
	BTreeRandom int `json:"btree_random"`
}

func floors(keys []int) (int, int) {
	var b btree.BST
	t := btree.New(5)
	for _, k := range keys {
		b.Insert(k)
		t.Insert(k)
	}
	f, err := t.Check()
	if err != nil {
		panic(err)
	}
	return b.Height(), f
}

func main() {
	var rows []row
	for _, n := range []int{7, 20, 100, 1000, 10000} {
		sorted := make([]int, n)
		for i := range sorted {
			sorted[i] = i + 1
		}
		shuffled := rand.New(rand.NewPCG(42, 0)).Perm(n)
		for i := range shuffled {
			shuffled[i]++
		}
		r := row{N: n}
		r.BSTSorted, r.BTreeSorted = floors(sorted)
		r.BSTRandom, r.BTreeRandom = floors(shuffled)
		rows = append(rows, r)
		fmt.Printf("%5d keys: plain %5d sorted, %2d shuffled; "+
			"B-tree %d sorted, %d shuffled\n", n, r.BSTSorted,
			r.BSTRandom, r.BTreeSorted, r.BTreeRandom)
	}
	out, _ := json.MarshalIndent(map[string]any{
		"name": "heights", "seed": 42, "order": 5, "rows": rows,
	}, "", " ")
	if err := os.WriteFile("out/heights.json", out, 0o644); err != nil {
		panic(err)
	}
}
