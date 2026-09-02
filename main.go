package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageText = `usage: roman VALUE [--to roman|int]

Convert between integers (1..3999) and Roman numerals.

  roman 1987 --to roman      print MCMLXXXVII
  roman MCMLXXXVII --to int  print 1987
`

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usageErrorf(format string, args ...any) error {
	return usageError{msg: fmt.Sprintf(format, args...)}
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "roman:", err)
		if _, ok := err.(usageError); ok {
			fmt.Fprint(os.Stderr, usageText)
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	direction := "roman"
	value := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--to":
			if i+1 >= len(args) {
				return usageErrorf("--to needs a value")
			}
			i++
			direction = strings.ToLower(args[i])
		case arg == "-h" || arg == "--help":
			fmt.Fprint(out, usageText)
			return nil
		case strings.HasPrefix(arg, "-"):
			return usageErrorf("unknown flag %q", arg)
		case value != "":
			return usageErrorf("unexpected extra argument %q", arg)
		default:
			value = arg
		}
	}
	if direction != "roman" && direction != "int" {
		return usageErrorf("unknown direction %q", direction)
	}
	if value == "" {
		return usageErrorf("missing value")
	}
	if direction == "int" {
		n, err := FromRoman(value)
		if err != nil {
			return err
		}
		fmt.Fprintln(out, n)
		return nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("%q is not an integer", value)
	}
	roman, err := ToRoman(n)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, roman)
	return nil
}
