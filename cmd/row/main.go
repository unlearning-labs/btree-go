// Chapter 1's sorted row of tiles: linear search, binary search,
// and what one insert costs. Prints what the row pictures show.
package main

import "fmt"

func linear(row []int, key int) []int {
	var looks []int
	for _, x := range row { // read every tile in turn
		looks = append(looks, x)
		if x == key {
			break
		}
	}
	return looks
}

func binary(row []int, key int) []int {
	var looks []int
	lo, hi := 0, len(row)-1
	for lo <= hi {
		mid := (lo + hi) / 2 // jump to the middle
		looks = append(looks, row[mid])
		if row[mid] == key {
			break
		}
		if row[mid] < key {
			lo = mid + 1 // throw away the left half
		} else {
			hi = mid - 1 // throw away the right half
		}
	}
	return looks
}

// movesForInsert counts tiles that slide right to make room.
func movesForInsert(row []int, key int) int {
	n := 0
	for _, x := range row {
		if x > key {
			n++
		}
	}
	return n
}

func spaced(xs []int) string {
	s := fmt.Sprint(xs)
	return s[1 : len(s)-1]
}

func main() {
	var row []int
	for x := 10; x <= 150; x += 10 {
		row = append(row, x)
	}
	fmt.Println("row:", spaced(row))
	l, b := linear(row, 70), binary(row, 70)
	fmt.Printf("linear search for 70: looks at %s (%d looks)\n",
		spaced(l), len(l))
	fmt.Printf("binary search for 70: looks at %s (%d looks)\n",
		spaced(b), len(b))
	big := make([]int, 1000)
	for i := range big {
		big[i] = i + 1
	}
	worst := 0
	for _, k := range big {
		worst = max(worst, len(binary(big, k)))
	}
	fmt.Printf("1000 tiles: linear up to 1000 looks, binary up to %d\n",
		worst)
	fmt.Printf("insert 15: %d tiles move right\n", movesForInsert(row, 15))
}
