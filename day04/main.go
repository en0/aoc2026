package main

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/ds"
	"github.com/en0/aoc2026/internal/aoc/seq"
)

//go:embed puzzle.txt
var input string

type BarCode struct {
	pattern string
	charset string
}

func (b BarCode) checkInstruction(instr string) bool {
	pat := []rune(b.pattern)
	for i, c := range seq.RepeatForever(instr) {
		if i >= len(pat) {
			break
		}
		if pat[i] != '?' && pat[i] != c {
			return false
		}
	}
	return true
}

func (b BarCode) findInstructions() (string, bool) {
	q := ds.NewLinkedList(strings.Split(b.charset, "")...)
	if q.IsEmpty() {
		q.PushLeft("a")
	}
	for !q.IsEmpty() {
		cur, _ := q.PopRight()
		if b.checkInstruction(cur) {
			return cur, true
		}
		if len(cur) < len(b.pattern)+1 {
			for _, c := range b.charset {
				q.PushLeft(cur+string(c))
			}
		}
	}
	return "", false
}

func newBarCode(raw string) (BarCode, error) {
	ret := make(map[string]struct{})
	for _, c := range raw {
		if c == '?' {
			continue
		}
		ret[string(c)] = struct{}{}
	}
	charset := strings.Join(slices.Collect(maps.Keys(ret)), "")
	return BarCode{raw, charset}, nil
}

func part1(in string) int {
	var ret int
	dat, err := aoc.ParseWith(in, newBarCode, aoc.SplitLines(), aoc.FilterSpace(), aoc.TrimSpace())
	if err != nil {
		panic(err)
	}
	for _, barcode := range dat {
		if instr, found := barcode.findInstructions(); found {
			ret += len(instr)
		}
	}
	return ret
}

func part2(in string) int {
	dat, err := aoc.ParseStrings(in, aoc.ReplaceAll("\n", ""))
	if err != nil {
		panic(err)
	}
	barcode, err := newBarCode(dat[0])
	if err != nil {
		panic(err)
	}
	fmt.Println(barcode)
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
