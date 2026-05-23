// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Aaron K. Clark

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_DefaultPrintsOnePassphrase(t *testing.T) {
	// Run several times — one pass per loop iteration with the default
	// "-" separator. Since 4 of 7776 EFF entries contain a literal "-",
	// the split-on-"-" count varies; the invariants we can safely
	// assert are: exactly one terminated line, no embedded "--", no
	// leading or trailing separator.
	for i := 0; i < 5; i++ {
		var stdout, stderr bytes.Buffer
		if rc := run(nil, &stdout, &stderr); rc != 0 {
			t.Fatalf("rc=%d stderr=%q", rc, stderr.String())
		}
		out := stdout.String()
		if !strings.HasSuffix(out, "\n") {
			t.Fatalf("output should end with newline, got %q", out)
		}
		body := strings.TrimRight(out, "\n")
		if strings.Count(body, "\n") != 0 {
			t.Fatalf("expected one line, got %q", out)
		}
		if strings.HasPrefix(body, "-") || strings.HasSuffix(body, "-") {
			t.Fatalf("dangling separator in %q", body)
		}
		if strings.Contains(body, "--") {
			t.Fatalf("empty word leaked in %q", body)
		}
	}
}

func TestRun_VersionFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if rc := run([]string{"--version"}, &stdout, &stderr); rc != 0 {
		t.Fatalf("rc=%d", rc)
	}
	if !strings.Contains(stdout.String(), Version) {
		t.Fatalf("version output missing %q: %q", Version, stdout.String())
	}
}

func TestRun_CountAndNumWords(t *testing.T) {
	var stdout, stderr bytes.Buffer
	// "|" separator avoids the 4 hyphenated EFF entries from confusing the split.
	if rc := run([]string{"-N", "10", "-n", "6", "-s", "|"}, &stdout, &stderr); rc != 0 {
		t.Fatalf("rc=%d stderr=%q", rc, stderr.String())
	}
	lines := strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n")
	if len(lines) != 10 {
		t.Fatalf("got %d lines, want 10", len(lines))
	}
	for _, l := range lines {
		if got := len(strings.Split(l, "|")); got != 6 {
			t.Fatalf("line %q has %d words, want 6", l, got)
		}
	}
}

func TestRun_ShowEntropy(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if rc := run([]string{"--show-entropy"}, &stdout, &stderr); rc != 0 {
		t.Fatalf("rc=%d", rc)
	}
	if !strings.Contains(stderr.String(), "bits") {
		t.Fatalf("expected entropy line on stderr, got %q", stderr.String())
	}
}

func TestRun_InvalidArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if rc := run([]string{"-n", "0"}, &stdout, &stderr); rc != 2 {
		t.Fatalf("expected rc=2 for -n 0, got %d", rc)
	}
}
