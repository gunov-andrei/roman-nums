# roman-nums

Convert between integers and Roman numerals. Accepts 1..3999 and rejects
non-canonical forms like `IIII` or `VX`.

## Quick start

go install github.com/gunov-andrei/roman-nums@latest

roman 1987 --to roman
roman MCMLXXXVII --to int

Or build locally:

go build -o roman .

## Flags

| Flag | Values | Default | Meaning |
| --- | --- | --- | --- |
| `--to` | `roman`, `int` | `roman` | Output direction |
| `-h`, `--help` | | | Print usage |

The value is the first positional argument. `--to int` reads a Roman numeral
and prints its integer value; `--to roman` reads an integer.

## Examples

$ roman 1987 --to roman
MCMLXXXVII

$ roman MCMLXXXVII --to int
1987

$ roman 4000 --to roman
roman: 4000: value out of range 1..3999

$ roman IIII --to int
roman: "IIII": invalid roman numeral

Input is case-insensitive on the way in; output is always uppercase.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Conversion succeeded |
| 1 | Bad value (out of range or not canonical) |
| 2 | Bad usage (unknown flag or direction) |

## Tests

go test ./...

Table tests live in `roman_test.go`; CLI behaviour is covered in
`run_test.go`.

## License

MIT. See LICENSE.
