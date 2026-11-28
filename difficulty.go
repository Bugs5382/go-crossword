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

import "sort"

// Difficulty describes how hard a puzzle is likely to be, from its size, how
// dense it is and how common its words are. The numbers use the caller's own
// commonness scale; the percentiles do not depend on it.
type Difficulty struct {
	Rows, Cols int
	// Blocks is the count of black squares; Density the share of white cells.
	Blocks  int
	Density float64
	// Slots is how many words the grid holds and LongestWord the longest.
	Slots, LongestWord int
	// MeanCommonness and MaxCommonness cover the words found in the list.
	MeanCommonness float64
	MaxCommonness  int
	// A word's percentile is the share of the list that is strictly more
	// common than it: 0 for the commonest words, near 1 for the rarest.
	MeanPercentile, MaxPercentile float64
	// UnknownWords counts answers that are not in the list; they are left out
	// of the commonness numbers.
	UnknownWords int
}

// Score measures a puzzle against the list it was made from.
func Score(p *Puzzle, words *WordList) Difficulty {
	d := Difficulty{Rows: p.Rows, Cols: p.Cols, Slots: len(p.Slots), Density: p.whiteShare()}
	for i := 0; i < len(p.Cells); i++ {
		if p.Cells[i] == '#' {
			d.Blocks++
		}
	}
	var all []int
	if words != nil {
		for _, e := range words.sorted() {
			all = append(all, e.Commonness)
		}
	}
	known := 0
	for _, s := range p.Slots {
		if s.Len > d.LongestWord {
			d.LongestWord = s.Len
		}
		e, ok := words.Lookup(s.Answer)
		if !ok {
			d.UnknownWords++
			continue
		}
		known++
		d.MeanCommonness += float64(e.Commonness)
		if e.Commonness > d.MaxCommonness {
			d.MaxCommonness = e.Commonness
		}
		pct := float64(sort.SearchInts(all, e.Commonness)) / float64(len(all))
		d.MeanPercentile += pct
		if pct > d.MaxPercentile {
			d.MaxPercentile = pct
		}
	}
	if known > 0 {
		d.MeanCommonness /= float64(known)
		d.MeanPercentile /= float64(known)
	}
	return d
}

// Preset is a named combination of the difficulty knobs: size, density and how
// common the words must be. The names say nothing about skill; a caller maps
// its own labels onto presets, or builds Options directly.
type Preset struct {
	Name       string
	Rows, Cols int
	// Density is the target share of white cells; BlockFraction is the most
	// black the generator may fall back to (see Options).
	Density       float64
	BlockFraction float64
	Symmetric     bool
	MinWordLen    int
	MaxWordLen    int
	// CommonShare keeps only the commonest share of the word list.
	CommonShare float64
}

// Options turns the preset into generator options for one seed.
func (p Preset) Options(seed uint64) Options {
	return Options{
		Seed: seed, Rows: p.Rows, Cols: p.Cols,
		Density: p.Density, BlockFraction: p.BlockFraction, Symmetric: p.Symmetric,
		MinWordLen: p.MinWordLen, MaxWordLen: p.MaxWordLen, CommonShare: p.CommonShare,
	}
}

// Presets lists the presets from the smallest grid to the largest.
func Presets() []Preset {
	return []Preset{
		{Name: "tiny", Rows: 5, Cols: 5, Density: 1, MinWordLen: 3, MaxWordLen: 5, CommonShare: 0.3},
		{Name: "small", Rows: 9, Cols: 9, Density: 0.85, BlockFraction: 0.18, Symmetric: true, MinWordLen: 3, CommonShare: 0.4},
		{Name: "large", Rows: 13, Cols: 13, Density: 0.85, BlockFraction: 0.18, Symmetric: true, MinWordLen: 3, MaxWordLen: 10, CommonShare: 0.6},
		{Name: "huge", Rows: 15, Cols: 15, Density: 0.85, BlockFraction: 0.18, Symmetric: true, MinWordLen: 3, MaxWordLen: 11, CommonShare: 0.8},
	}
}

// PresetByName finds a preset in Presets.
func PresetByName(name string) (Preset, bool) {
	for _, p := range Presets() {
		if p.Name == name {
			return p, true
		}
	}
	return Preset{}, false
}
