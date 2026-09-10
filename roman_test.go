package main

import (
	"errors"
	"testing"
)

func TestToRoman(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want string
	}{
		{"one", 1, "I"},
		{"four", 4, "IV"},
		{"nine", 9, "IX"},
		{"forty", 40, "XL"},
		{"ninety", 90, "XC"},
		{"four hundred", 400, "CD"},
		{"year", 1987, "MCMLXXXVII"},
		{"max", 3999, "MMMCMXCIX"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ToRoman(tc.in)
			if err != nil {
				t.Fatalf("ToRoman(%d): %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ToRoman(%d) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestToRomanRejectsOutOfRange(t *testing.T) {
	for _, n := range []int{-1, 0, 4000} {
		if _, err := ToRoman(n); !errors.Is(err, ErrOutOfRange) {
			t.Fatalf("ToRoman(%d) error = %v, want ErrOutOfRange", n, err)
		}
	}
}

func TestFromRoman(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"I", 1},
		{"iv", 4},
		{"IX", 9},
		{"MCMLXXXVII", 1987},
		{"  mmmcmxcix  ", 3999},
	}
	for _, tc := range cases {
		got, err := FromRoman(tc.in)
		if err != nil {
			t.Fatalf("FromRoman(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("FromRoman(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestFromRomanRejectsNonCanonical(t *testing.T) {
	for _, in := range []string{"", "IIII", "VX", "IM", "ABC", "MMMM"} {
		if _, err := FromRoman(in); !errors.Is(err, ErrInvalidNumeral) {
			t.Fatalf("FromRoman(%q) error = %v, want ErrInvalidNumeral", in, err)
		}
	}
}
