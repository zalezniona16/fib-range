# fib-range

Fibonacci numbers that do not fall over once they pass 64 bits. Everything is
math/big under the hood, so `fib 100` prints 100 terms and the last one has 21
digits. Single binary, no dependencies.

## What it does

- prints the first N Fibonacci numbers, starting at 0 and 1
- `--limit` caps the value instead of the count
- `--stdin` reads one count per line, so a file of sizes becomes a file of sequences
- blank lines and lines starting with `#` are skipped in stdin mode
- negative counts and negative limits fail with exit code 1

## Usage

    fib 10
    fib 100 --limit 50
    printf '5\n8\n' | fib --stdin

Plain count:

    $ fib 8
    0
    1
    1
    2
    3
    5
    8
    13

Capped by value:

    $ fib 100 --limit 50
    0
    1
    1
    2
    3
    5
    8
    13
    21
    34

## Exit codes

- 0 means every requested sequence printed
- 1 means a bad count, a negative limit, or an unreadable stdin line

## Caveats

- the count is only bounded by memory; a million terms is slow and big
- when both a count and `--limit` are given, the limit decides the output
- flags only, no config file and no env vars

## Tests

    go test ./...
