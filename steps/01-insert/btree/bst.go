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
