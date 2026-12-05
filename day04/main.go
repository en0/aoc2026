package main

import (
	_ "embed"
	"fmt"
	"iter"
	"maps"
	"slices"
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

func checkInstr(pattern aoc.Input, instr string) int {
	pat := pattern.AsRuneArray()
	for i, c := range aoc.RepeatForever(instr) {
		if i >= len(pat) { break }
		if pat[i] != '?' && pat[i] != c {
			return i
		}
	}
	return -1
}

func countInstr(code aoc.Input) int {
	charset := collectCharset(string(code))
	if charset == "" { return 1 }
	for p := range aoc.GenSeq(charset, len(code)) {
		if checkInstr(code, p) == -1 {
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

func collectCharset(in string) string {
	ret := make(map[string]struct{})
	for _, c := range in {
		if c == '?' { continue }
		ret[string(c)] = struct{}{}
	}
	return strings.Join(slices.Collect(maps.Keys(ret)), "")
}

func part2(in aoc.Input) int {
	code := strings.TrimSpace(strings.Join(strings.Split(string(in), "\n"), ""))
	icode := aoc.Input(code)
	fmt.Println(len(icode) - len(icode.ReplaceAll("?")))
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
