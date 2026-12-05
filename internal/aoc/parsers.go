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

func (c Input) LinesFunc(fn func(string) (string, bool)) []Input {
	var ret []Input
	for s := range strings.SplitSeq(string(c), "\n") {
		if s, keep := fn(s); keep {
			ret = append(ret, Input(s))
		}
	}
	return ret
}

func (c Input) AsRuneArray() []rune {
	return []rune(string(c))
}

func (c Input) Count(fn func(rune) bool) int {
	return CountFunc(c.AsRuneArray(), fn)
}

func (c Input) MatchPrefix(p string) string {
	var ret []string
	s := string(c)
	for {
		var found bool
		s, found = strings.CutPrefix(s, p)
		if !found { break }
		ret = append(ret, p)
	}
	return strings.Join(ret, "")
}

func (c Input) TrimPrefix(p string) string {
	s := string(c)
	for {
		var found bool
		s, found = strings.CutPrefix(s, p)
		if !found {
			return s
		}
	}
}

func (c Input) ReplaceAll(s string) Input {
	return Input(strings.ReplaceAll(string(c), s, ""))
}
