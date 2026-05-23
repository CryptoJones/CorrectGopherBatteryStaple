// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Aaron K. Clark

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultWordlist_Size(t *testing.T) {
	w := LoadDefaultWordlist()
	// 7776 in the upstream EFF list minus the 4 hyphenated entries
	// (drop-down, felt-tip, t-shirt, yo-yo) we strip in the bundled
	// copy. See the header of eff_large_wordlist.txt.
	if len(w) != 7772 {
		t.Fatalf("expected 7772 words in bundled (modified) EFF list, got %d", len(w))
	}
}

func TestLoadDefaultWordlist_NoHyphens(t *testing.T) {
	for i, w := range LoadDefaultWordlist() {
		for _, r := range w {
			if r == '-' {
				t.Fatalf("hyphen in bundled wordlist at index %d: %q", i, w)
			}
		}
	}
}

func TestLoadDefaultWordlist_NoBlankOrCommentLines(t *testing.T) {
	for i, w := range LoadDefaultWordlist() {
		if w == "" {
			t.Fatalf("blank word at index %d", i)
		}
		if w[0] == '#' {
			t.Fatalf("comment line leaked in at index %d: %q", i, w)
		}
	}
}

func TestLoadWordlistFromPath_StripsCommentsAndBlanks(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "custom.txt")
	content := "# a comment\n\nalpha\nbeta\n   \n   gamma   \n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadWordlistFromPath(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"alpha", "beta", "gamma"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d]=%q want %q", i, got[i], want[i])
		}
	}
}

func TestLoadWordlistFromPath_EmptyIsError(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(p, []byte("# only comment\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWordlistFromPath(p); err == nil {
		t.Fatal("expected error for empty wordlist, got nil")
	}
}
