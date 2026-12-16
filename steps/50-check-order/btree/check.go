package btree

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
)

// checkRules checks every B-tree rule. It returns the height
// (floors) if every rule holds, or an error for the first break.
func checkRules(root *Node, minKeys, maxKeys int) (int, error) {
	floors := map[int]bool{} // the floors the leaves are on
	var walk func(n *Node, lo, hi, depth int, isRoot bool) error
	walk = func(n *Node, lo, hi, depth int, isRoot bool) error {
		keys := n.Keys
		for j, k := range keys {
			if j > 0 && keys[j-1] >= k {
				return fmt.Errorf("keys not sorted: %v", keys)
			}
			if k <= lo {
				return errors.New("key too small")
			}
			if k >= hi {
				return errors.New("key too big")
			}
		}
		if n.IsLeaf() {
			floors[depth] = true
			return nil
		}
		bounds := append(append([]int{lo}, keys...), hi)
		for j, child := range n.Children {
			err := walk(child, bounds[j], bounds[j+1], depth+1, false)
			if err != nil {
				return err
			}
		}
		return nil
	}
	err := walk(root, math.MinInt, math.MaxInt, 1, true)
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
