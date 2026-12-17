package btree

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// checkRules checks every B-tree rule. It returns the height
// (floors) if every rule holds, or an error for the first break.
func checkRules(root *Node, minKeys, maxKeys int) (int, error) {
	floors := map[int]bool{} // the floors the leaves are on
	// lo and hi point at the nearest signposts on either side of a
	// tray, from the trays above. nil means no signpost on that side.
	var walk func(n *Node, lo, hi *int, depth int, isRoot bool) error
	walk = func(n *Node, lo, hi *int, depth int, isRoot bool) error {
		keys := n.Keys
		for j, k := range keys {
			if j > 0 && keys[j-1] >= k {
				return fmt.Errorf("keys not sorted: %v", keys)
			}
			if lo != nil && k <= *lo {
				return errors.New("key too small")
			}
			if hi != nil && k >= *hi {
				return errors.New("key too big")
			}
		}
		if n.IsLeaf() {
			floors[depth] = true
			return nil
		}
		for j, child := range n.Children {
			// door j sits between keys j-1 and j
			childLo, childHi := lo, hi
			if j > 0 {
				childLo = &keys[j-1]
			}
			if j < len(keys) {
				childHi = &keys[j]
			}
			err := walk(child, childLo, childHi, depth+1, false)
			if err != nil {
				return err
			}
		}
		return nil
	}
	// nothing sits above the root: no signposts, so no limits
	err := walk(root, nil, nil, 1, true)
	if err != nil {
		return 0, err
	}
	return slices.Max(slices.Collect(maps.Keys(floors))), nil
}

// Check checks every rule; it returns the floors or the break.
func (t *BTree) Check() (int, error) {
	return checkRules(t.Root, t.MinKeys, t.MaxKeys)
}

// Check checks every rule; it returns the floors or the break.
func (c *CLRS) Check() (int, error) {
	return checkRules(c.Root, c.MinKeys, c.MaxKeys)
}
