// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Aaron K. Clark

package main

import (
	"bytes"
	"io"
	"math"
	"strings"
	"testing"
)

func TestEntropyBits(t *testing.T) {
	tests := []struct {
		size, n int
		want    float64
	}{
		{7776, 4, 51.6996}, // ~4 * log2(7776)
		{7776, 6, 77.5494},
		{0, 4, 0},
		{7776, 0, 0},
	}
	for _, tc := range tests {
		got := EntropyBits(tc.size, tc.n)
		if math.Abs(got-tc.want) > 0.01 {
			t.Errorf("EntropyBits(%d, %d) = %.4f, want %.4f", tc.size, tc.n, got, tc.want)
		}
	}
}

// Tests that validate output by splitting on the separator use "|" —
// not "-" — because the bundled EFF list has 4 hyphenated entries
// (drop-down, felt-tip, t-shirt, yo-yo) that would make split-on-"-"
// ambiguous and the tests flaky.

func TestGenerate_CountAndShape(t *testing.T) {
	words := LoadDefaultWordlist()
	var buf bytes.Buffer
	const n = 1000
	_, err := Generate(Config{
		Words:    words,
		NumWords: 4,
		Separator: "|",
		Count:    n,
		Workers:  4,
	}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != n {
		t.Fatalf("got %d lines, want %d", len(lines), n)
	}
	for i, line := range lines {
		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			t.Fatalf("line %d %q has %d parts, want 4", i, line, len(parts))
		}
		for _, p := range parts {
			if p == "" {
				t.Fatalf("line %d %q has empty part", i, line)
			}
		}
	}
}

func TestGenerate_NumWords(t *testing.T) {
	words := LoadDefaultWordlist()
	for _, n := range []int{1, 2, 3, 5, 6, 7, 10} {
		var buf bytes.Buffer
		_, err := Generate(Config{
			Words:    words,
			NumWords: n,
			Separator: "|",
			Count:    50,
			Workers:  2,
		}, &buf)
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
			if got := len(strings.Split(line, "|")); got != n {
				t.Fatalf("n=%d line %q has %d words", n, line, got)
			}
		}
	}
}

func TestGenerate_Capitalize(t *testing.T) {
	words := LoadDefaultWordlist()
	var buf bytes.Buffer
	_, err := Generate(Config{
		Words:      words,
		NumWords:   4,
		Separator:  "|",
		Capitalize: true,
		Count:      100,
		Workers:    2,
	}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		for _, w := range strings.Split(line, "|") {
			if w == "" || (w[0] >= 'a' && w[0] <= 'z') {
				t.Fatalf("uncapitalized word %q in %q", w, line)
			}
		}
	}
}

func TestGenerate_CustomSeparator(t *testing.T) {
	words := []string{"alpha", "beta", "gamma", "delta"}
	var buf bytes.Buffer
	_, err := Generate(Config{
		Words:    words,
		NumWords: 4,
		Separator: " ",
		Count:    20,
		Workers:  1,
	}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		parts := strings.Split(line, " ")
		if len(parts) != 4 {
			t.Fatalf("line %q expected 4 space-separated parts, got %d", line, len(parts))
		}
	}
}

func TestGenerate_EmptySeparator(t *testing.T) {
	words := []string{"ab", "cd", "ef", "gh"}
	var buf bytes.Buffer
	_, err := Generate(Config{
		Words:    words,
		NumWords: 4,
		Separator: "",
		Count:    5,
		Workers:  1,
	}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		if len(line) != 8 {
			t.Fatalf("expected 8-char line with no separator, got %q (len=%d)", line, len(line))
		}
	}
}

func TestGenerate_ValidatesArgs(t *testing.T) {
	words := LoadDefaultWordlist()
	cases := []Config{
		{Words: words, NumWords: 0, Count: 1},
		{Words: words, NumWords: 4, Count: 0},
		{Words: nil, NumWords: 4, Count: 1},
	}
	for _, c := range cases {
		if _, err := Generate(c, io.Discard); err == nil {
			t.Errorf("expected error for %+v, got nil", c)
		}
	}
}

// TestGenerate_UniformitySmoke is a weak but useful check that the
// generator actually draws from the whole wordlist and not, e.g.,
// the first half of it. With 10k 4-word passphrases over 7776 words
// we should hit several thousand distinct words.
func TestGenerate_UniformitySmoke(t *testing.T) {
	words := LoadDefaultWordlist()
	var buf bytes.Buffer
	_, err := Generate(Config{
		Words:    words,
		NumWords: 4,
		Separator: "\n",
		Count:    10_000,
		Workers:  4,
	}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, w := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		seen[w]++
	}
	// 40,000 picks over 7776 words → expect ~5.1 picks/word, virtually
	// all words touched. A genuinely uniform draw will have >= 6000
	// distinct words ~100% of the time; use a generous lower bound to
	// avoid spurious CI failures.
	if len(seen) < 5500 {
		t.Fatalf("only %d distinct words across 40k picks — distribution looks broken", len(seen))
	}
}

func BenchmarkGenerate_4words_singleWorker(b *testing.B) {
	benchmarkGenerate(b, 4, 1)
}

func BenchmarkGenerate_4words_allCores(b *testing.B) {
	benchmarkGenerate(b, 4, 0) // 0 = GOMAXPROCS
}

func BenchmarkGenerate_6words_allCores(b *testing.B) {
	benchmarkGenerate(b, 6, 0)
}

func benchmarkGenerate(b *testing.B, numWords, workers int) {
	words := LoadDefaultWordlist()
	const perRun = 100_000
	b.ResetTimer()
	b.SetBytes(int64(perRun) * int64(numWords*7+1)) // rough avg passphrase byte width
	for i := 0; i < b.N; i++ {
		if _, err := Generate(Config{
			Words:    words,
			NumWords: numWords,
			Separator: "-",
			Count:    perRun,
			Workers:  workers,
		}, io.Discard); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(perRun)*float64(b.N)/b.Elapsed().Seconds(), "passphrases/sec")
}
