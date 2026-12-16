package btree

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
)

// A Tree is either B-tree: Prove tests both the same way.
type Tree interface {
	Insert(key int)
	Delete(key int) bool
	Check() (int, error)
	Keys() []int
}

// Prove makes random inserts and deletes, checked against a set,
// and checks every rule after every step. It returns the steps
// done, or an error naming the step that went wrong.
func Prove(newTree func() Tree, seeds, steps int) (int, error) {
	done := 0
	for seed := range seeds {
		rng := rand.New(rand.NewPCG(uint64(seed), 0))
		tree, truth := newTree(), map[int]bool{}
		for range steps {
			key := rng.IntN(200)
			if rng.Float64() < 0.55 {
				tree.Insert(key)
				truth[key] = true
			} else {
				if tree.Delete(key) != truth[key] {
					return done, fmt.Errorf("step %d: wrong answer",
						done+1)
				}
				delete(truth, key)
			}
			if _, err := tree.Check(); err != nil {
				return done, fmt.Errorf("step %d: %w", done+1, err)
			}
			want := slices.Sorted(maps.Keys(truth))
			if !slices.Equal(tree.Keys(), want) {
				return done, fmt.Errorf("step %d: lost a key", done+1)
			}
			done++
		}
	}
	return done, nil
}
