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
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrBadOptions is returned, wrapped, when Options cannot be used.
	ErrBadOptions = errors.New("crossword: bad options")
	// ErrNoFill is returned when no attempt found a fill within its budget.
	ErrNoFill = errors.New("crossword: no fill found")
)

// Options say what grid to build. Only the shape (Pattern, or Rows and Cols)
// is required; everything else has a default.
type Options struct {
	// Seed makes the result repeatable: the same seed, word list, options and
	// Version give the same puzzle.
	Seed uint64

	// Pattern fixes the shape: rows of equal length with '#' for a black
	// square, '.' for an empty cell and a letter A to Z for a cell to start
	// with. When Pattern is empty, Rows and Cols give the size and the
	// generator draws a shape from BlockFraction.
	Pattern    []string
	Rows, Cols int
	// BlockFraction is the share of cells to turn black, from 0 (a full word
	// square) up to 0.5. The generator may fall short when the grid has no
	// room for more.
	BlockFraction float64
	// Symmetric draws a shape with 180 degree rotational symmetry. With a
	// Pattern it is checked instead.
	Symmetric bool

	// MinWordLen is the shortest word allowed, at least 2; the default is 3.
	// MaxWordLen is the longest, or 0 for no limit.
	MinWordLen, MaxWordLen int
	// MaxCommonness keeps out words whose commonness is above it. Nil means
	// no limit. Theme words ignore it.
	MaxCommonness *int

	// Theme words are placed first, each in a slot of its own length. Every
	// one must be in the word list.
	Theme []string

	// Budget is how many search steps one attempt may take (default 20000)
	// and Attempts how many attempts to make (default 50). A step count, not
	// a clock, keeps the result the same on every run.
	Budget, Attempts int
}

// Generate builds a dense puzzle: every run of two or more cells is a word
// from the list, no word is used twice, and every white cell is crossed. The
// puzzle carries no clues. It returns ErrNoFill when the attempts run out,
// ErrBadOptions (wrapped) for unusable options, or the context's error.
func Generate(ctx context.Context, words *WordList, o Options) (*Puzzle, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if words == nil || words.Len() == 0 {
		return nil, bad("no word list")
	}
	pattern, err := o.resolve(words)
	if err != nil {
		return nil, err
	}
	shape, _ := NewPuzzle(pattern) // resolve has checked it
	maxLen := o.MaxWordLen
	if maxLen == 0 || maxLen > longestLine(shape) {
		maxLen = longestLine(shape)
	}
	theme := make([]string, len(o.Theme))
	keep := map[string]bool{}
	for i, w := range o.Theme {
		theme[i] = strings.ToUpper(strings.TrimSpace(w))
		keep[theme[i]] = true
	}
	ix := buildIndex(words, o.MinWordLen, maxLen, o.MaxCommonness, keep)
	rng := newRNG(o.Seed)

	for attempt := 0; attempt < o.Attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows := pattern
		if len(o.Pattern) == 0 {
			var ok bool
			if rows, ok = makePattern(o.Rows, o.Cols, o.BlockFraction, o.Symmetric, o.MinWordLen, o.MaxWordLen, rng); !ok {
				continue
			}
		}
		start, _ := NewPuzzle(rows)
		ix.reshuffle(rng)
		s := newSolver(ctx, start, ix, rng, o.Budget)
		err := s.seedTheme(theme)
		if err == nil {
			err = s.solve()
		}
		switch {
		case err == nil:
			return o.finish(s.rows(), words)
		case errors.Is(err, errFail), errors.Is(err, errBudget):
			continue
		default:
			return nil, err
		}
	}
	return nil, fmt.Errorf("%w after %d attempts", ErrNoFill, o.Attempts)
}

func bad(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrBadOptions, fmt.Sprintf(format, a...))
}

// resolve fills in defaults and checks the options. It returns the pattern to
// use, which is Pattern, or an all-white grid placeholder of the given size
// when the shape is drawn later.
func (o *Options) resolve(words *WordList) ([]string, error) {
	if o.MinWordLen == 0 {
		o.MinWordLen = 3
	}
	if o.MinWordLen < 2 {
		return nil, bad("MinWordLen must be at least 2")
	}
	if o.MaxWordLen != 0 && o.MaxWordLen < o.MinWordLen {
		return nil, bad("MaxWordLen %d is below MinWordLen %d", o.MaxWordLen, o.MinWordLen)
	}
	if o.Budget <= 0 {
		o.Budget = 20000
	}
	if o.Attempts <= 0 {
		o.Attempts = 50
	}
	if o.BlockFraction < 0 || o.BlockFraction > 0.5 {
		return nil, bad("BlockFraction %v is outside 0 to 0.5", o.BlockFraction)
	}

	pattern := o.Pattern
	if len(pattern) > 0 {
		p, err := NewPuzzle(pattern)
		if err != nil {
			return nil, bad("%v", err)
		}
		if !shapeOK(p, o.MinWordLen, o.MaxWordLen) {
			return nil, bad("Pattern needs every run of white cells to be %d or more long, no run too long, and one connected area", o.MinWordLen)
		}
		if o.Symmetric && !symmetricShape(pattern) {
			return nil, bad("Pattern is not symmetric")
		}
		o.Rows, o.Cols = p.Rows, p.Cols
	} else {
		if o.Rows < o.MinWordLen || o.Cols < o.MinWordLen {
			return nil, bad("a %dx%d grid cannot hold words of %d letters", o.Rows, o.Cols, o.MinWordLen)
		}
		pattern = make([]string, o.Rows)
		for i := range pattern {
			pattern[i] = strings.Repeat(".", o.Cols)
		}
	}
	for _, w := range o.Theme {
		n := strings.ToUpper(strings.TrimSpace(w))
		if !words.Contains(n) || len(n) < o.MinWordLen || len(n) > max(o.Rows, o.Cols) {
			return nil, bad("theme word %q is not usable", w)
		}
	}
	return pattern, nil
}

func symmetricShape(rows []string) bool {
	n := len(rows)
	for r := range rows {
		for c := range rows[r] {
			if (rows[r][c] == '#') != (rows[n-1-r][len(rows[r])-1-c] == '#') {
				return false
			}
		}
	}
	return true
}

func longestLine(p *Puzzle) int {
	return max(p.Rows, p.Cols)
}

func (o *Options) finish(rows []string, words *WordList) (*Puzzle, error) {
	p, err := NewPuzzle(rows)
	if err != nil {
		return nil, fmt.Errorf("crossword: internal: %w", err)
	}
	p.Seed = o.Seed
	p.WordListFingerprint = words.Fingerprint()
	rules := Rules{MinWordLen: o.MinWordLen, FullyCrossed: true, Connected: true, Symmetric: o.Symmetric}
	if ps := Validate(p, words, rules); len(ps) != 0 {
		return nil, fmt.Errorf("crossword: internal: generated grid is invalid: %s", ps[0].Message)
	}
	return p, nil
}
