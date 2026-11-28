package crossword_test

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
	"strings"
	"testing"

	crossword "github.com/Bugs5382/go-crossword"
)

func square(t *testing.T) *crossword.Puzzle {
	t.Helper()
	p, err := crossword.NewPuzzle([]string{"ADD", "PEA", "END"})
	if err != nil {
		t.Fatal(err)
	}
	p.Seed = 99
	return p
}

func TestSlotKey(t *testing.T) {
	p := square(t)
	got := map[crossword.SlotKey]bool{}
	for _, s := range p.Slots {
		got[s.Key()] = true
	}
	for _, k := range []crossword.SlotKey{"1A", "1D", "2D", "3D", "4A", "5A"} {
		if !got[k] {
			t.Errorf("missing key %s in %v", k, got)
		}
	}
	if len(got) != len(p.Slots) {
		t.Errorf("keys are not unique: %v", got)
	}
}

func TestUnclued(t *testing.T) {
	p := square(t)
	if n := len(p.Unclued()); n != len(p.Slots) {
		t.Fatalf("new puzzle: %d unclued, want %d", n, len(p.Slots))
	}
	q, err := p.WithClues(map[crossword.SlotKey]string{"1A": "  Sum  "})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(q.Unclued()); n != len(p.Slots)-1 {
		t.Errorf("after one clue: %d unclued, want %d", n, len(p.Slots)-1)
	}
	for _, s := range q.Unclued() {
		if s.Key() == "1A" {
			t.Error("1A is still listed as unclued")
		}
	}
}

func TestWithCluesDoesNotChangeTheReceiver(t *testing.T) {
	p := square(t)
	q, err := p.WithClues(map[crossword.SlotKey]string{"1A": "Sum", "1D": "Pod fruit"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Unclued()) != len(p.Slots) {
		t.Error("receiver was changed")
	}
	if q.Slots[0].Clue != "Sum" {
		t.Errorf("clue = %q, want trimmed %q", q.Slots[0].Clue, "Sum")
	}
}

func TestWithCluesRejectsBadInput(t *testing.T) {
	p := square(t)
	for name, m := range map[string]map[crossword.SlotKey]string{
		"unknown slot": {"9A": "x"},
		"bad key":      {"A1": "x"},
		"blank clue":   {"1A": "   "},
	} {
		if _, err := p.WithClues(m); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestWithListClues(t *testing.T) {
	p := square(t)
	words, _ := crossword.NewWordList([]crossword.Entry{
		{Word: "add", Clue: "Total"}, {Word: "pea", Clue: "Pod seed"}, {Word: "end"},
	})
	q := p.WithListClues(words)
	if len(p.Unclued()) != len(p.Slots) {
		t.Error("receiver was changed")
	}
	left := map[string]bool{}
	for _, s := range q.Unclued() {
		left[s.Answer] = true
	}
	if left["ADD"] || left["PEA"] {
		t.Errorf("ADD and PEA should be clued, unclued: %v", left)
	}
	if !left["END"] {
		t.Error("END has no clue in the list and must stay unclued")
	}
	// A clue the caller already set is kept.
	r, _ := p.WithClues(map[crossword.SlotKey]string{"1A": "Mine"})
	if got := r.WithListClues(words).Slots[0].Clue; got != "Mine" {
		t.Errorf("existing clue overwritten: %q", got)
	}
}

func TestPublicViewHasNoLetters(t *testing.T) {
	p := square(t)
	p, _ = p.WithClues(map[crossword.SlotKey]string{"1A": "Sum"})
	v := p.PublicView()
	if v.Rows != 3 || v.Cols != 3 || len(v.Slots) != len(p.Slots) {
		t.Fatalf("shape lost: %+v", v)
	}
	if strings.Trim(v.Cells, "#.") != "" {
		t.Errorf("cells hold a letter: %q", v.Cells)
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"answer", "seed", "wordListFingerprint", "version"} {
		if _, ok := m[banned]; ok {
			t.Errorf("public view carries %q", banned)
		}
	}
	for _, s := range p.Slots {
		if strings.Contains(string(b), `"`+s.Answer+`"`) {
			t.Errorf("answer %s appears in the view", s.Answer)
		}
	}
	if v.Slots[0].Clue != "Sum" || v.Slots[0].Number != 1 || v.Slots[0].Len != 3 {
		t.Errorf("first slot = %+v", v.Slots[0])
	}
}

func TestPublicViewKeepsBlackSquares(t *testing.T) {
	p, err := crossword.NewPuzzle([]string{"AB#", "CD#"})
	if err != nil {
		t.Fatal(err)
	}
	if got := p.PublicView().Cells; got != "..#..#" {
		t.Errorf("cells = %q", got)
	}
}

func TestCheck(t *testing.T) {
	p := square(t) // ADDPEAEND
	cases := []struct {
		name, filled           string
		complete, correct      bool
		wrong, empty           int
		wantWrongRow, wantCol0 int
	}{
		{"solved", "ADDPEAEND", true, true, 0, 0, -1, -1},
		{"lower case is read as upper", "addpeaend", true, true, 0, 0, -1, -1},
		{"one wrong", "ADDPEAENT", true, false, 1, 0, 2, 2},
		{"empty cells are not wrong", "AD.PEA.ND", false, false, 0, 2, -1, -1},
		{"empty and wrong", "AD.PEA.NT", false, false, 1, 2, 2, 2},
		{"space is empty", "AD PEA ND", false, false, 0, 2, -1, -1},
	}
	for _, c := range cases {
		res, err := crossword.Check(p, c.filled)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if res.Complete != c.complete || res.Correct != c.correct || len(res.Wrong) != c.wrong || len(res.Empty) != c.empty {
			t.Errorf("%s: %+v", c.name, res)
		}
		if c.wrong == 1 && res.Wrong[0] != (crossword.Cell{Row: c.wantWrongRow, Col: c.wantCol0}) {
			t.Errorf("%s: wrong cell %v", c.name, res.Wrong[0])
		}
	}
}

func TestCheckSkipsBlackSquares(t *testing.T) {
	p, _ := crossword.NewPuzzle([]string{"AB#", "CD#"})
	for _, filled := range []string{"ABXCDX", "AB#CD#", "AB.CD."} {
		res, err := crossword.Check(p, filled)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Correct {
			t.Errorf("%q: black cell content must be ignored, got %+v", filled, res)
		}
	}
}

func TestCheckRejectsBadInput(t *testing.T) {
	p := square(t)
	for _, filled := range []string{"", "ADDPEAEN", "ADDPEAENDD", "AD1PEAEND"} {
		if _, err := crossword.Check(p, filled); err == nil {
			t.Errorf("%q: want an error", filled)
		}
	}
}

func TestCheckNeverCountsAnUnfilledSolution(t *testing.T) {
	// A puzzle whose own cells are not filled has no answer to check against.
	p, _ := crossword.NewPuzzle([]string{"A.", ".B"})
	if _, err := crossword.Check(p, "AB.."); err == nil {
		t.Error("want an error for a puzzle with no solution")
	}
}
