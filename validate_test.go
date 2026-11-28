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

import "testing"

func testWords(t *testing.T) *WordList {
	t.Helper()
	var es []Entry
	for _, w := range []string{"add", "pea", "end", "ape", "den", "dad", "cat", "are", "ten", "ant", "tea"} {
		es = append(es, Entry{Word: w})
	}
	l, err := NewWordList(es)
	if err != nil {
		t.Fatalf("word list: %v", err)
	}
	return l
}

func kinds(ps []Problem) map[ProblemKind]int {
	m := map[ProblemKind]int{}
	for _, p := range ps {
		m[p.Kind]++
	}
	return m
}

func validate(t *testing.T, rows []string, r Rules) []Problem {
	t.Helper()
	p, err := NewPuzzle(rows)
	if err != nil {
		t.Fatalf("NewPuzzle: %v", err)
	}
	return Validate(p, testWords(t), r)
}

func TestValidateWordSquareIsClean(t *testing.T) {
	if ps := validate(t, square3, DefaultRules()); len(ps) != 0 {
		t.Fatalf("a 3x3 word square should be valid, got %+v", ps)
	}
}

func TestValidateNotAWord(t *testing.T) {
	ps := validate(t, []string{"ADD", "PEA", "ENT"}, DefaultRules())
	if kinds(ps)[NotAWord] != 2 {
		t.Fatalf("want 2 NotAWord (ENT and DAT), got %+v", ps)
	}
	for _, p := range ps {
		if p.Kind == NotAWord && len(p.Cells) != 3 {
			t.Errorf("NotAWord should list the run's 3 cells, got %+v", p.Cells)
		}
	}
}

func TestValidateUncrossedCell(t *testing.T) {
	ps := validate(t, []string{"CAT", "A#E", "TEN"}, DefaultRules())
	if kinds(ps)[Uncrossed] != 4 {
		t.Fatalf("want 4 Uncrossed cells (0,1 1,0 1,2 2,1), got %+v", ps)
	}
	loose := DefaultRules()
	loose.FullyCrossed = false
	if k := kinds(validate(t, []string{"CAT", "A#E", "TEN"}, loose)); k[Uncrossed] != 0 {
		t.Errorf("FullyCrossed=false must not report Uncrossed, got %v", k)
	}
}

func TestValidateTooShort(t *testing.T) {
	rows := []string{"AN#", "N##"}
	if k := kinds(validate(t, rows, DefaultRules())); k[TooShort] != 2 {
		t.Errorf("want 2 TooShort runs under MinWordLen 3, got %v", k)
	}
	r := DefaultRules()
	r.MinWordLen = 2
	if k := kinds(validate(t, rows, r)); k[TooShort] != 0 {
		t.Errorf("MinWordLen 2 must accept 2-letter runs, got %v", k)
	}
}

func TestValidateDisconnected(t *testing.T) {
	rows := []string{"ADD#ADD", "PEA#PEA", "END#END"}
	if k := kinds(validate(t, rows, DefaultRules())); k[Disconnected] != 1 {
		t.Errorf("want 1 Disconnected, got %v", k)
	}
	r := DefaultRules()
	r.Connected = false
	if k := kinds(validate(t, rows, r)); k[Disconnected] != 0 {
		t.Errorf("Connected=false must not report, got %v", k)
	}
}

func TestValidateDuplicates(t *testing.T) {
	rows := []string{"CAT", "ARE", "TEN"}
	if k := kinds(validate(t, rows, DefaultRules())); k[Duplicate] != 3 {
		t.Errorf("a symmetric square repeats each word across and down: want 3 Duplicate, got %v", k)
	}
	r := DefaultRules()
	r.AllowDuplicates = true
	if k := kinds(validate(t, rows, r)); k[Duplicate] != 0 {
		t.Errorf("AllowDuplicates must not report, got %v", k)
	}
}

func TestValidateUnfilled(t *testing.T) {
	ps := validate(t, []string{"ADD", "P.A", "END"}, DefaultRules())
	if kinds(ps)[Unfilled] != 1 {
		t.Fatalf("want 1 Unfilled, got %+v", ps)
	}
	if kinds(ps)[NotAWord] != 0 {
		t.Errorf("runs with a blank are not judged as words, got %+v", ps)
	}
}

func TestValidateSymmetry(t *testing.T) {
	r := DefaultRules()
	r.Symmetric = true
	asym := []string{"ADDA#", "PEAXX", "ENDXX"}
	if k := kinds(validate(t, asym, r)); k[Asymmetric] != 1 {
		t.Errorf("want 1 Asymmetric, got %v", k)
	}
	if k := kinds(validate(t, square3, r)); k[Asymmetric] != 0 {
		t.Errorf("a grid with no black squares is symmetric, got %v", k)
	}
	if k := kinds(validate(t, []string{"#ADD", "PEA#", "END#"}, r)); k[Asymmetric] != 1 {
		t.Errorf("the black square at 1,3 has a white partner at 1,0, got %v", k)
	}
}

func TestValidateSlotsMismatch(t *testing.T) {
	p, _ := NewPuzzle(square3)
	p.Slots[0].Answer = "XXX"
	if k := kinds(Validate(p, testWords(t), DefaultRules())); k[SlotsMismatch] != 1 {
		t.Errorf("want 1 SlotsMismatch, got %v", k)
	}
}

func TestValidateNilWordList(t *testing.T) {
	p, _ := NewPuzzle(square3)
	if k := kinds(Validate(p, nil, DefaultRules())); k[NotAWord] != 6 {
		t.Errorf("a nil word list holds no words, so all 6 runs are NotAWord, got %v", k)
	}
}
