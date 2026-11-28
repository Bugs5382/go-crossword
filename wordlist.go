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
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// ErrEmptyWordList is returned when no entry survives normalisation.
var ErrEmptyWordList = errors.New("crossword: word list has no usable words")

// Entry is one word the caller offers to the generator.
type Entry struct {
	// Word is made of the letters A to Z (any case); surrounding space is ignored.
	Word string
	// Commonness says how common the word is; lower means more common. Its
	// scale is the caller's own. Zero is a valid value.
	Commonness int
	// Clue is optional and never read by the generator.
	Clue string
}

// WordList is a normalised, de-duplicated set of words. The package carries
// no words of its own: the caller builds every list.
type WordList struct {
	entries  map[string]Entry
	rejected []string
}

// NewWordList normalises entries to upper case and drops any word that is
// shorter than two letters or holds anything but A to Z; Rejected lists them.
// When a word repeats, the lowest commonness and the first non-empty clue are
// kept. It returns ErrEmptyWordList when nothing is left.
func NewWordList(entries []Entry) (*WordList, error) {
	l := &WordList{entries: make(map[string]Entry, len(entries))}
	for _, e := range entries {
		w := strings.ToUpper(strings.TrimSpace(e.Word))
		if !validWord(w) {
			l.rejected = append(l.rejected, e.Word)
			continue
		}
		if old, ok := l.entries[w]; ok {
			if e.Commonness < old.Commonness {
				old.Commonness = e.Commonness
			}
			if old.Clue == "" {
				old.Clue = e.Clue
			}
			l.entries[w] = old
			continue
		}
		l.entries[w] = Entry{Word: w, Commonness: e.Commonness, Clue: e.Clue}
	}
	if len(l.entries) == 0 {
		return nil, ErrEmptyWordList
	}
	return l, nil
}

func validWord(w string) bool {
	if len(w) < 2 {
		return false
	}
	for i := 0; i < len(w); i++ {
		if w[i] < 'A' || w[i] > 'Z' {
			return false
		}
	}
	return true
}

// Len is the number of distinct words.
func (l *WordList) Len() int {
	if l == nil {
		return 0
	}
	return len(l.entries)
}

// Contains reports whether the normalised (upper case) word is in the list.
func (l *WordList) Contains(word string) bool {
	_, ok := l.Lookup(word)
	return ok
}

// Lookup returns the entry for a normalised (upper case) word.
func (l *WordList) Lookup(word string) (Entry, bool) {
	if l == nil {
		return Entry{}, false
	}
	e, ok := l.entries[word]
	return e, ok
}

// Rejected returns the words NewWordList dropped, as given, in input order.
func (l *WordList) Rejected() []string {
	return append([]string(nil), l.rejected...)
}

// Fingerprint is a hex SHA-256 over the sorted words and their commonness.
// Order and clues do not change it. A puzzle stores it so a later reader can
// tell which list made the grid.
func (l *WordList) Fingerprint() string {
	words := make([]string, 0, len(l.entries))
	for w := range l.entries {
		words = append(words, w)
	}
	sort.Strings(words)
	h := sha256.New()
	for _, w := range words {
		h.Write([]byte(w + "\t" + strconv.Itoa(l.entries[w].Commonness) + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// sorted returns the entries ordered by commonness, then alphabetically, so
// that any walk over the list is the same on every run.
func (l *WordList) sorted() []Entry {
	out := make([]Entry, 0, len(l.entries))
	for _, e := range l.entries {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Commonness != out[j].Commonness {
			return out[i].Commonness < out[j].Commonness
		}
		return out[i].Word < out[j].Word
	})
	return out
}
