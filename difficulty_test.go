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
	"math"
	"strings"
	"testing"
)

func TestGenerateCommonShare(t *testing.T) {
	var es []Entry
	for _, w := range []string{"add", "pea", "end", "ape", "den", "dad"} {
		es = append(es, Entry{Word: w, Commonness: 5})
	}
	for _, w := range []string{"cat", "dog", "sun", "map", "pen", "cup"} {
		es = append(es, Entry{Word: w, Commonness: 0})
	}
	l, _ := NewWordList(es)
	_, err := Generate(context.Background(), l, Options{Seed: 1, Rows: 3, Cols: 3, CommonShare: 0.5})
	if !errors.Is(err, ErrNoFill) {
		t.Errorf("the commonest half holds no word square: err = %v, want ErrNoFill", err)
	}
	p, err := Generate(context.Background(), l, Options{Seed: 1, Rows: 3, Cols: 3, CommonShare: 1})
	if err != nil {
		t.Fatalf("share 1 uses every word: %v", err)
	}
	mustValid(t, p, l, DefaultRules())
}

func TestGenerateRejectsBadCommonShare(t *testing.T) {
	for _, v := range []float64{-0.1, 1.5} {
		_, err := Generate(context.Background(), fixtureWords(t), Options{Rows: 3, Cols: 3, CommonShare: v})
		if !errors.Is(err, ErrBadOptions) {
			t.Errorf("CommonShare %v: err = %v, want ErrBadOptions", v, err)
		}
	}
}

func TestScore(t *testing.T) {
	var es []Entry
	for _, w := range []string{"add", "pea", "end", "ape"} {
		es = append(es, Entry{Word: w, Commonness: 0})
	}
	for _, w := range []string{"den", "dad"} {
		es = append(es, Entry{Word: w, Commonness: 5})
	}
	l, _ := NewWordList(es)
	p, _ := NewPuzzle(square3)
	d := Score(p, l)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if d.Rows != 3 || d.Cols != 3 || d.Blocks != 0 || d.Slots != 6 || d.LongestWord != 3 {
		t.Errorf("shape numbers wrong: %+v", d)
	}
	if !near(d.MeanCommonness, 10.0/6) || d.MaxCommonness != 5 {
		t.Errorf("commonness numbers wrong: %+v", d)
	}
	if !near(d.MeanPercentile, (2*4.0/6)/6) || !near(d.MaxPercentile, 4.0/6) {
		t.Errorf("percentile numbers wrong: %+v", d)
	}
}

func TestScoreCountsBlocksAndUnknownWords(t *testing.T) {
	l, _ := NewWordList([]Entry{{Word: "add"}})
	p, _ := NewPuzzle([]string{"ADD#", "DAD#", "ADD#"})
	d := Score(p, l)
	if d.Blocks != 3 || d.Rows != 3 || d.Cols != 4 {
		t.Errorf("got %+v", d)
	}
	if d.UnknownWords == 0 {
		t.Errorf("words missing from the list must be counted: %+v", d)
	}
}

func TestPresets(t *testing.T) {
	seen := map[string]bool{}
	prevCells := 0
	for _, pr := range Presets() {
		if pr.Name == "" || seen[pr.Name] {
			t.Errorf("preset names must be unique and set: %+v", pr)
		}
		seen[pr.Name] = true
		for _, banned := range []string{"easy", "medium", "expert", "mini", "hard"} {
			if strings.Contains(strings.ToLower(pr.Name), banned) {
				t.Errorf("preset %q should have a neutral name", pr.Name)
			}
		}
		o := pr.Options(42)
		if o.Seed != 42 || o.Rows != pr.Rows || o.Cols != pr.Cols || o.BlockFraction != pr.BlockFraction {
			t.Errorf("Options does not carry the preset: %+v", o)
		}
		if cells := pr.Rows * pr.Cols; cells <= prevCells {
			t.Errorf("presets should grow in size, %q does not", pr.Name)
		} else {
			prevCells = cells
		}
		if got, ok := PresetByName(pr.Name); !ok || got.Name != pr.Name {
			t.Errorf("PresetByName(%q) failed", pr.Name)
		}
	}
	if _, ok := PresetByName("nope"); ok {
		t.Errorf("unknown preset found")
	}
}

func TestSmallestPresetFillsFromTheFixtureList(t *testing.T) {
	words := fixtureWords(t)
	pr := Presets()[0]
	if pr.BlockFraction != 0 || pr.Rows != 5 || pr.Cols != 5 {
		t.Fatalf("the first preset should be the 5x5 full word square, got %+v", pr)
	}
	p, err := Generate(context.Background(), words, pr.Options(3))
	if err != nil {
		t.Fatal(err)
	}
	mustValid(t, p, words, DefaultRules())
}
