package seq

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

func FirstOrDefault[T any](seq iter.Seq[T], d T, fn func(T) bool) T {
	for v := range seq {
		if fn(v) {
			return v
		}
	}
	return d
}

func Sum(seq []int) int {
	return Reduce(seq, 0, func(a, b int) int {
		return a + b
	})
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
