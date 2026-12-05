package aoc

// import (
// 	"errors"
// 	"fmt"
// 	"slices"
// 	"testing"
// )
//
// type ParserComponentTest struct{
// 	input string
// 	retval []string
// 	errval error
// }
//
// func RunParserComponentTests(t *testing.T, fn ParserComponent, tests []ParserComponentTest) {
// 	for _, tt := range tests {
// 		t.Run(fmt.Sprintf("%v", tt.input), func(t *testing.T) {
// 			var result []string
// 			err := fn(tt.input, func (s string) error {
// 				result = append(result, s)
// 				return nil
// 			})
// 			if (tt.errval == nil) != (err == nil) {
// 				t.Fatalf("want error, %v, got %v", tt.errval, err)
// 			}
// 			if !slices.Equal(result, tt.retval) {
// 				t.Fatalf("want %v, got %v", tt.retval, result)
// 			}
// 		})
// 	}
// }
//
// func TestSplit(t *testing.T) {
// 	RunParserComponentTests(t, Split("\n"), []ParserComponentTest{
// 		{"hello\nworld", []string{"hello", "world"}, nil},
// 		{"hello\n\nworld", []string{"hello", "", "world"}, nil},
// 		{"hello\n", []string{"hello", ""}, nil},
// 		{"\nhello", []string{"", "hello"}, nil},
// 		{"hello", []string{"hello"}, nil},
// 		{"", []string{""}, nil},
// 		{"\n", []string{"",""}, nil},
// 		{"\n\n", []string{"","",""}, nil},
// 		{"hello\r\nworld", []string{"hello\r","world"}, nil},
// 	})
//
// 	var actual []string
// 	expect := []string{"hello", "world"}
// 	errHello := errors.New("hello err")
// 	errWorld := errors.New("World err")
// 	err := SplitLine()("hello\nworld", func(s string) error {
// 		actual = append(actual, s)
// 		if s == "hello" {
// 			return errHello
// 		}
// 		if s == "world" {
// 			return errWorld
// 		}
// 		return nil
// 	})
// 	if !errors.Is(err, errHello) || !errors.Is(err, errWorld) {
// 		t.Fatalf("want joined error, got %v", err)
// 	}
// 	if !slices.Equal(actual, expect) {
// 		t.Fatalf("want %v, got %v", expect, actual)
// 	}
// }
//
// func TestCount2(t *testing.T) {
// 	var actual Counts
// 	expect := Counts { Attempted: 3, Succeeded: 2, Failed: 1 }
// 	errCount := errors.New("count.2 failed")
// 	count := Count(&actual)
// 	errs := []error{
// 		count("1", func (s string) error { return nil }),
// 		count("2", func (s string) error { return errCount }),
// 		count("3", func (s string) error { return nil }),
// 	}
// 	if !slices.Equal(errs, []error{nil, errCount, nil}) {
// 		t.Fatalf("want error %v, got %v", []error{nil, errCount, nil}, errs)
// 	}
// 	if actual != expect {
// 		t.Fatalf("want %v, got %v", expect, actual)
// 	}
// }
