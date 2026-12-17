package btree

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func build(t Tree, keys ...int) Tree {
	for _, k := range keys {
		t.Insert(k)
	}
	return t
}

var first15 = []int{10, 20, 30, 40, 50, 25, 35, 5, 15, 45, 60, 70,
	80, 22, 24}

// The worked examples the video shows.

func TestFirstSplit(t *testing.T) {
	tree := New(5)
	build(tree, 10, 20, 30, 40, 50)
	if got := tree.Root.String(); got != "[30]{[10 20] [40 50]}" {
		t.Fatal(got)
	}
}

func TestDeleteInsideKeyThenMerge(t *testing.T) {
	tree := New(5)
	build(tree, first15...)
	for _, k := range []int{70, 5, 15, 40, 30} {
		if !tree.Delete(k) {
			t.Fatalf("delete %d: not found", k)
		}
	}
	want := "[25 50]{[10 20 22 24] [35 45] [60 80]}"
	if got := tree.Root.String(); got != want {
		t.Fatal(got)
	}
}

func TestCLRSRootSplit(t *testing.T) {
	tree := NewCLRS(3)
	build(tree, 10, 20, 30, 40, 50, 60)
	if got := tree.Root.String(); got != "[30]{[10 20] [40 50 60]}" {
		t.Fatal(got)
	}
}

func TestBSTSortedIsAStaircase(t *testing.T) {
	var b BST
	for k := 1; k <= 7; k++ {
		b.Insert(k)
	}
	if b.Height() != 7 {
		t.Fatal(b.Height())
	}
}

func trees() map[string]func() Tree {
	m := map[string]func() Tree{}
	for _, order := range []int{3, 4, 5, 6, 7} {
		m["order "+string(rune('0'+order))] = func() Tree {
			return New(order)
		}
	}
	for _, d := range []int{2, 3, 4} {
		m["t "+string(rune('0'+d))] = func() Tree { return NewCLRS(d) }
	}
	return m
}

// Thousands of random inserts and deletes, checked against a set.
func TestRandom(t *testing.T) {
	for name, newTree := range trees() {
		if _, err := Prove(newTree, 20, 600); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSearchAfterRandom(t *testing.T) {
	for name, newTree := range trees() {
		rng := rand.New(rand.NewPCG(7, 0))
		tree, truth := newTree(), map[int]bool{}
		for range 2000 {
			k := rng.IntN(300)
			if rng.IntN(2) == 0 {
				tree.Insert(k)
				truth[k] = true
			} else {
				tree.Delete(k)
				delete(truth, k)
			}
		}
		s := tree.(interface{ Search(int) bool })
		for k := range 300 {
			if s.Search(k) != truth[k] {
				t.Fatalf("%s: search %d", name, k)
			}
		}
	}
}

func TestEmptyOutCompletely(t *testing.T) {
	for name, newTree := range trees() {
		keys := rand.New(rand.NewPCG(1, 0)).Perm(300)
		tree := build(newTree(), keys...)
		for _, k := range keys {
			if !tree.Delete(k) {
				t.Fatalf("%s: delete %d", name, k)
			}
			if _, err := tree.Check(); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if len(tree.Keys()) != 0 {
			t.Fatalf("%s: keys left", name)
		}
	}
}

func TestCheckCatchesBreaks(t *testing.T) {
	tree := New(5)
	build(tree, first15...)
	tree.Root.Children[0].Keys = append(tree.Root.Children[0].Keys, 99)
	if _, err := tree.Check(); err == nil {
		t.Fatal("99 in the wrong tray not caught")
	}
	if slices.Equal(tree.Keys(), first15) {
		t.Fatal("keys unchanged")
	}
}

// The smallest and biggest int are keys like any other: the referee
// must not use them as "no limit".
func TestCheckExtremeKeys(t *testing.T) {
	keys := []int{math.MinInt, math.MaxInt, 0, -1, 1, math.MinInt + 1,
		math.MaxInt - 1}
	for _, tree := range []Tree{New(5), NewCLRS(2)} {
		for _, k := range keys {
			tree.Insert(k)
			if _, err := tree.Check(); err != nil {
				t.Fatalf("%T after insert %d: %v", tree, k, err)
			}
		}
		want := slices.Sorted(slices.Values(keys))
		if !slices.Equal(tree.Keys(), want) {
			t.Fatalf("%T keys: %v", tree, tree.Keys())
		}
	}
}
