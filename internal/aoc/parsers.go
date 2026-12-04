package aoc

import (
	"strconv"
	"strings"
)

type Input string

func (c Input) AsIntArray() []int {
	var result []int
	for l := range strings.SplitSeq(strings.TrimSpace(string(c)), "\n") {
		if i, err := strconv.Atoi(l); err == nil {
			result = append(result, i)
		} else {
			panic("Input has non-int characters.")
		}
	}
	return result
}

func (c Input) Lines() []Input {
	var ret []Input
	for s := range strings.SplitSeq(string(c), "\n") {
		ret = append(ret, Input(s))
	}
	return ret
}

func (c Input) AsRuneArray() []rune {
	return []rune(string(c))
}
