package aoc

func Reduce[T, U any](seq []T, init U, fn func(U, T) U) U {
	acc := init
	for _, v := range seq {
		acc = fn(acc, v)
	}
	return acc
}
