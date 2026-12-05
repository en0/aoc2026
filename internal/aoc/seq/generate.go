package seq

import "iter"

func RepeatForever(chars string) iter.Seq2[int, rune] {
	return func(yield func(int, rune) bool) {
		if chars == "" {
			return
		}
		var i int
		for {
			for _, c := range chars {
				if !yield(i, c) {
					return
				}
				i++
			}
		}
	}
}
