package btree

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

func leaves(b *BPlusTree) []*Leaf {
	node := b.Root
	for !node.isLeaf() {
		node = node.(*Inner).Children[0]
	}
	var out []*Leaf
	for l := node.(*Leaf); l != nil; l = l.Next {
		out = append(out, l)
	}
	return out
}

// checkBPlus checks every B+ rule: signposts steer to the right
// leaf, key counts, all leaves on one floor, the chain in order.
func checkBPlus(t *testing.T, b *BPlusTree) {
	t.Helper()
	floors := map[int]bool{}
	var walk func(node bpNode, lo, hi *int, depth int, root bool)
	walk = func(node bpNode, lo, hi *int, depth int, root bool) {
		var keys []int
		switch n := node.(type) {
		case *Leaf:
			keys = n.Keys
			if len(n.Values) != len(keys) || (!root && len(keys) < 1) {
				t.Fatalf("bad leaf %v", keys)
			}
			floors[depth] = true
		case *Inner:
			keys = n.Keys
			if len(keys) == 0 || len(n.Children) != len(keys)+1 {
				t.Fatalf("bad inner %v", keys)
			}
			for j, c := range n.Children {
				var l, h *int = lo, hi
				if j > 0 {
					l = &n.Keys[j-1]
				}
				if j < len(keys) {
					h = &n.Keys[j]
				}
				walk(c, l, h, depth+1, false)
			}
		}
		if !slices.IsSorted(keys) || len(keys) > b.MaxKeys {
			t.Fatalf("bad keys %v", keys)
		}
		for _, k := range keys {
			if (lo != nil && k < *lo) || (hi != nil && k >= *hi) {
				t.Fatalf("key %d out of bounds", k)
			}
		}
	}
	walk(b.Root, nil, nil, 1, true)
	if len(floors) != 1 {
		t.Fatalf("leaves on floors %v", floors)
	}
	var chain []int
	for _, l := range leaves(b) {
		chain = append(chain, l.Keys...)
	}
	if !slices.IsSorted(chain) {
		t.Fatalf("chain out of order %v", chain)
	}
}

func TestBPlusWorked(t *testing.T) {
	b := NewBPlus(5)
	for _, k := range first15 {
		b.Insert(k, "row "+strconv.Itoa(k))
	}
	want := "[30]{[15 22]{[5 10] [15 20] [22 24 25]} " +
		"[40 50]{[30 35] [40 45] [50 60 70 80]}}"
	if b.String() != want {
		t.Fatal(b.String())
	}
	var got []int
	for k := range b.Range(20, 45) {
		got = append(got, k)
	}
	if !slices.Equal(got, []int{20, 22, 24, 25, 30, 35, 40, 45}) {
		t.Fatal(got)
	}
	if v, ok := b.Get(35); !ok || v != "row 35" {
		t.Fatal(v, ok)
	}
	if _, ok := b.Get(36); ok {
		t.Fatal("36 found")
	}
}

func TestBPlusRandom(t *testing.T) {
	for _, order := range []int{3, 4, 5, 6} {
		for seed := range 20 {
			rng := rand.New(rand.NewPCG(uint64(seed), 0))
			b, truth := NewBPlus(order), map[int]string{}
			for range 400 {
				k := rng.IntN(300)
				v := strconv.Itoa(rng.IntN(1000))
				b.Insert(k, v)
				truth[k] = v
				checkBPlus(t, b)
			}
			for k := range 300 {
				v, ok := b.Get(k)
				if w, in := truth[k]; ok != in || v != w {
					t.Fatalf("get %d", k)
				}
			}
			lo, hi := rng.IntN(150), 150+rng.IntN(150)
			var got []int
			for k := range b.Range(lo, hi) {
				got = append(got, k)
			}
			var want []int
			for k := lo; k <= hi; k++ {
				if _, in := truth[k]; in {
					want = append(want, k)
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("range %d..%d", lo, hi)
			}
		}
	}
}

func TestRangeStopsEarly(t *testing.T) {
	b := NewBPlus(5)
	for k := range 50 {
		b.Insert(k, "")
	}
	n := 0
	for range b.Range(10, 40) {
		n++
		if n == 3 {
			break // the iterator must stop cleanly
		}
	}
	if n != 3 {
		t.Fatal(n)
	}
}
