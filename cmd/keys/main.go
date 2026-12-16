// maxKey and minKey, step by step, on the trees of 1..20 (chapters
// 5 and 6). Prints the trays each walk visits, and checks the
// answer against every key under the starting tray.
package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/unlearning-labs/btree-go/btree"
)

// walk takes the last door (last=true) or the first to a leaf.
func walk(n *btree.Node, last bool) []*btree.Node {
	path := []*btree.Node{n}
	for !n.IsLeaf() {
		if last {
			n = n.Children[len(n.Children)-1]
		} else {
			n = n.Children[0]
		}
		path = append(path, n)
	}
	return path
}

// all lists every key under n.
func all(n *btree.Node) []int {
	out := slices.Clone(n.Keys)
	for _, c := range n.Children {
		out = append(out, all(c)...)
	}
	return out
}

func show(name string, start *btree.Node, last bool) {
	path := walk(start, last)
	leaf, want := path[len(path)-1], slices.Min(all(start))
	answer := leaf.Keys[0]
	if last {
		answer, want = leaf.Keys[len(leaf.Keys)-1], slices.Max(all(start))
	}
	if answer != want {
		panic(name)
	}
	trays := make([]string, len(path))
	for j, n := range path {
		trays[j] = fmt.Sprint(n.Keys)
	}
	fmt.Printf("%s: %s -> %d\n", name, strings.Join(trays, " -> "), answer)
}

func main() {
	bottomUp, textbook := btree.New(5), btree.NewCLRS(3)
	for key := 1; key <= 20; key++ {
		bottomUp.Insert(key)
		textbook.Insert(key)
	}
	root := bottomUp.Root
	show("maxKey(root)", root, true)
	show("maxKey(door 0)", root.Children[0], true)
	root = textbook.Root
	show("minKey(root)", root, false)
	show("minKey(door 1)", root.Children[1], false)
}
