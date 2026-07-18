package main

import (
	"bytes"
	"math/big"
	"strings"
	"testing"
)

func TestSequenceFirstTen(t *testing.T) {
	values, err := Sequence(10)
	if err != nil {
		t.Fatalf("Sequence(10) returned error: %v", err)
	}
	want := []string{"0", "1", "1", "2", "3", "5", "8", "13", "21", "34"}
	if len(values) != len(want) {
		t.Fatalf("got %d values, want %d", len(values), len(want))
	}
	for i := range want {
		if values[i] != want[i] {
			t.Errorf("value %d = %q, want %q", i, values[i], want[i])
		}
	}
}

func TestSequenceZero(t *testing.T) {
	values, err := Sequence(0)
	if err != nil {
		t.Fatalf("Sequence(0) returned error: %v", err)
	}
	if len(values) != 0 {
		t.Fatalf("got %d values, want none", len(values))
	}
}

func TestSequenceNegative(t *testing.T) {
	if _, err := Sequence(-1); err == nil {
		t.Fatal("Sequence(-1) returned no error")
	}
}

func TestBoundedFifty(t *testing.T) {
	got := Bounded(big.NewInt(50))
	want := []string{"0", "1", "1", "2", "3", "5", "8", "13", "21", "34"}
	if len(got) != len(want) {
		t.Fatalf("got %d values, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("value %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestBoundedZero(t *testing.T) {
	got := Bounded(big.NewInt(0))
	if len(got) != 1 || got[0] != "0" {
		t.Fatalf("Bounded(0) = %v, want [0]", got)
	}
}

func TestParseLimit(t *testing.T) {
	if bound, err := parseLimit(""); err != nil || bound != nil {
		t.Fatalf("parseLimit(empty) = %v, %v", bound, err)
	}
	bound, err := parseLimit("144")
	if err != nil {
		t.Fatalf("parseLimit(144) returned error: %v", err)
	}
	if bound.Cmp(big.NewInt(144)) != 0 {
		t.Fatalf("parseLimit(144) = %v", bound)
	}
	if _, err := parseLimit("nope"); err == nil {
		t.Fatal("parseLimit(nope) returned no error")
	}
	if _, err := parseLimit("-5"); err == nil {
		t.Fatal("parseLimit(-5) returned no error")
	}
}

func TestRunPositionalCount(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"5"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if got, want := out.String(), "0\n1\n1\n2\n3\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRunLimitWins(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"100", "--limit", "5"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if got, want := out.String(), "0\n1\n1\n2\n3\n5\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRunRejectsBadCount(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"abc"}, strings.NewReader(""), &out); err == nil {
		t.Fatal("run accepted a non-numeric count")
	}
}

func TestScanCounts(t *testing.T) {
	var out bytes.Buffer
	input := strings.NewReader("3\n# comment\n\n4\n")
	if err := scanCounts(input, nil, &out); err != nil {
		t.Fatalf("scanCounts returned error: %v", err)
	}
	want := "0\n1\n1\n0\n1\n1\n2\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestScanCountsRejectsText(t *testing.T) {
	var out bytes.Buffer
	if err := scanCounts(strings.NewReader("3\nnope\n"), nil, &out); err == nil {
		t.Fatal("scanCounts accepted non-numeric input")
	}
}
