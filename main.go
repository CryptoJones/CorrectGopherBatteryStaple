// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Aaron K. Clark

// CorrectGopherBatteryStaple — bulk xkcd-936-style passphrase generator.
//
// Four (or N) random common words from the EFF Long Wordlist, joined
// by a separator. Generates millions per second in parallel using
// crypto/rand for entropy.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

// Version is the semantic version of the binary. Bump on release.
const Version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cgbs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage of cgbs:\n")
		fmt.Fprintf(stderr, "  cgbs [-n N] [-s STR] [-c] [-N K] [-w PATH] [-j WORKERS] [--show-entropy] [--version]\n\n")
		fmt.Fprintf(stderr, "Generate xkcd-936-style passphrases. Default = four random words\n")
		fmt.Fprintf(stderr, "from the EFF long wordlist (~51.7 bits of entropy).\n\n")
		fs.PrintDefaults()
		fmt.Fprintf(stderr, "\n%s\n", Attribution)
	}

	var (
		numWords    int
		separator   string
		capitalize  bool
		count       int
		wordlist    string
		workers     int
		showEntropy bool
		showVersion bool
	)

	fs.IntVar(&numWords, "n", 4, "Words per passphrase")
	fs.IntVar(&numWords, "num-words", 4, "Words per passphrase")
	fs.StringVar(&separator, "s", "-", "String between words (use '' for none)")
	fs.StringVar(&separator, "separator", "-", "String between words (use '' for none)")
	fs.BoolVar(&capitalize, "c", false, "Title-Case each word")
	fs.BoolVar(&capitalize, "capitalize", false, "Title-Case each word")
	fs.IntVar(&count, "N", 1, "Generate K passphrases")
	fs.IntVar(&count, "count", 1, "Generate K passphrases")
	fs.StringVar(&wordlist, "w", "", "Custom wordlist path (default: bundled EFF long list)")
	fs.StringVar(&wordlist, "wordlist", "", "Custom wordlist path (default: bundled EFF long list)")
	fs.IntVar(&workers, "j", 0, "Parallel worker goroutines (default: GOMAXPROCS)")
	fs.IntVar(&workers, "workers", 0, "Parallel worker goroutines (default: GOMAXPROCS)")
	fs.BoolVar(&showEntropy, "show-entropy", false, "Print estimated entropy on stderr after output")
	fs.BoolVar(&showVersion, "version", false, "Print version and exit")

	if err := fs.Parse(argv); err != nil {
		// flag.ContinueOnError already printed the error message.
		return 2
	}

	if showVersion {
		fmt.Fprintf(stdout, "cgbs %s\n", Version)
		return 0
	}
	if numWords < 1 {
		fmt.Fprintln(stderr, "error: --num-words must be >= 1")
		return 2
	}
	if count < 1 {
		fmt.Fprintln(stderr, "error: --count must be >= 1")
		return 2
	}

	var words []string
	if wordlist == "" {
		words = LoadDefaultWordlist()
	} else {
		var err error
		words, err = LoadWordlistFromPath(wordlist)
		if err != nil {
			fmt.Fprintf(stderr, "error: failed to load wordlist: %v\n", err)
			return 2
		}
	}

	bw := bufio.NewWriterSize(stdout, 1<<20) // 1 MiB buffered writer
	_, err := Generate(Config{
		Words:      words,
		NumWords:   numWords,
		Separator:  separator,
		Capitalize: capitalize,
		Count:      count,
		Workers:    workers,
	}, bw)
	if err != nil {
		// Flush whatever made it through before reporting.
		_ = bw.Flush()
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := bw.Flush(); err != nil {
		fmt.Fprintf(stderr, "error: flush: %v\n", err)
		return 1
	}

	if showEntropy {
		bits := EntropyBits(len(words), numWords)
		fmt.Fprintf(stderr, "# estimated entropy per passphrase: %.2f bits\n", bits)
	}
	return 0
}
