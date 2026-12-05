package aoc

import "iter"

func FilterMap[T, R any](s []T, fn func(T) (R, bool)) []R {
	var ret []R
	for _, i := range s {
		if v, ok := fn(i); ok {
			ret = append(ret, v)
		}
	}
	return ret
}

func Reduce[T, U any](seq []T, init U, fn func(U, T) U) U {
	acc := init
	for _, v := range seq {
		acc = fn(acc, v)
	}
	return acc
}

func CountFunc[T any](seq []T, fn func(T) bool) int {
	var ret int
	for _, v := range seq {
		if fn(v) {
			ret++
		}
	}
	return ret
}

func RepeatForever(chars string) iter.Seq2[int, rune] {
	return func(yield func(int, rune) bool) {
		if chars == "" { return }
		var i int
		for {
			for _, c := range chars {
				if !yield(i, c) { return }
				i++
			}
		}
	}
}
