// Chapter 2: why wide trays. A million keys, shuffled, into a plain
// binary tree (built perfectly balanced, its best case) and into
// B-trees with narrow and wide trays. Floors = trays a search walks
// through = trips to the disk, one page per tray.
package main

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/unlearning-labs/btree-go/btree"
)

const N = 1_000_000

// commas writes 1000000 as 1,000,000.
func commas(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// balancedBST inserts the middle key first, then the middles of
// each half: the best shape a plain tree can have.
func balancedBST() *btree.BST {
	var tree btree.BST
	todo := [][2]int{{1, N}}
	for len(todo) > 0 {
		lo, hi := todo[0][0], todo[0][1]
		todo = todo[1:]
		if lo > hi {
			continue
		}
		mid := (lo + hi) / 2
		tree.Insert(mid)
		todo = append(todo, [2]int{lo, mid - 1}, [2]int{mid + 1, hi})
	}
	return &tree
}

// traysVisited is the same walk as Search, counting trays opened.
func traysVisited(tree *btree.BTree, key int) int {
	n, trips := tree.Root, 0
	for {
		trips++
		i, found := slices.BinarySearch(n.Keys, key)
		if found || n.IsLeaf() {
			return trips
		}
		n = n.Children[i]
	}
}

func main() {
	shuffled := rand.New(rand.NewPCG(42, 0)).Perm(N)
	fmt.Printf("%s keys, shuffled (seed 42)\n", commas(N))
	fmt.Printf("plain tree, best shape: %3d floors\n",
		balancedBST().Height())
	for _, order := range []int{5, 100} {
		tree := btree.New(order)
		for _, k := range shuffled {
			tree.Insert(k + 1)
		}
		floors, err := tree.Check()
		if err != nil {
			panic(err)
		}
		worst := 0
		for _, k := range shuffled[:1000] {
			worst = max(worst, traysVisited(tree, k+1))
		}
		if worst != floors { // one tray per floor, at most
			panic("a search opened more trays than floors")
		}
		fmt.Printf("B-tree, %2d keys a tray: %3d floors\n",
			tree.MaxKeys, floors)
	}
	// how many keys fit: a full tree of order m has m doors per
	// tray, so each floor down holds m times as many trays
	fmt.Println("most keys a full tree holds:")
	for _, order := range []int{5, 100} {
		trays, total := 1, 0
		for floors := 1; floors <= 4; floors++ {
			total += trays * (order - 1)
			floor, s := "floors", "s"
			if floors == 1 {
				floor = "floor"
			}
			if trays == 1 {
				s = ""
			}
			fmt.Printf("  order %d, %d %s: %s keys "+
				"(%s tray%s on the bottom floor)\n",
				order, floors, floor, commas(total), commas(trays), s)
			trays *= order
		}
	}
}
