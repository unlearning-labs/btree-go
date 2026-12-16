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
		if len(keys) > maxKeys {
			return fmt.Errorf("too full: %v", keys)
		}
		if !isRoot && len(keys) < minKeys {
			return fmt.Errorf("too empty: %v", keys)
		}
		if n.IsLeaf() {
			floors[depth] = true
			return nil
		}
		if len(keys) == 0 {
			return errors.New("an inside node with no keys")
		}
		if len(n.Children) != len(keys)+1 {
			return errors.New("doors != keys + 1")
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
	if len(floors) != 1 {
		return 0, fmt.Errorf("leaves on floors %v",
			slices.Sorted(maps.Keys(floors)))
	}
	for depth := range floors {
		return depth, nil
	}
	return 0, nil
}

// inOrder lists every key under n, smallest first.
func inOrder(n *Node) []int {
	if n.IsLeaf() {
		return slices.Clone(n.Keys)
	}
	var out []int
	for j, key := range n.Keys {
		out = append(out, inOrder(n.Children[j])...)
		out = append(out, key)
	}
	return append(out, inOrder(n.Children[len(n.Keys)])...)
}

// Check checks every rule; it returns the floors or the break.
func (t *BTree) Check() (int, error) {
	return checkRules(t.Root, t.MinKeys, t.MaxKeys)
}

// Check checks every rule; it returns the floors or the break.
func (c *CLRS) Check() (int, error) {
	return checkRules(c.Root, c.MinKeys, c.MaxKeys)
}

// Keys lists every key in the tree, smallest first.
func (t *BTree) Keys() []int { return inOrder(t.Root) }

// Keys lists every key in the tree, smallest first.
func (c *CLRS) Keys() []int { return inOrder(c.Root) }
