# B-trees from scratch (Go)

The code behind the video. Go 1.23 or newer, standard library only.

| File | What it is |
|---|---|
| `btree/node.go` | The node (a tray of sorted keys and the doors below it), and the moves both versions share: `maxKey`, `minKey`, borrow from a sibling, merge two siblings |
| `btree/btree.go` | `BTree`, a B-tree of order m fixed **bottom up**: split when too full, borrow or merge when too empty |
| `btree/clrs.go` | `CLRS`, the textbook version (CLRS chapter 18, minimum degree t), fixed **on the way down** in one pass |
| `btree/bst.go` | A plain binary search tree, to show how it leans |
| `btree/check.go` | Checks every B-tree rule (sorted keys, key counts, doors = keys + 1, all leaves on one floor) and returns an error for the first break |
| `btree/prove.go` | The random test: inserts and deletes checked against a set, every rule checked after every step |
| `btree/bplus.go` | A small B+ tree: keys and values only in the leaves, leaves linked, `Range` as a Go iterator |
| `btree/*_test.go` | The worked examples from the video, random tests, and a replay of every recorded tree the video draws (`out/*.json`) |
| `cmd/row`, `cmd/wide`, `cmd/keys`, `cmd/heights` | The demos for chapters 1, 2, 5 and 6 |
| `steps/NN-*/` | The code as it stands at each step of the video: its own module, with the `main.go` whose output is on screen. The last step holding a file equals the finished file in `btree/` |
| `out/` | What the steps printed (`out/steps/*.txt`) and the recorded trees the video draws (`out/*.json`) |

```bash
go test ./...                 # the tests, including the replay of every tree in the video
go run ./cmd/wide             # a million keys: plain tree vs B-trees
cd steps/29-insert && go run .   # any step on its own
```

## Following along

The video comes in two parts. **Part 1** (chapters 1 to 5) builds a complete B-tree: search, insert and delete.
It ends with an exercise, `steps/39a-part1-exercise` (insert 1 to 10, then delete 4, 5 and 6: draw each tree
first, then run it to check). **Part 2** (chapters 6 to 8) is the advanced extra: the CLRS textbook version, the
random tests, and a B+ tree.

Every code screen says, in its tab bar, which file it shows, what to do (`NEW FILE`, `ADD func x`,
`REPLACE func x`, `REPLACE main.go`, or `CHECKPOINT`), and the step folder that holds exactly that code. Every
terminal names its step folder too. Run a step from inside its folder:

```bash
cd steps/29-insert
go run .
```

**Stuck?** If your code stops compiling and you can't see why, copy that step's folder from this repo and carry on
from there. Each folder is a complete module, so it runs on its own.

A note on the animations: the trays on screen were recorded from the Python version of this course, which uses
exactly the same algorithms. `btree/replay_test.go` replays every one of those operations in Go and checks that Go
builds the same tree, and gives the same answer, after every step.
