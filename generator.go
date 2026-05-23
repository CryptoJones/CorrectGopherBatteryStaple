// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Aaron K. Clark

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"runtime"
	"sync"
)

// Config bundles parameters for one bulk-generation run.
type Config struct {
	Words      []string
	NumWords   int
	Separator  string
	Capitalize bool
	Count      int
	Workers    int
}

// EntropyBits returns the theoretical Shannon entropy in bits of a
// passphrase drawn from wordlistSize unique entries with numWords picks.
func EntropyBits(wordlistSize, numWords int) float64 {
	if wordlistSize <= 0 || numWords <= 0 {
		return 0
	}
	return float64(numWords) * math.Log2(float64(wordlistSize))
}

// batchSize controls how many passphrases each worker assembles before
// handing the result to the writer goroutine. Big enough to amortize
// channel sends + the rand.Read syscall; small enough that the final
// flush isn't a giant stall.
const batchSize = 1024

// Generate writes cfg.Count newline-terminated passphrases to out.
//
// Architecture: cfg.Workers goroutines (default GOMAXPROCS) each fill
// a per-worker buffer with one batch of passphrases, then ship the
// buffer through a channel to a single writer goroutine that owns
// out. Workers pull randomness from crypto/rand in block-sized reads
// and use uint32 rejection sampling against the wordlist size to
// pick unbiased indices.
//
// All buffers are recycled through a sync.Pool so steady-state
// allocation is roughly zero.
func Generate(cfg Config, out io.Writer) (int64, error) {
	if cfg.NumWords < 1 {
		return 0, errors.New("num-words must be >= 1")
	}
	if cfg.Count < 1 {
		return 0, errors.New("count must be >= 1")
	}
	if len(cfg.Words) == 0 {
		return 0, errors.New("wordlist is empty")
	}

	workers := cfg.Workers
	if workers < 1 {
		workers = runtime.GOMAXPROCS(0)
	}
	if workers > cfg.Count {
		workers = cfg.Count
	}

	wlSize := uint32(len(cfg.Words))
	// Largest multiple of wlSize ≤ 2^32. uint32 draws ≥ threshold are
	// rejected so the modulo-bias problem can't happen. If wlSize
	// divides 2^32 exactly, every value is acceptable.
	const max64 = uint64(1) << 32
	rem := max64 % uint64(wlSize)
	acceptAll := rem == 0
	threshold := uint32(max64 - rem)

	sep := []byte(cfg.Separator)
	capitalize := cfg.Capitalize
	numWords := cfg.NumWords
	words := cfg.Words

	bufPool := &sync.Pool{
		New: func() any {
			return bytes.NewBuffer(make([]byte, 0, batchSize*48))
		},
	}

	chunks := make(chan *bytes.Buffer, workers*2)

	// Divide the total count across workers. Remainder gets spread
	// over the first (cfg.Count % workers) workers.
	perWorker := cfg.Count / workers
	extra := cfg.Count % workers

	var wg sync.WaitGroup
	var firstErr error
	var errMu sync.Mutex
	setErr := func(e error) {
		if e == nil {
			return
		}
		errMu.Lock()
		if firstErr == nil {
			firstErr = e
		}
		errMu.Unlock()
	}

	for w := 0; w < workers; w++ {
		share := perWorker
		if w < extra {
			share++
		}
		if share == 0 {
			continue
		}
		wg.Add(1)
		go func(toGenerate int) {
			defer wg.Done()
			// 4 bytes per word pick, with 10% rejection headroom (in
			// practice rejection on uint32 is ~one-per-million for any
			// realistic wordlist size — the headroom is paranoia, not need).
			perBatchRand := batchSize * numWords * 4 * 110 / 100
			if perBatchRand < 64 {
				perBatchRand = 64
			}
			randBuf := make([]byte, perBatchRand)

			remaining := toGenerate
			for remaining > 0 {
				count := batchSize
				if count > remaining {
					count = remaining
				}
				if _, err := rand.Read(randBuf); err != nil {
					setErr(err)
					return
				}
				ri := 0

				outBuf := bufPool.Get().(*bytes.Buffer)
				outBuf.Reset()

				for i := 0; i < count; i++ {
					for j := 0; j < numWords; j++ {
						if j > 0 {
							outBuf.Write(sep)
						}
						var idx uint32
						for {
							if ri+4 > len(randBuf) {
								if _, err := rand.Read(randBuf); err != nil {
									setErr(err)
									bufPool.Put(outBuf)
									return
								}
								ri = 0
							}
							v := binary.LittleEndian.Uint32(randBuf[ri:])
							ri += 4
							if acceptAll || v < threshold {
								idx = v % wlSize
								break
							}
						}
						word := words[idx]
						if capitalize && len(word) > 0 {
							c := word[0]
							if c >= 'a' && c <= 'z' {
								c -= 32
							}
							outBuf.WriteByte(c)
							outBuf.WriteString(word[1:])
						} else {
							outBuf.WriteString(word)
						}
					}
					outBuf.WriteByte('\n')
				}
				chunks <- outBuf
				remaining -= count
			}
		}(share)
	}

	// Closer: shut the channel once every worker has stopped sending.
	go func() {
		wg.Wait()
		close(chunks)
	}()

	// Writer loop: a single goroutine drains chunks into out. Channel
	// receive order varies between workers, but each chunk is whole
	// passphrases so the resulting file is always valid; the order
	// inside a single worker's slice of the work is preserved.
	var written int64
	var writeErr error
	for b := range chunks {
		if writeErr == nil {
			n, err := out.Write(b.Bytes())
			written += int64(n)
			if err != nil {
				writeErr = err
			}
		}
		bufPool.Put(b)
	}

	if writeErr != nil {
		return written, writeErr
	}
	errMu.Lock()
	defer errMu.Unlock()
	return written, firstErr
}
