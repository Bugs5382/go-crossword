package crossword

/*
Apache License 2.0

Copyright 2026 Shane

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

import (
	"math/bits"
	"math/rand/v2"
	"sort"
)

// lenIndex holds the words of one length, ordered by commonness, with a bitset
// over those words for every (position, letter) pair.
type lenIndex struct {
	words []string
	comm  []int
	tie   []uint32
	nw    int
	bs    [][26][]uint64 // [position][letter - 'A']
}

type index struct {
	by []*lenIndex // by[length], nil when no word has that length
}

// buildIndex indexes the words whose length is within [minLen, maxLen] and
// whose commonness is within the limit (a nil limit means no limit). Words in
// keep are indexed whatever their commonness.
func buildIndex(words *WordList, minLen, maxLen int, limit *int, keep map[string]bool) *index {
	ix := &index{by: make([]*lenIndex, maxLen+1)}
	for _, e := range words.sorted() {
		n := len(e.Word)
		if n < minLen || n > maxLen {
			continue
		}
		if limit != nil && e.Commonness > *limit && !keep[e.Word] {
			continue
		}
		if ix.by[n] == nil {
			ix.by[n] = &lenIndex{}
		}
		l := ix.by[n]
		l.words = append(l.words, e.Word)
		l.comm = append(l.comm, e.Commonness)
	}
	for n, l := range ix.by {
		if l == nil {
			continue
		}
		l.nw = (len(l.words) + 63) / 64
		l.tie = make([]uint32, len(l.words))
		l.bs = make([][26][]uint64, n)
		for p := range l.bs {
			for c := range l.bs[p] {
				l.bs[p][c] = make([]uint64, l.nw)
			}
		}
		for i, w := range l.words {
			for p := 0; p < n; p++ {
				l.bs[p][w[p]-'A'][i/64] |= 1 << (uint(i) % 64)
			}
		}
	}
	return ix
}

// reshuffle draws new tie-break values, so each attempt orders words of the
// same commonness differently.
func (ix *index) reshuffle(rng *rand.Rand) {
	for _, l := range ix.by {
		if l == nil {
			continue
		}
		for i := range l.tie {
			l.tie[i] = rng.Uint32()
		}
	}
}

// candidates fills buf with the words of length n that match the letters in
// pattern (0 means any letter) and are not in used, and returns how many. buf
// and used must have nw words.
func (l *lenIndex) match(pattern []byte, used, buf []uint64) int {
	for i := range buf {
		buf[i] = ^uint64(0)
	}
	if r := len(l.words) % 64; r != 0 {
		buf[l.nw-1] = (1 << uint(r)) - 1
	}
	for p, c := range pattern {
		if c == 0 {
			continue
		}
		b := l.bs[p][c-'A']
		for i := range buf {
			buf[i] &= b[i]
		}
	}
	n := 0
	for i := range buf {
		buf[i] &^= used[i]
		n += bits.OnesCount64(buf[i])
	}
	return n
}

// ordered lists the set bits of buf as word numbers, commonest first, ties
// broken by the attempt's random values.
func (l *lenIndex) ordered(buf []uint64, count int) []int {
	out := make([]int, 0, count)
	for i, w := range buf {
		for w != 0 {
			b := bits.TrailingZeros64(w)
			out = append(out, i*64+b)
			w &= w - 1
		}
	}
	sort.Slice(out, func(a, b int) bool {
		x, y := out[a], out[b]
		if l.comm[x] != l.comm[y] {
			return l.comm[x] < l.comm[y]
		}
		return l.tie[x] < l.tie[y]
	})
	return out
}
