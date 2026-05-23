// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Aaron K. Clark

package main

import (
	_ "embed"
	"errors"
	"os"
	"strings"
)

//go:embed eff_large_wordlist.txt
var embeddedWordlist string

// Attribution is the bundled-wordlist credit string. Printed by --help
// and by --version when explicitly asked. Mirrors the Python sibling's
// ATTRIBUTION constant.
const Attribution = "Default wordlist: EFF Long Wordlist by the Electronic " +
	"Frontier Foundation, CC BY 3.0 (https://www.eff.org/dice)."

// LoadDefaultWordlist returns the embedded EFF long wordlist (7776 words).
func LoadDefaultWordlist() []string {
	return parseWordlist(embeddedWordlist)
}

// LoadWordlistFromPath reads a custom wordlist file from disk.
//
// Format: one word per line. Blank lines and lines starting with '#'
// are ignored; surrounding whitespace is stripped. Duplicates are
// kept as-is — if your wordlist has duplicates, the entropy is
// overstated; dedupe upstream.
func LoadWordlistFromPath(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	words := parseWordlist(string(b))
	if len(words) == 0 {
		return nil, errors.New("wordlist is empty — every line was blank or a comment")
	}
	return words, nil
}

func parseWordlist(text string) []string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}
