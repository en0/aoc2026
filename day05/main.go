package main

import (
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/ds"
	"github.com/en0/aoc2026/internal/aoc/seq"
)

//go:embed puzzle.txt
var input string

type Button func (int) int

func btnAppend(val int) Button {
	return func(i int) int {
		return i * 10 + val
	}
}

func btnMultiply(val int) Button {
	return func(i int) int {
		return i * val
	}
}

func btnDivide(val int) Button {
	// Divide by zero?
	return func(i int) int {
		return i / val
	}
}

func btnReplace(from, to int) Button {
	return func(i int) int {
		v, _ := strconv.Atoi(strings.ReplaceAll(
			strconv.Itoa(i),
			strconv.Itoa(from),
			strconv.Itoa(to),
		))
		return v
	}
}

func btnOctal() Button {
	return func(i int) int {
		s := fmt.Sprintf("%o", i)
		v, _ := strconv.Atoi(s)
		return v
	}
}

func parseInput(in string) []Button {
	buttons, err := aoc.ParseWith(in, func(a string) (Button, error) {
		if a == "[oct]" {
			return btnOctal(), nil
		}
		if a == "[bksp]" {
			return btnDivide(10), nil
		}
		if strings.HasPrefix(a, "[*") {
			v, err := strconv.Atoi(a[2:len(a)-1])
			return btnMultiply(v), err
		}
		if strings.HasPrefix(a, "[/") {
			v, err := strconv.Atoi(a[2:len(a)-1])
			return btnDivide(v), err
		}
		if strings.Contains(a, "->") {
			parts := strings.SplitN(a, "->", 2)
			v1, err1 := strconv.Atoi(parts[0][1:])
			v2, err2 := strconv.Atoi(parts[1][:len(parts[1])-1])
			return btnReplace(v1, v2), errors.Join(err1, err2)
		}
		v, err := strconv.Atoi(a[1:len(a)-1])
		return btnAppend(v), err
	}, aoc.SplitBy(" "), aoc.TrimSpace(), aoc.FilterSpace(),)
	if err != nil {
		panic(err)
	}
	return buttons
}

func part1(in string) int {

	buttons := parseInput(in)

	type Item struct {
		count int
		val int
	}

	q := ds.NewLinkedList(seq.FilterMap(buttons, func(b Button) (Item, bool) {
		return Item{count: 1, val: b(0)}, true
	})...)

	nums := ds.NewSet[int]()
	q.DrainQueue(func(cur Item, push func(Item)) bool {
		if cur.val > 0 {
			nums.Add(cur.val)
			if cur.count < 3 {
				for _, b := range buttons {
					push(Item{
						count: cur.count + 1,
						val: b(cur.val),
					})
				}
			}
		}
		return true
	})

	return seq.Sum(nums.Slice())
}

func part2(in string) int {

	buttons := parseInput(in)

	q := ds.NewLinkedList(seq.FilterMap(buttons, func(b Button) (int, bool) {
		return b(0), true
	})...)

	nums := ds.NewSet[int]()
	q.DrainQueue(func(cur int, push func(int)) bool {
		if 0 < cur && cur < 10000 && !nums.Contains(cur) {
			nums.Add(cur)
			for _, b := range buttons {
				push(b(cur))
			}
		}
		return true
	})

	return seq.Sum(nums.Slice())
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
