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
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// Dir is the direction of a slot.
type Dir int

// Slot directions.
const (
	Across Dir = iota
	Down
)

func (d Dir) String() string {
	if d == Down {
		return "down"
	}
	return "across"
}

// MarshalText writes "across" or "down".
func (d Dir) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText reads "across" or "down".
func (d *Dir) UnmarshalText(b []byte) error {
	switch string(b) {
	case "across":
		*d = Across
	case "down":
		*d = Down
	default:
		return fmt.Errorf("crossword: unknown direction %q", b)
	}
	return nil
}

// Cell is a position in the grid.
type Cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// Slot is one run of two or more cells that holds an answer.
type Slot struct {
	Number int    `json:"number"`
	Dir    Dir    `json:"dir"`
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Len    int    `json:"len"`
	Answer string `json:"answer"`
	// Clue is supplied by the caller; the generator never writes it.
	Clue string `json:"clue,omitempty"`
}

// Puzzle is a grid and its slots. Cells is row-major: a letter A to Z, '#'
// for a black square, or '.' for a cell not filled yet.
type Puzzle struct {
	Schema              int    `json:"schema"`
	Version             string `json:"version"`
	Seed                uint64 `json:"seed,string"`
	Rows                int    `json:"rows"`
	Cols                int    `json:"cols"`
	Cells               string `json:"cells"`
	Slots               []Slot `json:"slots"`
	WordListFingerprint string `json:"wordListFingerprint,omitempty"`
	// Density is the share of cells that are white. DensityTarget is the
	// target the caller asked for, or zero.
	Density       float64 `json:"density"`
	DensityTarget float64 `json:"densityTarget,omitempty"`
}

// NewPuzzle builds a puzzle from rows of equal length and numbers its slots.
// Each cell is a letter A to Z, '#' or '.'.
func NewPuzzle(rows []string) (*Puzzle, error) {
	if len(rows) == 0 || len(rows[0]) == 0 {
		return nil, errors.New("crossword: grid has no cells")
	}
	cols := len(rows[0])
	cells := make([]byte, 0, len(rows)*cols)
	for i, r := range rows {
		if len(r) != cols {
			return nil, fmt.Errorf("crossword: row %d has %d cells, want %d", i, len(r), cols)
		}
		cells = append(cells, r...)
	}
	p := &Puzzle{Schema: SchemaVersion, Version: Version, Rows: len(rows), Cols: cols, Cells: string(cells)}
	if err := p.checkCells(); err != nil {
		return nil, err
	}
	p.Slots = p.deriveSlots()
	p.Density = p.whiteShare()
	return p, nil
}

// Decode reads a puzzle from its JSON form and checks its shape. It does not
// check that the words are real; use Validate for that.
func Decode(data []byte) (*Puzzle, error) {
	var p Puzzle
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("crossword: decode: %w", err)
	}
	if p.Schema != SchemaVersion {
		return nil, fmt.Errorf("crossword: schema %d is not supported, want %d", p.Schema, SchemaVersion)
	}
	if p.Version == "" {
		return nil, errors.New("crossword: puzzle has no generator version")
	}
	if err := p.checkCells(); err != nil {
		return nil, err
	}
	return &p, nil
}

func (p *Puzzle) checkCells() error {
	if p.Rows <= 0 || p.Cols <= 0 || len(p.Cells) != p.Rows*p.Cols {
		return fmt.Errorf("crossword: %d cells do not fill a %dx%d grid", len(p.Cells), p.Rows, p.Cols)
	}
	for i := 0; i < len(p.Cells); i++ {
		c := p.Cells[i]
		if c != '#' && c != '.' && (c < 'A' || c > 'Z') {
			return fmt.Errorf("crossword: cell %d is %q, want A to Z, '#' or '.'", i, c)
		}
	}
	return nil
}

func (p *Puzzle) whiteShare() float64 {
	black := 0
	for i := 0; i < len(p.Cells); i++ {
		if p.Cells[i] == '#' {
			black++
		}
	}
	return 1 - float64(black)/float64(len(p.Cells))
}

func (p *Puzzle) white(r, c int) bool {
	return r >= 0 && r < p.Rows && c >= 0 && c < p.Cols && p.Cells[r*p.Cols+c] != '#'
}

// run is a maximal line of white cells.
type run struct {
	dir      Dir
	row, col int
	n        int
}

func (p *Puzzle) text(r run) string {
	b := make([]byte, r.n)
	for i := 0; i < r.n; i++ {
		rr, cc := r.row, r.col
		if r.dir == Across {
			cc += i
		} else {
			rr += i
		}
		b[i] = p.Cells[rr*p.Cols+cc]
	}
	return string(b)
}

func (r run) cells() []Cell {
	out := make([]Cell, r.n)
	for i := range out {
		out[i] = Cell{r.row, r.col}
		if r.dir == Across {
			out[i].Col += i
		} else {
			out[i].Row += i
		}
	}
	return out
}

// runs returns every maximal run, of any length, across first then down, each
// in row-major order.
func (p *Puzzle) runs() []run {
	var out []run
	for r := 0; r < p.Rows; r++ {
		for c := 0; c < p.Cols; c++ {
			if p.white(r, c) && !p.white(r, c-1) {
				n := 1
				for p.white(r, c+n) {
					n++
				}
				out = append(out, run{Across, r, c, n})
			}
		}
	}
	for r := 0; r < p.Rows; r++ {
		for c := 0; c < p.Cols; c++ {
			if p.white(r, c) && !p.white(r-1, c) {
				n := 1
				for p.white(r+n, c) {
					n++
				}
				out = append(out, run{Down, r, c, n})
			}
		}
	}
	return out
}

// deriveSlots lists the runs of two or more cells, numbered in row-major
// order, a number going to every cell where a slot starts.
func (p *Puzzle) deriveSlots() []Slot {
	var slots []Slot
	for _, r := range p.runs() {
		if r.n >= 2 {
			slots = append(slots, Slot{Dir: r.dir, Row: r.row, Col: r.col, Len: r.n, Answer: p.text(r)})
		}
	}
	starts := map[[2]int]bool{}
	for _, s := range slots {
		starts[[2]int{s.Row, s.Col}] = true
	}
	number := map[[2]int]int{}
	next := 0
	for r := 0; r < p.Rows; r++ {
		for c := 0; c < p.Cols; c++ {
			if starts[[2]int{r, c}] {
				next++
				number[[2]int{r, c}] = next
			}
		}
	}
	for i := range slots {
		slots[i].Number = number[[2]int{slots[i].Row, slots[i].Col}]
	}
	sortSlots(slots)
	return slots
}

func sortSlots(s []Slot) {
	sort.Slice(s, func(i, j int) bool { return lessSlot(s[i], s[j]) })
}

func lessSlot(a, b Slot) bool {
	if a.Number != b.Number {
		return a.Number < b.Number
	}
	return a.Dir < b.Dir
}
