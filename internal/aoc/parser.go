package aoc

import (
	"errors"
	"strconv"
	"strings"
)


type Stage func (input string, next func(string) error) error

func ParseWith[T any](
	input string,
	convert func(string) (T, error),
	stages ...Stage,
) ([]T, error) {
	var values []T
	var run func(i int, s string) error
	run = func(i int, s string) error {
		if i == len(stages) {
			n, err := convert(s)
			if err == nil {
				values = append(values, n)
			}
			return err
		}
		return stages[i](s, func(nextInput string) error {
			return run(i+1, nextInput)
		})
	}
	if err := run(0, input); err != nil {
		return nil, err
	}
	return values, nil
}

func ParseInts(input string, components ...Stage) ([]int, error) {
	return ParseWith(input, func(s string) (int, error) {
		return strconv.Atoi(strings.TrimSpace(s))
	}, components...)
}

func ParseStrings(input string, components ...Stage) ([]string, error) {
	return ParseWith(input, func(s string) (string, error) {
		return s, nil
	}, components...)
}

func SplitBy(sep string) Stage {
	return func(input string, next func(string) error) error {
		var errs []error
		for line := range strings.SplitSeq(input, sep) {
			err := next(line)
			if err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}
}

func SplitLines() Stage {
	return SplitBy("\n")
}

type Counts struct {
	Attempted int
	Succeeded int
	Failed int
}

func Count(stats *Counts) Stage {
	return func(input string, next func(string) error) error {
		err := next(input)
		stats.Attempted++
		if err == nil {
			stats.Succeeded++
		} else {
			stats.Failed++
		}
		return err
	}
}

