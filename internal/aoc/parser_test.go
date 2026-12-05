package aoc

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type StageTests struct {
	input  string
	retval []string
	errval error
}

func RunStageTests(t *testing.T, fn Stage, tests []StageTests) {
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%v", tt.input), func(t *testing.T) {
			var result []string
			err := fn(tt.input, func(s string) error {
				result = append(result, s)
				return nil
			})
			if (tt.errval == nil) != (err == nil) {
				t.Fatalf("want error, %v, got %v", tt.errval, err)
			}
			if !slices.Equal(result, tt.retval) {
				t.Fatalf("want %v, got %v", tt.retval, result)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	RunStageTests(t, FilterFunc(func(s string) bool {
		return strings.HasPrefix(s, "keep")
	}), []StageTests{
		{"keep", []string{"keep"}, nil},
		{"drop", []string{}, nil},
	})
}

func TestSplit(t *testing.T) {
	RunStageTests(t, SplitBy("\n"), []StageTests{
		{"hello\nworld", []string{"hello", "world"}, nil},
		{"hello\n\nworld", []string{"hello", "", "world"}, nil},
		{"hello\n", []string{"hello", ""}, nil},
		{"\nhello", []string{"", "hello"}, nil},
		{"hello", []string{"hello"}, nil},
		{"", []string{""}, nil},
		{"\n", []string{"", ""}, nil},
		{"\n\n", []string{"", "", ""}, nil},
		{"hello\r\nworld", []string{"hello\r", "world"}, nil},
	})
}

func TestSplitErrors(t *testing.T) {
	var actual []string
	expect := []string{"hello", "world"}
	errHello := errors.New("hello err")
	errWorld := errors.New("World err")
	err := SplitBy("\n")("hello\nworld", func(s string) error {
		actual = append(actual, s)
		if s == "hello" {
			return errHello
		}
		if s == "world" {
			return errWorld
		}
		return nil
	})
	if !errors.Is(err, errHello) || !errors.Is(err, errWorld) {
		t.Fatalf("want joined error, got %v", err)
	}
	if !slices.Equal(actual, expect) {
		t.Fatalf("want %v, got %v", expect, actual)
	}
}

func TestCount(t *testing.T) {
	var actual Counts
	expect := Counts{Attempted: 3, Succeeded: 2, Failed: 1}
	errCount := errors.New("count.2 failed")
	count := Count(&actual)
	errs := []error{
		count("1", func(s string) error { return nil }),
		count("2", func(s string) error { return errCount }),
		count("3", func(s string) error { return nil }),
	}
	if !slices.Equal(errs, []error{nil, errCount, nil}) {
		t.Fatalf("want error %v, got %v", []error{nil, errCount, nil}, errs)
	}
	if actual != expect {
		t.Fatalf("want %v, got %v", expect, actual)
	}
}

func TestParseInts(t *testing.T) {
	for _, tt := range []struct {
		input  string
		retval []int
		errval error
	}{
		{"1|2|3", []int{1, 2, 3}, nil},
		{"1|2|x", []int{}, strconv.ErrSyntax},
		{"1|2|", []int{}, strconv.ErrSyntax},
	} {
		t.Run(tt.input, func(t *testing.T) {
			retval, errval := ParseInts(tt.input, SplitBy("|"))
			if (tt.errval == nil) != (errval == nil) {
				t.Fatalf("want error, %v, got %v", tt.errval, errval)
			}
			if !slices.Equal(retval, tt.retval) {
				t.Fatalf("want %v, got %v", tt.retval, retval)
			}
		})
	}
}
