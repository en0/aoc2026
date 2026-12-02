package main

import (
	_ "embed"
	"fmt"

	"github.com/en0/aoc2026/internal/aoc"
)

//go:embed puzzle.txt
var input aoc.Input

var moves = map[byte]int{
	'r': 0, 'o': 1, 'y': 2,
	'g': 3, 'b': 4, 'v': 5,
}

// parseInput returns a list of integers where each value is the zero-based
// offset in the set order "roygbv" as defined in `moves`
func parseInput(in aoc.Input) []int {
	var ret []int
	for _, b := range []byte(string(in)) {
		if v, ok := moves[b]; ok {
			ret = append(ret, v)
		}
	}
	return ret
}

// distance computes the move distance from value `from` to value `to`
func distance(from, to int) int {
	if to > from { return to - from }
	return (to + 6) - from
}

// countMoves computes the number of times each rune is given
func countMoves(in aoc.Input) map[int]int {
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
		if v > 0 { return false }
	}
	return true
}

func part1(in aoc.Input) int {
	current := 0
	accum := 0
	for _, next := range parseInput(in) {
		accum += distance(current, next)
		current = next
	}
	return accum
}

func part2(in aoc.Input) int {
	current := 0
	accum := 0
	counts := countMoves(in)
	for !countIsZero(counts) {
		// if possible, always move to the same possition as +6 is the best move.
		// If out of that target, decrement and try from there.
		for offset := range []int{0, 1, 2, 3, 4, 5} {
			next := ((current + 6) - offset) % 6
			if counts[next] > 0 {
				accum += distance(current, next)
				current = next
				counts[next]--
				break
			}
		}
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
	fmt.Println("  Result:", result)
}
