package main

import (
	_ "embed"
	"fmt"
	"iter"
	"strings"

	"github.com/en0/aoc2026/internal/aoc"
)

//go:embed puzzle.txt
var input aoc.Input

func parseInput(in aoc.Input) iter.Seq[aoc.Input] {
	return func(yield func(aoc.Input) bool) {
		for _, line := range in.LinesFunc(func(s string) (string, bool) {
			s = strings.TrimSpace(s)
			return s, len(s) > 0
		}) {
			if !yield(line) {
				return
			}
		}
	}
}

func checkInstr(pattern aoc.Input, instr string) bool {
	pat := pattern.AsRuneArray()
	for i, c := range aoc.RepeatForever(instr) {
		if i >= len(pat) { break }
		if pat[i] != '?' && pat[i] != c {
			return false
		}
	}
	return true
}

func countInstr(code aoc.Input) int {
	charset := string(code.ReplaceAll("?"))
	if charset == "" { return 1 }
	for p := range aoc.GenSeq(charset, len(code)) {
		if checkInstr(code, p) {
			return len(p)
		}
	}
	return -1
}

func part1(in aoc.Input) int {
	var ret int
	for code := range parseInput(in) {
		ret += countInstr(code)
	}
	return ret
}

func part2(in aoc.Input) int {
	return 0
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
