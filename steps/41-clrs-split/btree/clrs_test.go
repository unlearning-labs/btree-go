package btree

import "testing"

// splitChild on its own: a full tray under an empty one. A test
// file is inside the package, so it can call splitChild directly.
func TestSplitChild(t *testing.T) {
	c := NewCLRS(3)
	full := &Node{Keys: []int{10, 20, 30, 40, 50}}
	c.Root = &Node{Children: []*Node{full}}
	t.Log("before:", c.Root)
	c.splitChild(c.Root, 0)
	t.Log("after: ", c.Root)
	if c.Root.String() != "[30]{[10 20] [40 50]}" {
		t.Fatal(c.Root)
	}
}
