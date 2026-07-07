package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
)

const usageText = `usage: fib [count] [--limit N] [--stdin]

Print Fibonacci numbers with big.Int precision.

  fib 10              first ten values
  fib 100 --limit 50  values up to 50
  fib --stdin         one count per line on stdin`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "fib:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("fib", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	limit := fs.String("limit", "", "largest value to print")
	count := fs.Int("count", 10, "how many numbers to print")
	fromStdin := fs.Bool("stdin", false, "read counts from stdin, one per line")

	positional := make([]string, 0, 1)
	rest := args
	for {
		if err := fs.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, usageText)
			}
			return err
		}
		rest = fs.Args()
		if len(rest) == 0 {
			break
		}
		positional = append(positional, rest[0])
		rest = rest[1:]
	}

	if len(positional) > 1 {
		return fmt.Errorf("expected at most one count, got %d", len(positional))
	}

	n := *count
	if len(positional) == 1 {
		parsed, err := strconv.Atoi(positional[0])
		if err != nil {
			return fmt.Errorf("count %q is not an integer", positional[0])
		}
		n = parsed
	}

	bound, err := parseLimit(*limit)
	if err != nil {
		return err
	}

	if *fromStdin {
		if len(positional) > 0 {
			return errors.New("pass a count or use --stdin, not both")
		}
		return scanCounts(stdin, bound, stdout)
	}
	return printSequence(stdout, n, bound)
}

func parseLimit(raw string) (*big.Int, error) {
	if raw == "" {
		return nil, nil
	}
	value, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return nil, fmt.Errorf("limit %q is not an integer", raw)
	}
	if value.Sign() < 0 {
		return nil, fmt.Errorf("limit %q must not be negative", raw)
	}
	return value, nil
}
