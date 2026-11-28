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
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// cornerWords fill only the 5x5 shape with two black corners, never a full square.
func cornerWords(t *testing.T) *WordList {
	t.Helper()
	var es []Entry
	for _, w := range strings.Fields("PURE PALE USUAL RINSE EDGES ASIDE EELS LUNGE EASEL LESS") {
		es = append(es, Entry{Word: w})
	}
	l, err := NewWordList(es)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestDensityTargetMet(t *testing.T) {
	words := fixtureWords(t)
	p, err := Generate(context.Background(), words, Options{Seed: 1, Rows: 5, Cols: 5, Symmetric: true, Density: 1, BlockFraction: 0.2})
	if err != nil {
		t.Fatal(err)
	}
	if p.Density != 1 || p.DensityTarget != 1 || strings.Contains(p.Cells, "#") {
		t.Errorf("a full square exists in the list, so the densest shape should win: density %v target %v\n%s",
			p.Density, p.DensityTarget, strings.Join(gridRows(p), "\n"))
	}
	mustValid(t, p, words, DefaultRules())
}

func TestDensityTargetMissedStillValid(t *testing.T) {
	words := cornerWords(t)
	o := Options{Seed: 1, Rows: 5, Cols: 5, Symmetric: true, Density: 1, BlockFraction: 0.08}
	p, err := Generate(context.Background(), words, o)
	if err != nil {
		t.Fatalf("a missed target is not an error: %v", err)
	}
	if p.DensityTarget != 1 || p.Density >= 1 || p.Density < 0.9 {
		t.Errorf("want density 0.92 against target 1, got %v and %v", p.Density, p.DensityTarget)
	}
	rules := DefaultRules()
	rules.Symmetric = true
	mustValid(t, p, words, rules)
	again, _ := Generate(context.Background(), words, o)
	if !reflect.DeepEqual(p, again) {
		t.Errorf("same seed and options gave a different puzzle")
	}
}

func TestStrictDensity(t *testing.T) {
	words := cornerWords(t)
	_, err := Generate(context.Background(), words, Options{Seed: 1, Rows: 5, Cols: 5, Symmetric: true, Density: 1, BlockFraction: 0.08, StrictDensity: true})
	if !errors.Is(err, ErrNoFill) {
		t.Errorf("strict mode draws only the densest shape, which this list cannot fill: err = %v, want ErrNoFill", err)
	}
	shape := []string{"....#", ".....", ".....", ".....", "#...."}
	_, err = Generate(context.Background(), words, Options{Seed: 1, Pattern: shape, Density: 1, StrictDensity: true})
	if !errors.Is(err, ErrDensityNotMet) {
		t.Errorf("a fixed pattern below the target: err = %v, want ErrDensityNotMet", err)
	}
	p, err := Generate(context.Background(), words, Options{Seed: 1, Pattern: shape, Density: 0.9, StrictDensity: true})
	if err != nil || p.Density != 0.92 {
		t.Errorf("a pattern at or above the target is fine: %v %v", p, err)
	}
}

func TestDensityReportedWithoutTarget(t *testing.T) {
	p, err := Generate(context.Background(), cornerWords(t), Options{Seed: 1, Pattern: []string{"....#", ".....", ".....", ".....", "#...."}})
	if err != nil {
		t.Fatal(err)
	}
	if p.Density != 0.92 || p.DensityTarget != 0 {
		t.Errorf("want density 0.92 and no target, got %v and %v", p.Density, p.DensityTarget)
	}
	data, _ := json.Marshal(p)
	if !strings.Contains(string(data), `"density":0.92`) || strings.Contains(string(data), "densityTarget") {
		t.Errorf("JSON should carry the density and omit an unset target: %s", data)
	}
}

func TestRejectsBadDensity(t *testing.T) {
	for _, v := range []float64{0.3, 1.2, -1} {
		if _, err := Generate(context.Background(), fixtureWords(t), Options{Rows: 5, Cols: 5, Density: v}); !errors.Is(err, ErrBadOptions) {
			t.Errorf("Density %v: err = %v, want ErrBadOptions", v, err)
		}
	}
}

func TestBlockFractionRelaxesTowardTheCap(t *testing.T) {
	o := Options{Density: 0.9, BlockFraction: 0.2, Attempts: 5}
	want := []float64{0.1, 0.125, 0.15, 0.175, 0.2}
	for i, w := range want {
		if got := o.blockFraction(i); got < w-1e-9 || got > w+1e-9 {
			t.Errorf("attempt %d: %v, want %v", i, got, w)
		}
	}
	o.StrictDensity = true
	if got := o.blockFraction(4); got < 0.1-1e-9 || got > 0.1+1e-9 {
		t.Errorf("strict mode must not relax, got %v", got)
	}
	if got := (&Options{BlockFraction: 0.18, Attempts: 5}).blockFraction(3); got != 0.18 {
		t.Errorf("without a target the fraction is BlockFraction, got %v", got)
	}
}
