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
	"bufio"
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

// fixtureWords reads testdata/words.txt, a small hand-made list: one word per line.
func fixtureWords(t *testing.T) *WordList {
	t.Helper()
	f, err := os.Open("testdata/words.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var es []Entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if w := strings.TrimSpace(sc.Text()); w != "" && !strings.HasPrefix(w, "#") {
			es = append(es, Entry{Word: w})
		}
	}
	l, err := NewWordList(es)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func mustValid(t *testing.T, p *Puzzle, words *WordList, r Rules) {
	t.Helper()
	if ps := Validate(p, words, r); len(ps) != 0 {
		t.Fatalf("generated puzzle is not valid: %+v\n%s", ps, strings.Join(gridRows(p), "\n"))
	}
}

func gridRows(p *Puzzle) []string {
	var out []string
	for r := 0; r < p.Rows; r++ {
		out = append(out, p.Cells[r*p.Cols:(r+1)*p.Cols])
	}
	return out
}

func TestGenerateWordSquares(t *testing.T) {
	words := fixtureWords(t)
	for _, n := range []int{3, 4, 5} {
		p, err := Generate(context.Background(), words, Options{Seed: 1, Rows: n, Cols: n})
		if err != nil {
			t.Fatalf("%dx%d: %v", n, n, err)
		}
		if strings.Contains(p.Cells, "#") {
			t.Errorf("%dx%d: a full word square has no black squares", n, n)
		}
		mustValid(t, p, words, DefaultRules())
	}
}

func TestGenerateFromPattern(t *testing.T) {
	words := fixtureWords(t)
	shape := []string{"....#", ".....", ".....", ".....", "#...."}
	p, err := Generate(context.Background(), words, Options{Seed: 2, Pattern: shape})
	if err != nil {
		t.Fatal(err)
	}
	for r, row := range shape {
		for c := range row {
			if (row[c] == '#') != (p.Cells[r*p.Cols+c] == '#') {
				t.Fatalf("black squares moved:\n%s", strings.Join(gridRows(p), "\n"))
			}
		}
	}
	mustValid(t, p, words, DefaultRules())
}

func TestGenerateIsDeterministic(t *testing.T) {
	words := fixtureWords(t)
	o := Options{Seed: 99, Rows: 5, Cols: 5}
	a, err := Generate(context.Background(), words, o)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Generate(context.Background(), words, o)
	if !reflect.DeepEqual(a, b) {
		t.Errorf("same seed and options gave different puzzles")
	}
	if a.Seed != 99 || a.Version != Version || a.WordListFingerprint != words.Fingerprint() {
		t.Errorf("puzzle should record seed, version and fingerprint, got %d %q %q", a.Seed, a.Version, a.WordListFingerprint)
	}
}

func TestGenerateTheme(t *testing.T) {
	words := fixtureWords(t)
	base, err := Generate(context.Background(), words, Options{Seed: 5, Rows: 5, Cols: 5})
	if err != nil {
		t.Fatal(err)
	}
	want := base.Slots[len(base.Slots)-1].Answer
	p, err := Generate(context.Background(), words, Options{Seed: 6, Rows: 5, Cols: 5, Theme: []string{strings.ToLower(want)}})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range p.Slots {
		found = found || s.Answer == want
	}
	if !found {
		t.Errorf("theme word %s is not in the grid:\n%s", want, strings.Join(gridRows(p), "\n"))
	}
	mustValid(t, p, words, DefaultRules())
}

func TestGenerateCommonnessLimit(t *testing.T) {
	entries := func(c int) []Entry {
		var es []Entry
		for _, w := range []string{"add", "pea", "end", "ape", "den", "dad"} {
			es = append(es, Entry{Word: w, Commonness: c})
		}
		return es
	}
	rare, _ := NewWordList(entries(3))
	two, three := 2, 3
	if _, err := Generate(context.Background(), rare, Options{Seed: 1, Rows: 3, Cols: 3, MaxCommonness: &two}); !errors.Is(err, ErrNoFill) {
		t.Errorf("limit 2 with all words at 3: err = %v, want ErrNoFill", err)
	}
	p, err := Generate(context.Background(), rare, Options{Seed: 1, Rows: 3, Cols: 3, MaxCommonness: &three})
	if err != nil {
		t.Fatalf("limit 3: %v", err)
	}
	mustValid(t, p, rare, DefaultRules())
}

func TestGenerateNoFill(t *testing.T) {
	l, _ := NewWordList([]Entry{{Word: "cat"}, {Word: "dog"}, {Word: "bird"}})
	_, err := Generate(context.Background(), l, Options{Seed: 1, Rows: 5, Cols: 5})
	if !errors.Is(err, ErrNoFill) {
		t.Errorf("err = %v, want ErrNoFill", err)
	}
}

func TestGenerateBudgetStopsTheSearch(t *testing.T) {
	words := fixtureWords(t)
	_, err := Generate(context.Background(), words, Options{Seed: 1, Rows: 5, Cols: 5, Budget: 1, Attempts: 1})
	if !errors.Is(err, ErrNoFill) {
		t.Errorf("err = %v, want ErrNoFill", err)
	}
}

func TestGenerateStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Generate(ctx, fixtureWords(t), Options{Seed: 1, Rows: 5, Cols: 5})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestGenerateRejectsBadOptions(t *testing.T) {
	words := fixtureWords(t)
	for name, o := range map[string]Options{
		"no size":             {},
		"smaller than a word": {Rows: 2, Cols: 2},
		"missing theme word":  {Rows: 3, Cols: 3, Theme: []string{"zzzzz"}},
		"uncrossed pattern":   {Pattern: []string{"...", ".#.", "..."}},
		"bad pattern cell":    {Pattern: []string{"..1", "...", "..."}},
		"fraction too big":    {Rows: 5, Cols: 5, BlockFraction: 0.9},
		"max below min":       {Rows: 5, Cols: 5, MinWordLen: 4, MaxWordLen: 3},
	} {
		if _, err := Generate(context.Background(), words, o); !errors.Is(err, ErrBadOptions) {
			t.Errorf("%s: err = %v, want ErrBadOptions", name, err)
		}
	}
	if _, err := Generate(context.Background(), nil, Options{Rows: 3, Cols: 3}); !errors.Is(err, ErrBadOptions) {
		t.Errorf("nil word list: err = %v, want ErrBadOptions", err)
	}
}
