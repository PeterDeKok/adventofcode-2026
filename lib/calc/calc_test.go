package calc

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestAbsInt(t *testing.T) {
	tests := []struct {
		in, want int
	}{
		{0, 0},
		{1, 1},
		{-1, 1},
		{42, 42},
		{-42, 42},
		{1 << 40, 1 << 40},
		{-(1 << 40), 1 << 40},
		{math.MaxInt, math.MaxInt},
		{-math.MaxInt, math.MaxInt},
		{math.MinInt + 1, math.MaxInt},
	}
	for _, tt := range tests {
		if got := AbsInt(tt.in); got != tt.want {
			t.Errorf("AbsInt(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestAbsIntMinIntOverflows documents a known overflow, not a wish:
// |math.MinInt| does not fit in an int, and Go defines signed negation to
// wrap (two's complement), so AbsInt(math.MinInt) is math.MinInt itself,
// still negative.
func TestAbsIntMinIntOverflows(t *testing.T) {
	if got := AbsInt(math.MinInt); got != math.MinInt {
		t.Errorf("AbsInt(math.MinInt) = %d, want the wrapped value %d", got, math.MinInt)
	}
}

func TestMustInt(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"0", 0},
		{"-0", 0},
		{"7", 7},
		{"-7", -7},
		{"+7", 7},
		{"007", 7},
		{"123456789012", 123456789012},
		{strconv.Itoa(math.MaxInt), math.MaxInt},
		{strconv.Itoa(math.MinInt), math.MinInt},
	}
	for _, tt := range tests {
		if got := MustInt(tt.in); got != tt.want {
			t.Errorf("MustInt(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// MustInt panics with strconv.Atoi's error, a *strconv.NumError.
func TestMustIntPanics(t *testing.T) {
	tests := []struct {
		in   string
		want error
	}{
		{"", strconv.ErrSyntax},
		{"abc", strconv.ErrSyntax},
		{"1.5", strconv.ErrSyntax},
		{" 1", strconv.ErrSyntax},
		{"1\n", strconv.ErrSyntax},
		{"1_000", strconv.ErrSyntax},
		{"0x10", strconv.ErrSyntax},
		{"--1", strconv.ErrSyntax},
		{"9223372036854775808", strconv.ErrRange},
		{"-9223372036854775809", strconv.ErrRange},
	}
	for _, tt := range tests {
		t.Run(strconv.Quote(tt.in), func(t *testing.T) {
			if tt.want == strconv.ErrRange && strconv.IntSize != 64 {
				t.Skip("range cases are written for a 64-bit int")
			}
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("MustInt(%q) did not panic", tt.in)
				}
				err, ok := r.(error)
				if !ok {
					t.Fatalf("panic value %#v is not an error", r)
				}
				var ne *strconv.NumError
				if !errors.As(err, &ne) {
					t.Errorf("panic error %v is not a *strconv.NumError", err)
				}
				if !errors.Is(err, tt.want) {
					t.Errorf("panic error %v, want %v", err, tt.want)
				}
			}()
			got := MustInt(tt.in)
			t.Errorf("MustInt(%q) returned %d", tt.in, got)
		})
	}
}
