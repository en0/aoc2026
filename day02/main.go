package main

import (
	_ "embed"
	"fmt"

	"github.com/en0/aoc2026/internal/aoc"
)

//go:embed puzzle.txt
var input string

// parseInput returns a list of integers where each value is the zero-based
// offset in the set order "roygbv" as defined in `moves`
func parseInput(in string) []int {
	colors := map[string]string{
		"r": "0", "o": "1", "y": "2",
		"g": "3", "b": "4", "v": "5",
	}
	v, err := aoc.ParseInts(
		in,
		aoc.SplitLines(),
		aoc.FilterSpace(),
		aoc.SplitBy(""),
		aoc.FilterMap(func(s string) (string, bool) {
			v, ok := colors[s]
			return v, ok
		}),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	return v
}

// distance computes the move distance from value `from` to value `to`
func distance(from, to int) int {
	if to > from {
		return to - from
	}
	return (to + 6) - from
}

// countMoves computes the number of times each rune is given
func countMoves(in string) map[int]int {
	var ret = make(map[int]int)
	for _, b := range parseInput(in) {
		ret[b]++
	}
	return ret
}

// countIsZero returns false if all values in the given map
// are `0`. Else, true.
func countIsZero(count map[int]int) bool {
	for _, v := range count {
		if v > 0 {
			return false
		}
	}
	return true
}

func part1(in string) int {
	current := 0
	accum := 0
	for _, next := range parseInput(in) {
		accum += distance(current, next)
		current = next
	}
	return accum
}

func part2(in string) int {
	current := 0
	accum := 0
	counts := countMoves(in)
	for {
		accum += counts[current] * 6
		counts[current] = 0
		next := current
		if countIsZero(counts) {
			break
		}
		for counts[next] < 1 {
			next = (next + 5) % 6
		}
		accum += distance(current, next)
		counts[next]--
		current = next
	}
	return accum
}

func main() {
	var result int
	fmt.Println("\nPart 1 ------")
	result = part1(input)
	fmt.Println("  Result:", result)

	fmt.Println("\nPart 2 ------")
	result = part2(input)
	fmt.Println("  Result:", result, 6259)
}
