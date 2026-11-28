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
	"math/rand/v2"
)

var (
	errFail   = errors.New("no fill under this attempt")
	errBudget = errors.New("node budget used up")
)

// solver fills one grid shape. Each slot is a variable whose values are the
// indexed words of its length; the slot with the fewest values left is filled
// first, and a choice is dropped as soon as a crossing slot has no value left.
type solver struct {
	ctx     context.Context
	ix      *index
	rng     *rand.Rand
	cols    int
	letters []byte // 0 for an empty cell
	slots   []solverSlot
	across  []int // slot index of the across run through each cell
	down    []int // slot index of the down run through each cell
	word    []int // chosen word number per slot, -1 when none
	used    [][]uint64
	counts  []int
	buf     []uint64
	nodes   int
	budget  int
}

type solverSlot struct {
	cells []int
}

func newSolver(ctx context.Context, p *Puzzle, ix *index, rng *rand.Rand, budget int) *solver {
	s := &solver{ctx: ctx, ix: ix, rng: rng, cols: p.Cols, budget: budget}
	s.letters = make([]byte, len(p.Cells))
	s.across = make([]int, len(p.Cells))
	s.down = make([]int, len(p.Cells))
	for i := range p.Cells {
		if c := p.Cells[i]; c >= 'A' && c <= 'Z' {
			s.letters[i] = c
		}
		s.across[i], s.down[i] = -1, -1
	}
	for _, r := range p.runs() {
		if r.n < 2 {
			continue
		}
		idx := len(s.slots)
		var cells []int
		for _, c := range r.cells() {
			i := c.Row*p.Cols + c.Col
			cells = append(cells, i)
			if r.dir == Across {
				s.across[i] = idx
			} else {
				s.down[i] = idx
			}
		}
		s.slots = append(s.slots, solverSlot{cells: cells})
	}
	s.word = make([]int, len(s.slots))
	s.counts = make([]int, len(s.slots))
	s.used = make([][]uint64, len(ix.by))
	maxNW := 0
	for n, l := range ix.by {
		if l != nil {
			s.used[n] = make([]uint64, l.nw)
			if l.nw > maxNW {
				maxNW = l.nw
			}
		}
	}
	s.buf = make([]uint64, maxNW)
	for i := range s.word {
		s.word[i] = -1
	}
	return s
}

func (s *solver) pattern(si int) []byte {
	cells := s.slots[si].cells
	pat := make([]byte, len(cells))
	for k, c := range cells {
		pat[k] = s.letters[c]
	}
	return pat
}

// domain counts the words that fit slot si, leaving them as set bits in s.buf.
func (s *solver) domain(si int) (*lenIndex, int) {
	n := len(s.slots[si].cells)
	l := s.ix.by[n]
	if l == nil {
		return nil, 0
	}
	return l, l.match(s.pattern(si), s.used[n], s.buf[:l.nw])
}

func (s *solver) count(si int) int {
	_, n := s.domain(si)
	return n
}

// place writes word w into slot si and returns the cells it filled.
func (s *solver) place(si, w int) []int {
	n := len(s.slots[si].cells)
	word := s.ix.by[n].words[w]
	var changed []int
	for k, c := range s.slots[si].cells {
		if s.letters[c] == 0 {
			s.letters[c] = word[k]
			changed = append(changed, c)
		}
	}
	s.word[si] = w
	s.used[n][w/64] |= 1 << (uint(w) % 64)
	return changed
}

func (s *solver) unplace(si, w int, changed []int) {
	for _, c := range changed {
		s.letters[c] = 0
	}
	s.word[si] = -1
	n := len(s.slots[si].cells)
	s.used[n][w/64] &^= 1 << (uint(w) % 64)
}

// crossing lists the other slots that share a cell with slot si.
func (s *solver) crossing(si int) []int {
	var out []int
	for _, c := range s.slots[si].cells {
		for _, o := range []int{s.across[c], s.down[c]} {
			if o >= 0 && o != si {
				out = append(out, o)
			}
		}
	}
	return out
}

// seedTheme puts each theme word into a random slot it fits.
func (s *solver) seedTheme(theme []string) error {
	for _, w := range theme {
		n := len(w)
		l := s.ix.by[n]
		if l == nil {
			return errFail
		}
		wn := -1
		for i, x := range l.words {
			if x == w {
				wn = i
				break
			}
		}
		var fits []int
		for si, sl := range s.slots {
			if len(sl.cells) != n || s.word[si] >= 0 {
				continue
			}
			ok := true
			for k, c := range sl.cells {
				if s.letters[c] != 0 && s.letters[c] != w[k] {
					ok = false
					break
				}
			}
			if ok {
				fits = append(fits, si)
			}
		}
		if wn < 0 || len(fits) == 0 || s.used[n][wn/64]&(1<<(uint(wn)%64)) != 0 {
			return errFail
		}
		s.place(fits[s.rng.IntN(len(fits))], wn)
	}
	return nil
}

func (s *solver) solve() error {
	for si := range s.slots {
		if s.word[si] < 0 {
			s.counts[si] = s.count(si)
		}
	}
	return s.dfs()
}

func (s *solver) dfs() error {
	best := -1
	for si := range s.slots {
		if s.word[si] < 0 && (best < 0 || s.counts[si] < s.counts[best]) {
			best = si
		}
	}
	if best < 0 {
		return nil
	}
	s.nodes++
	if s.nodes > s.budget {
		return errBudget
	}
	if s.nodes&255 == 0 {
		if err := s.ctx.Err(); err != nil {
			return err
		}
	}
	l, n := s.domain(best)
	if n == 0 {
		return errFail
	}
	cands := l.ordered(s.buf[:l.nw], n)
	cross := s.crossing(best)
	saved := append([]int(nil), s.counts...)
	for _, w := range cands {
		changed := s.place(best, w)
		dead := false
		for _, o := range cross {
			if s.word[o] >= 0 {
				continue
			}
			if s.counts[o] = s.count(o); s.counts[o] == 0 {
				dead = true
				break
			}
		}
		if !dead {
			err := s.dfs()
			if err == nil || !errors.Is(err, errFail) {
				return err
			}
		}
		s.unplace(best, w, changed)
		copy(s.counts, saved)
	}
	return errFail
}

func (s *solver) rows() []string {
	out := make([]string, len(s.letters)/s.cols)
	for r := range out {
		b := make([]byte, s.cols)
		for c := range b {
			b[c] = s.letters[r*s.cols+c]
			if b[c] == 0 {
				b[c] = '#'
			}
		}
		out[r] = string(b)
	}
	return out
}
