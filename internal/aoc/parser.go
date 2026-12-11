package aoc

import (
	"errors"
	"strconv"
	"strings"
)

// Stage is one step in a parsing pipeline. It calls next zero or more times
// it passes downstream, and returns any error from next.
type Stage func(input string, next func(string) error) error

// ParseWith runs input through stages, then converts each final piece with
// convert. Any error returns a nil slice.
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

// ParseInts is ParseWith that trims each piece and parses it as an int.
func ParseInts(input string, components ...Stage) ([]int, error) {
	return ParseWith(input, func(s string) (int, error) {
		return strconv.Atoi(strings.TrimSpace(s))
	}, components...)
}

// ParseStrings is ParseWith that keeps each piece as a string.
func ParseStrings(input string, components ...Stage) ([]string, error) {
	return ParseWith(input, func(s string) (string, error) {
		return s, nil
	}, components...)
}

// SplitBy splits the input on sep. It processes every piece and joins any
// errors.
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

// SplitLines splits the input on newlines.
func SplitLines() Stage {
	return SplitBy("\n")
}

func SplitTrimAndFilter(sep string) []Stage {
	return []Stage{SplitBy(sep), FilterSpace(), TrimSpace()}
}

func SplitLnTrimAndFilter() []Stage {
	return SplitTrimAndFilter("\n")
}

// FilterMap replaces each piece with fn's result, and drops the piece if fn
// returns false. Dropped pieces are not an error.
func FilterMap(fn func(string) (string, bool)) Stage {
	return func(input string, next func(string) error) error {
		if v, keep := fn(input); keep {
			return next(v)
		}
		return nil
	}
}

// TrimSpace strips leading and trailing whitespace from each piece.
func TrimSpace() Stage {
	return func(input string, next func(string) error) error {
		return next(strings.TrimSpace(input))
	}
}

// ReplaceAll replaces the given old string with the given new string.
func ReplaceAll(old, new string) Stage {
	return func(input string, next func(string) error) error {
		return next(strings.ReplaceAll(input, old, new))
	}
}

// Counts holds the tallies from a Count stage.
type Counts struct {
	Attempted int
	Succeeded int
	Failed    int
}

// Count records in stats how many pieces reached it and whether the rest of
// the pipeline succeeded on each. It passes the input through unchanged.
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

// FilterFunc keeps a piece if fn returns true and drops it otherwise.
// Dropped pieces are not an error.
func FilterFunc(fn func(string) bool) Stage {
	return func(input string, next func(string) error) error {
		if fn(input) {
			return next(input)
		}
		return nil
	}
}

// FilterSpace drops pieces that are empty or only whitespace.
func FilterSpace() Stage {
	return FilterFunc(func(s string) bool {
		return strings.TrimSpace(s) != ""
	})
}
