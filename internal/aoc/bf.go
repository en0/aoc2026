package aoc

import (
	"iter"
)

// GenSeq returns a sequence of every possible configuration using
// the given charset up to the given length.
func GenSeq(charset string, maxLength int) iter.Seq[string] {
	return func(yield func(string) bool) {
		q := make([]string, 0, len(charset))
		for _, c := range charset {
			q = append(q, string(c))
		}
		for len(q) > 0 {
			curr := q[0]
			q[0] = ""
			q = q[1:]
			if !yield(curr) { return }
			if len(curr) < maxLength {
				for _, c := range charset {
					q = append(q, curr + string(c))
				}
			}
		}
	}
}
