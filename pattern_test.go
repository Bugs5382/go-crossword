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
	"reflect"
	"strings"
	"testing"
)

func countBlocks(rows []string) int {
	n := 0
	for _, r := range rows {
		n += strings.Count(r, "#")
	}
	return n
}

func TestMakePatternIsValidAndDense(t *testing.T) {
	for _, tc := range []struct {
		rows, cols int
		frac       float64
		sym        bool
	}{{5, 5, 0, false}, {9, 9, 0.18, true}, {13, 13, 0.17, true}, {7, 11, 0.2, false}, {15, 15, 0.17, true}} {
		for seed := uint64(1); seed <= 20; seed++ {
			rows, ok := makePattern(tc.rows, tc.cols, tc.frac, tc.sym, 3, 0, newRNG(seed))
			if !ok {
				t.Fatalf("%+v seed %d: no pattern", tc, seed)
			}
			p, err := NewPuzzle(rows)
			if err != nil {
				t.Fatalf("%+v seed %d: %v", tc, seed, err)
			}
			if !shapeOK(p, 3, 0) {
				t.Fatalf("%+v seed %d: shape breaks the rules:\n%s", tc, seed, strings.Join(rows, "\n"))
			}
			if tc.sym && !symmetricShape(rows) {
				t.Errorf("%+v seed %d: not symmetric:\n%s", tc, seed, strings.Join(rows, "\n"))
			}
			target := int(math.Round(tc.frac * float64(tc.rows*tc.cols)))
			if got := countBlocks(rows); got > target || got < target/2 {
				t.Errorf("%+v seed %d: %d blocks, want between %d and %d", tc, seed, got, target/2, target)
			}
		}
	}
}

func TestMakePatternDeterministic(t *testing.T) {
	a, _ := makePattern(13, 13, 0.17, true, 3, 0, newRNG(7))
	b, _ := makePattern(13, 13, 0.17, true, 3, 0, newRNG(7))
	c, _ := makePattern(13, 13, 0.17, true, 3, 0, newRNG(8))
	if !reflect.DeepEqual(a, b) {
		t.Errorf("same seed gave different patterns")
	}
	if reflect.DeepEqual(a, c) {
		t.Errorf("different seeds gave the same pattern")
	}
}

func TestMakePatternHonoursMaxLen(t *testing.T) {
	rows, ok := makePattern(9, 9, 0.1, false, 3, 5, newRNG(3))
	if !ok {
		t.Fatal("no pattern")
	}
	p, _ := NewPuzzle(rows)
	if !shapeOK(p, 3, 5) {
		t.Errorf("a run is longer than 5:\n%s", strings.Join(rows, "\n"))
	}
}

func TestShapeOKRejects(t *testing.T) {
	for name, rows := range map[string][]string{
		"uncrossed cell": {"...", ".#.", "..."},
		"short run":      {"..#", "..#", "###"},
		"two areas":      {"...#...", "...#...", "...#..."},
		"one white cell": {"#.#"},
	} {
		p, err := NewPuzzle(rows)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if shapeOK(p, 3, 0) {
			t.Errorf("%s: shapeOK accepted it", name)
		}
	}
}
