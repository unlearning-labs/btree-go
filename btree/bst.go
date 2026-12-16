package btree

// A BSTNode holds one key, with at most two doors below it.
type BSTNode struct {
	Key         int
	Left, Right *BSTNode
}

// A BST is a plain binary search tree: one key per node,
// no balancing.
type BST struct {
	Root *BSTNode
}

// Insert adds key (a key already there is ignored).
func (b *BST) Insert(key int) {
	if b.Root == nil {
		b.Root = &BSTNode{Key: key}
		return
	}
	n := b.Root
	for {
		switch {
		case key == n.Key:
			return // no duplicates
		case key < n.Key:
			if n.Left == nil {
				n.Left = &BSTNode{Key: key}
				return
			}
			n = n.Left
		default:
			if n.Right == nil {
				n.Right = &BSTNode{Key: key}
				return
			}
			n = n.Right
		}
	}
}

// Search reports whether key is in the tree.
func (b *BST) Search(key int) bool {
	n := b.Root
	for n != nil {
		if key == n.Key {
			return true
		}
		if key < n.Key {
			n = n.Left
		} else {
			n = n.Right
		}
	}
	return false
}

// Height is the number of floors, counted level by level.
func (b *BST) Height() int {
	floors, level := 0, []*BSTNode{}
	if b.Root != nil {
		level = append(level, b.Root)
	}
	for len(level) > 0 {
		floors++
		var next []*BSTNode
		for _, n := range level {
			for _, c := range []*BSTNode{n.Left, n.Right} {
				if c != nil {
					next = append(next, c)
				}
			}
		}
		level = next
	}
	return floors
}
