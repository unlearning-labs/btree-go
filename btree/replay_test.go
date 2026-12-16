package btree

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// The video draws its trees from recorded traces (../out/*.json).
// Replay every operation in Go and check that Go builds the same
// tree, and gives the same answer, after every single step.

type snap struct {
	Keys []int  `json:"keys"`
	Kids []snap `json:"kids"`
}

type step struct {
	Op     string          `json:"op"`
	Key    int             `json:"key"`
	Result json.RawMessage `json:"result"`
	After  snap            `json:"after"`
}

type traceFile struct {
	Style string `json:"style"`
	Size  int    `json:"size"`
	Steps []step `json:"steps"`
}

func toNode(s snap) *Node {
	n := &Node{Keys: s.Keys}
	for _, k := range s.Kids {
		n.Children = append(n.Children, toNode(k))
	}
	return n
}

func TestReplayTraces(t *testing.T) {
	files, _ := filepath.Glob("../out/*.json")
	replayed := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var tr traceFile
		if json.Unmarshal(raw, &tr) != nil || tr.Style == "" {
			continue // not a B-tree trace (bst, heights, bplus)
		}
		var tree interface {
			Tree
			Search(int) bool
		}
		var root func() *Node
		if tr.Style == "bottom-up" {
			b := New(tr.Size)
			tree, root = b, func() *Node { return b.Root }
		} else {
			c := NewCLRS(tr.Size)
			tree, root = c, func() *Node { return c.Root }
		}
		for j, s := range tr.Steps {
			var res string
			switch s.Op {
			case "insert":
				tree.Insert(s.Key)
				res = "null"
			case "delete":
				res = strconv.FormatBool(tree.Delete(s.Key))
			case "search":
				res = strconv.FormatBool(tree.Search(s.Key))
			default:
				t.Fatalf("%s: op %q", f, s.Op)
			}
			if string(s.Result) != res {
				t.Fatalf("%s step %d: %s %d gave %s, trace %s",
					f, j, s.Op, s.Key, res, s.Result)
			}
			if got, want := root().String(), toNode(s.After).String(); got != want {
				t.Fatalf("%s step %d: %s %d:\n go    %s\n trace %s",
					f, j, s.Op, s.Key, got, want)
			}
			replayed++
		}
	}
	if replayed != 257 {
		t.Fatalf("%d steps replayed, want 257", replayed)
	}
	t.Logf("%d steps replayed, every tree the same", replayed)
}

type bpSnap struct {
	Keys []int    `json:"keys"`
	Leaf bool     `json:"leaf"`
	Kids []bpSnap `json:"kids"`
}

func (s bpSnap) node() bpNode {
	if s.Leaf {
		return &Leaf{Keys: s.Keys}
	}
	in := &Inner{Keys: s.Keys}
	for _, k := range s.Kids {
		in.Children = append(in.Children, k.node())
	}
	return in
}

func (s bpSnap) String() string { return draw(s.node()) }

func TestReplayBPlus(t *testing.T) {
	raw, err := os.ReadFile("../out/ch8-bplus.json")
	if err != nil {
		t.Fatal(err)
	}
	var tr struct {
		Order int `json:"order"`
		Steps []struct {
			Key   int    `json:"key"`
			After bpSnap `json:"after"`
		} `json:"steps"`
		Range struct {
			Lo, Hi int
			Found  []int
		} `json:"range"`
	}
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatal(err)
	}
	b := NewBPlus(tr.Order)
	for j, s := range tr.Steps {
		b.Insert(s.Key, "row "+strconv.Itoa(s.Key))
		if got, want := b.String(), s.After.String(); got != want {
			t.Fatalf("step %d: insert %d:\n go    %s\n trace %s",
				j, s.Key, got, want)
		}
	}
	var found []int
	for k := range b.Range(tr.Range.Lo, tr.Range.Hi) {
		found = append(found, k)
	}
	if fmt.Sprint(found) != fmt.Sprint(tr.Range.Found) {
		t.Fatalf("range: go %v, trace %v", found, tr.Range.Found)
	}
}

type bstSnap struct {
	Key   int      `json:"key"`
	Left  *bstSnap `json:"left"`
	Right *bstSnap `json:"right"`
}

func sameBST(n *BSTNode, s *bstSnap) bool {
	if n == nil || s == nil {
		return n == nil && s == nil
	}
	return n.Key == s.Key && sameBST(n.Left, s.Left) &&
		sameBST(n.Right, s.Right)
}

func TestReplayBST(t *testing.T) {
	raw, err := os.ReadFile("../out/bst.json")
	if err != nil {
		t.Fatal(err)
	}
	var tr struct {
		Runs map[string][]struct {
			Key    int     `json:"key"`
			Tree   bstSnap `json:"tree"`
			Height int     `json:"height"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatal(err)
	}
	for name, run := range tr.Runs {
		var b BST
		for j, s := range run {
			b.Insert(s.Key)
			if !sameBST(b.Root, &s.Tree) || b.Height() != s.Height {
				t.Fatalf("%s step %d: insert %d differs", name, j, s.Key)
			}
		}
	}
}
