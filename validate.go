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

import "fmt"

// ProblemKind names a rule a puzzle can break.
type ProblemKind string

// The problems Validate reports.
const (
	BadShape      ProblemKind = "bad-shape"      // cells do not fill the grid
	SlotsMismatch ProblemKind = "slots-mismatch" // Slots differ from what the cells say
	Unfilled      ProblemKind = "unfilled"       // a cell is still '.'
	TooShort      ProblemKind = "too-short"      // a run is shorter than Rules.MinWordLen
	NotAWord      ProblemKind = "not-a-word"     // a run is not in the word list
	Duplicate     ProblemKind = "duplicate"      // a word appears more than once
	Uncrossed     ProblemKind = "uncrossed"      // a white cell is in only one direction
	Disconnected  ProblemKind = "disconnected"   // white cells form more than one area
	Asymmetric    ProblemKind = "asymmetric"     // a black square has no 180 degree partner
)

// Problem is one broken rule and where it is.
type Problem struct {
	Kind    ProblemKind
	Message string
	Cells   []Cell
}

// Rules choose which rules Validate enforces. Every run of two or more
// letters must be a word from the list, whatever the rules say.
type Rules struct {
	// MinWordLen is the shortest run allowed (at least 2). Shorter runs of two
	// or more cells are reported as TooShort.
	MinWordLen int
	// FullyCrossed requires every white cell to sit in an across run and a down
	// run of two or more cells.
	FullyCrossed bool
	// Connected requires the white cells to form one area.
	Connected bool
	// Symmetric requires 180 degree rotational symmetry of the black squares.
	Symmetric bool
	// AllowDuplicates lets the same word appear more than once.
	AllowDuplicates bool
}

// DefaultRules is the dense, newspaper-style rule set: words of three or more
// letters, every white cell crossed, one connected area, no repeated word.
func DefaultRules() Rules {
	return Rules{MinWordLen: 3, FullyCrossed: true, Connected: true}
}

// Validate checks a puzzle against the word list and the rules and returns
// every problem found, in a fixed order. An empty result means the puzzle is
// valid. A run that still holds a '.' is not judged as a word; its blank
// cells are reported as Unfilled instead.
func Validate(p *Puzzle, words *WordList, r Rules) []Problem {
	if r.MinWordLen < 2 {
		r.MinWordLen = 2
	}
	if p.Rows <= 0 || p.Cols <= 0 || len(p.Cells) != p.Rows*p.Cols {
		return []Problem{{Kind: BadShape, Message: fmt.Sprintf("%d cells do not fill a %dx%d grid", len(p.Cells), p.Rows, p.Cols)}}
	}
	var out []Problem
	runs := p.runs()

	if !sameSlots(p.Slots, p.deriveSlots()) {
		out = append(out, Problem{Kind: SlotsMismatch, Message: "slots do not match the cells"})
	}
	for i := 0; i < len(p.Cells); i++ {
		if p.Cells[i] == '.' {
			c := Cell{i / p.Cols, i % p.Cols}
			out = append(out, Problem{Kind: Unfilled, Message: fmt.Sprintf("cell %d,%d is empty", c.Row, c.Col), Cells: []Cell{c}})
		}
	}

	seen := map[string][]Cell{}
	var order []string
	for _, ru := range runs {
		if ru.n < 2 {
			continue
		}
		text := p.text(ru)
		switch {
		case ru.n < r.MinWordLen:
			out = append(out, Problem{Kind: TooShort, Message: fmt.Sprintf("%q is shorter than %d letters", text, r.MinWordLen), Cells: ru.cells()})
		case hasBlank(text):
		case !words.Contains(text):
			out = append(out, Problem{Kind: NotAWord, Message: fmt.Sprintf("%q is not in the word list", text), Cells: ru.cells()})
		default:
			if _, ok := seen[text]; !ok {
				order = append(order, text)
			}
			seen[text] = append(seen[text], ru.cells()...)
		}
	}
	if !r.AllowDuplicates {
		for _, w := range order {
			if cs := seen[w]; len(cs) > len(w) {
				out = append(out, Problem{Kind: Duplicate, Message: fmt.Sprintf("%q is used more than once", w), Cells: cs})
			}
		}
	}

	if r.FullyCrossed {
		across := map[Cell]bool{}
		down := map[Cell]bool{}
		for _, ru := range runs {
			if ru.n < 2 {
				continue
			}
			for _, c := range ru.cells() {
				if ru.dir == Across {
					across[c] = true
				} else {
					down[c] = true
				}
			}
		}
		for i := 0; i < len(p.Cells); i++ {
			c := Cell{i / p.Cols, i % p.Cols}
			if p.Cells[i] != '#' && (!across[c] || !down[c]) {
				out = append(out, Problem{Kind: Uncrossed, Message: fmt.Sprintf("cell %d,%d is not crossed by both an across and a down word", c.Row, c.Col), Cells: []Cell{c}})
			}
		}
	}

	if r.Connected {
		if cells := p.strayCells(); len(cells) > 0 {
			out = append(out, Problem{Kind: Disconnected, Message: "white cells form more than one area", Cells: cells})
		}
	}

	if r.Symmetric {
		for i := 0; i < len(p.Cells); i++ {
			if p.Cells[i] != '#' {
				continue
			}
			rr, cc := i/p.Cols, i%p.Cols
			if p.white(p.Rows-1-rr, p.Cols-1-cc) {
				out = append(out, Problem{Kind: Asymmetric, Message: fmt.Sprintf("black square %d,%d has a white partner", rr, cc), Cells: []Cell{{rr, cc}}})
			}
		}
	}
	return out
}

func hasBlank(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return true
		}
	}
	return false
}

func sameSlots(a, b []Slot) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.Number != y.Number || x.Dir != y.Dir || x.Row != y.Row || x.Col != y.Col || x.Len != y.Len || x.Answer != y.Answer {
			return false
		}
	}
	return true
}

// strayCells returns the white cells outside the largest connected area, or
// nil when the white cells are all connected.
func (p *Puzzle) strayCells() []Cell {
	comp := make([]int, len(p.Cells))
	var sizes []int
	for i := range p.Cells {
		if p.Cells[i] == '#' || comp[i] != 0 {
			continue
		}
		id := len(sizes) + 1
		size := 0
		stack := []int{i}
		comp[i] = id
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			r, c := n/p.Cols, n%p.Cols
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				rr, cc := r+d[0], c+d[1]
				if p.white(rr, cc) && comp[rr*p.Cols+cc] == 0 {
					comp[rr*p.Cols+cc] = id
					stack = append(stack, rr*p.Cols+cc)
				}
			}
		}
		sizes = append(sizes, size)
	}
	if len(sizes) <= 1 {
		return nil
	}
	main := 1
	for i, s := range sizes {
		if s > sizes[main-1] {
			main = i + 1
		}
	}
	var out []Cell
	for i, id := range comp {
		if id != 0 && id != main {
			out = append(out, Cell{i / p.Cols, i % p.Cols})
		}
	}
	return out
}
