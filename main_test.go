// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Aaron K. Clark

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_DefaultPrintsOnePassphrase(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if rc := run(nil, &stdout, &stderr); rc != 0 {
		t.Fatalf("rc=%d stderr=%q", rc, stderr.String())
	}
	out := strings.TrimRight(stdout.String(), "\n")
	parts := strings.Split(out, "-")
	if len(parts) != 4 {
		t.Fatalf("default should be 4 words, got %d: %q", len(parts), out)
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
	if rc := run([]string{"-N", "10", "-n", "6"}, &stdout, &stderr); rc != 0 {
		t.Fatalf("rc=%d stderr=%q", rc, stderr.String())
	}
	lines := strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n")
	if len(lines) != 10 {
		t.Fatalf("got %d lines, want 10", len(lines))
	}
	for _, l := range lines {
		if got := len(strings.Split(l, "-")); got != 6 {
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
