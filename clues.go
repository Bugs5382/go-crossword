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
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SlotKey names a slot by its number and direction, such as "12A" or "3D".
type SlotKey string

// Key returns the slot's key.
func (s Slot) Key() SlotKey {
	d := "A"
	if s.Dir == Down {
		d = "D"
	}
	return SlotKey(strconv.Itoa(s.Number) + d)
}

func parseSlotKey(k SlotKey) error {
	s := string(k)
	if len(s) < 2 || (s[len(s)-1] != 'A' && s[len(s)-1] != 'D') {
		return fmt.Errorf("crossword: %q is not a slot key such as \"12A\" or \"3D\"", s)
	}
	if n, err := strconv.Atoi(s[:len(s)-1]); err != nil || n < 1 {
		return fmt.Errorf("crossword: %q is not a slot key such as \"12A\" or \"3D\"", s)
	}
	return nil
}

// Unclued returns the slots that still have no clue, in clue order.
func (p *Puzzle) Unclued() []Slot {
	var out []Slot
	for _, s := range p.Slots {
		if strings.TrimSpace(s.Clue) == "" {
			out = append(out, s)
		}
	}
	return out
}

func (p *Puzzle) clone() *Puzzle {
	q := *p
	q.Slots = append([]Slot(nil), p.Slots...)
	return &q
}

// WithClues returns a copy of the puzzle with the given clues set, keyed by
// slot. Space around a clue is trimmed. It fails, and returns no puzzle, when
// a key is malformed or names no slot, or when a clue is blank. The receiver
// is not changed.
func (p *Puzzle) WithClues(clues map[SlotKey]string) (*Puzzle, error) {
	index := make(map[SlotKey]int, len(p.Slots))
	for i, s := range p.Slots {
		index[s.Key()] = i
	}
	q := p.clone()
	for k, c := range clues {
		if err := parseSlotKey(k); err != nil {
			return nil, err
		}
		i, ok := index[k]
		if !ok {
			return nil, fmt.Errorf("crossword: the puzzle has no slot %s", k)
		}
		c = strings.TrimSpace(c)
		if c == "" {
			return nil, fmt.Errorf("crossword: the clue for %s is blank", k)
		}
		q.Slots[i].Clue = c
	}
	return q, nil
}

// WithListClues returns a copy of the puzzle in which every slot that has no
// clue takes the clue its answer has in the word list. A slot whose word has
// no clue there stays unclued, and a clue that is already set is kept.
func (p *Puzzle) WithListClues(l *WordList) *Puzzle {
	q := p.clone()
	for i, s := range q.Slots {
		if strings.TrimSpace(s.Clue) != "" {
			continue
		}
		if e, ok := l.Lookup(s.Answer); ok {
			q.Slots[i].Clue = strings.TrimSpace(e.Clue)
		}
	}
	return q
}

// PublicSlot is a slot as a player sees it: no answer.
type PublicSlot struct {
	Number int    `json:"number"`
	Dir    Dir    `json:"dir"`
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Len    int    `json:"len"`
	Clue   string `json:"clue,omitempty"`
}

// PublicPuzzle is what a client may be given. It holds the shape, the numbers,
// the lengths and the clues, and never a letter. It carries no seed, version
// or word-list fingerprint either, because with those a reader could make the
// grid again.
type PublicPuzzle struct {
	Rows int `json:"rows"`
	Cols int `json:"cols"`
	// Cells is row-major: '#' for a black square, '.' for a white one.
	Cells string       `json:"cells"`
	Slots []PublicSlot `json:"slots"`
}

// PublicView returns the puzzle without its answers, for a player.
func (p *Puzzle) PublicView() PublicPuzzle {
	cells := []byte(p.Cells)
	for i, c := range cells {
		if c != '#' {
			cells[i] = '.'
		}
	}
	v := PublicPuzzle{Rows: p.Rows, Cols: p.Cols, Cells: string(cells), Slots: make([]PublicSlot, len(p.Slots))}
	for i, s := range p.Slots {
		v.Slots[i] = PublicSlot{Number: s.Number, Dir: s.Dir, Row: s.Row, Col: s.Col, Len: s.Len, Clue: s.Clue}
	}
	return v
}

// Result is the outcome of Check.
type Result struct {
	// Complete is true when every white cell holds a letter.
	Complete bool `json:"complete"`
	// Correct is true when the grid is complete and every letter is right.
	Correct bool `json:"correct"`
	// Wrong lists the cells whose letter differs from the answer.
	Wrong []Cell `json:"wrong,omitempty"`
	// Empty lists the white cells with no letter yet.
	Empty []Cell `json:"empty,omitempty"`
}

// Check compares a player's grid with the puzzle's answers. filled is
// row-major with one byte per cell: a letter, or '.', ' ' or '_' for an empty
// cell. Letters may be lower case. Black squares are skipped, whatever filled
// holds there. An error means filled is not a grid of this puzzle's size or
// holds another character, or that the puzzle itself has no full solution.
func Check(p *Puzzle, filled string) (Result, error) {
	if len(filled) != len(p.Cells) {
		return Result{}, fmt.Errorf("crossword: grid has %d cells, want %d", len(filled), len(p.Cells))
	}
	if strings.IndexByte(p.Cells, '.') >= 0 {
		return Result{}, errors.New("crossword: the puzzle has no full solution to check against")
	}
	var res Result
	for i := 0; i < len(p.Cells); i++ {
		want := p.Cells[i]
		if want == '#' {
			continue
		}
		cell := Cell{Row: i / p.Cols, Col: i % p.Cols}
		got := filled[i]
		switch {
		case got == '.' || got == ' ' || got == '_':
			res.Empty = append(res.Empty, cell)
			continue
		case got >= 'a' && got <= 'z':
			got -= 'a' - 'A'
		case got < 'A' || got > 'Z':
			return Result{}, fmt.Errorf("crossword: cell %d is %q, want a letter or an empty mark", i, got)
		}
		if got != want {
			res.Wrong = append(res.Wrong, cell)
		}
	}
	res.Complete = len(res.Empty) == 0
	res.Correct = res.Complete && len(res.Wrong) == 0
	return res, nil
}
