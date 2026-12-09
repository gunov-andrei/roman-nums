package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func runCapture(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	err := run(args, &buf)
	return buf.String(), err
}

func TestRunToRoman(t *testing.T) {
	out, err := runCapture(t, "1987", "--to", "roman")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.TrimSpace(out) != "MCMLXXXVII" {
		t.Fatalf("output = %q", out)
	}
}

func TestRunToInt(t *testing.T) {
	out, err := runCapture(t, "mcmlxxxvii", "--to", "int")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.TrimSpace(out) != "1987" {
		t.Fatalf("output = %q", out)
	}
}

func TestRunTrimsPaddedInput(t *testing.T) {
	out, err := runCapture(t, "  mcmxcix  ", "--to", "int")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.TrimSpace(out) != "1999" {
		t.Fatalf("output = %q", out)
	}
}

func TestRunDefaultsToRoman(t *testing.T) {
	out, err := runCapture(t, "42")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.TrimSpace(out) != "XLII" {
		t.Fatalf("output = %q", out)
	}
}

func TestRunUsageErrors(t *testing.T) {
	cases := [][]string{
		{},
		{"42", "--to", "hex"},
		{"--to"},
		{"42", "43"},
		{"--nope", "42"},
	}
	for _, args := range cases {
		_, err := runCapture(t, args...)
		var usage usageError
		if !errors.As(err, &usage) {
			t.Fatalf("run(%v) error = %v, want usageError", args, err)
		}
	}
}

func TestRunValueErrors(t *testing.T) {
	cases := [][]string{
		{"0", "--to", "roman"},
		{"4000", "--to", "roman"},
		{"abc", "--to", "roman"},
		{"IIII", "--to", "int"},
	}
	for _, args := range cases {
		_, err := runCapture(t, args...)
		if err == nil {
			t.Fatalf("run(%v) expected error", args)
		}
		var usage usageError
		if errors.As(err, &usage) {
			t.Fatalf("run(%v) returned usage error, want value error", args)
		}
	}
}
