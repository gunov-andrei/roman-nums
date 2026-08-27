package main

import (
	"errors"
	"fmt"
	"strings"
)

// ErrOutOfRange reports an integer outside the representable 1..3999 range.
var ErrOutOfRange = errors.New("value out of range 1..3999")

// ErrInvalidNumeral reports a string that is not a canonical Roman numeral.
var ErrInvalidNumeral = errors.New("invalid roman numeral")

type symbol struct {
	value  int
	letter string
}

// symbols is ordered high to low so greedy subtraction always emits the
// longest legal token first.
var symbols = []symbol{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

var digitValues = map[byte]int{
	'I': 1, 'V': 5, 'X': 10, 'L': 50,
	'C': 100, 'D': 500, 'M': 1000,
}

// ToRoman converts an integer in 1..3999 to its canonical numeral.
func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%d: %w", n, ErrOutOfRange)
	}
	var b strings.Builder
	for _, s := range symbols {
		for n >= s.value {
			b.WriteString(s.letter)
			n -= s.value
		}
	}
	return b.String(), nil
}

// FromRoman parses a numeral and rejects anything that does not round-trip
// through ToRoman, which filters out "IIII", "VX", "IM" and friends.
func FromRoman(s string) (int, error) {
	trimmed := strings.ToUpper(strings.TrimSpace(s))
	if trimmed == "" {
		return 0, fmt.Errorf("empty input: %w", ErrInvalidNumeral)
	}
	total, prev := 0, 0
	for i := len(trimmed) - 1; i >= 0; i-- {
		v, ok := digitValues[trimmed[i]]
		if !ok {
			return 0, fmt.Errorf("%q: %w", string(trimmed[i]), ErrInvalidNumeral)
		}
		if v < prev {
			total -= v
			continue
		}
		total += v
		prev = v
	}
	canonical, err := ToRoman(total)
	if err != nil || canonical != trimmed {
		return 0, fmt.Errorf("%q: %w", s, ErrInvalidNumeral)
	}
	return total, nil
}
