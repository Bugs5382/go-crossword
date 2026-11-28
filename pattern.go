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
	"math"
	"math/rand/v2"
)

// shapeOK reports whether a grid shape suits a dense fill: every run of white
// cells is at least minLen long (and at most maxLen when that is above zero),
// so every white cell is crossed in both directions, and the white cells form
// one area. Letters already in the cells do not matter.
func shapeOK(p *Puzzle, minLen, maxLen int) bool {
	runs := p.runs()
	if len(runs) == 0 {
		return false
	}
	for _, r := range runs {
		if r.n < minLen || (maxLen > 0 && r.n > maxLen) {
			return false
		}
	}
	return p.strayCells() == nil
}

// noShortRuns reports whether no run is shorter than minLen and the white
// cells form one area. Runs that are too long are allowed.
func noShortRuns(p *Puzzle, minLen int) bool {
	runs := p.runs()
	if len(runs) == 0 {
		return false
	}
	for _, r := range runs {
		if r.n < minLen {
			return false
		}
	}
	return p.strayCells() == nil
}

// makePattern draws a block pattern: '#' for a black square and '.' for a
// white cell. It adds black squares one at a time (with their 180 degree
// partner when sym is set), keeping every run at least minLen long and the
// white area connected, until about frac of the cells are black. When maxLen
// is above zero it first cuts every longer run, which can add more black
// squares than the target. The count can also fall short of the target when
// the grid leaves no room for more. It retries a few hundred times before
// giving up.
func makePattern(rows, cols int, frac float64, sym bool, minLen, maxLen int, rng *rand.Rand) ([]string, bool) {
	for try := 0; try < 300; try++ {
		if out, ok := drawPattern(rows, cols, frac, sym, minLen, maxLen, rng); ok {
			return out, true
		}
	}
	return nil, false
}

// drawPattern is one try of makePattern. It fails when a run longer than
// maxLen cannot be cut without leaving a run shorter than minLen.
func drawPattern(rows, cols int, frac float64, sym bool, minLen, maxLen int, rng *rand.Rand) ([]string, bool) {
	n := rows * cols
	cells := make([]byte, n)
	for i := range cells {
		cells[i] = '.'
	}
	view := func() *Puzzle { return &Puzzle{Rows: rows, Cols: cols, Cells: string(cells)} }
	partner := func(i int) int {
		if !sym {
			return i
		}
		return (rows-1-i/cols)*cols + (cols - 1 - i%cols)
	}
	// try blacks out i and its partner, and undoes it when the shape would break.
	try := func(i int) bool {
		j := partner(i)
		if cells[i] == '#' || cells[j] == '#' {
			return false
		}
		cells[i], cells[j] = '#', '#'
		if noShortRuns(view(), minLen) {
			return true
		}
		cells[i], cells[j] = '.', '.'
		return false
	}

	// cut blacks out one cell inside some run that is too long, so that no run
	// is left short. It reports false when no run can be cut.
	cut := func() (bool, bool) {
		var cands []int
		any := false
		for _, r := range view().runs() {
			if r.n > maxLen {
				any = true
				for _, c := range r.cells() {
					cands = append(cands, c.Row*cols+c.Col)
				}
			}
		}
		if !any {
			return false, true
		}
		rng.Shuffle(len(cands), func(a, b int) { cands[a], cands[b] = cands[b], cands[a] })
		for _, i := range cands {
			if try(i) {
				return true, true
			}
		}
		return false, false
	}

	for maxLen > 0 {
		did, ok := cut()
		if !ok {
			return nil, false
		}
		if !did {
			break
		}
	}
	blocks := countBlackCells(cells)

	target := int(math.Round(frac * float64(n)))
	for fails := 0; blocks < target && fails < 20*n; {
		i := rng.IntN(n)
		add := 2
		if partner(i) == i {
			add = 1
		}
		if blocks+add > target || !try(i) {
			fails++
			continue
		}
		blocks += add
	}

	if !shapeOK(view(), minLen, maxLen) {
		return nil, false
	}
	out := make([]string, rows)
	for r := range out {
		out[r] = string(cells[r*cols : (r+1)*cols])
	}
	return out, true
}

func countBlackCells(cells []byte) int {
	n := 0
	for _, c := range cells {
		if c == '#' {
			n++
		}
	}
	return n
}
