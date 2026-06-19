package main

import (
	"errors"
	"fmt"
	"io"
	"math/big"
)

// ErrNegativeCount reports a requested length below zero.
var ErrNegativeCount = errors.New("count must not be negative")

// Sequence returns the first n Fibonacci numbers in decimal form.
func Sequence(n int) ([]string, error) {
	if n < 0 {
		return nil, ErrNegativeCount
	}
	values := make([]string, 0, n)
	prev, next := big.NewInt(0), big.NewInt(1)
	for i := 0; i < n; i++ {
		values = append(values, prev.String())
		prev, next = next, new(big.Int).Add(prev, next)
	}
	return values, nil
}

// Bounded returns every Fibonacci number that is less than or equal to bound.
func Bounded(bound *big.Int) []string {
	values := make([]string, 0, 16)
	prev, next := big.NewInt(0), big.NewInt(1)
	for prev.Cmp(bound) <= 0 {
		values = append(values, prev.String())
		prev, next = next, new(big.Int).Add(prev, next)
	}
	return values
}

// printSequence writes either the first n numbers or everything up to bound.
func printSequence(w io.Writer, n int, bound *big.Int) error {
	var values []string
	if bound != nil {
		values = Bounded(bound)
	} else {
		generated, err := Sequence(n)
		if err != nil {
			return err
		}
		values = generated
	}
	for _, value := range values {
		if _, err := fmt.Fprintln(w, value); err != nil {
			return err
		}
	}
	return nil
}
