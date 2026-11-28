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
	"reflect"
	"strings"
	"testing"
)

var square3 = []string{"ADD", "PEA", "END"}

func find(p *Puzzle, number int, d Dir) (Slot, bool) {
	for _, s := range p.Slots {
		if s.Number == number && s.Dir == d {
			return s, true
		}
	}
	return Slot{}, false
}

func TestNewPuzzleWordSquareSlots(t *testing.T) {
	p, err := NewPuzzle(square3)
	if err != nil {
		t.Fatalf("NewPuzzle: %v", err)
	}
	if p.Version != Version || p.Schema != 1 {
		t.Errorf("Version/Schema = %q/%d, want %q/1", p.Version, p.Schema, Version)
	}
	want := []struct {
		n      int
		d      Dir
		answer string
	}{{1, Across, "ADD"}, {1, Down, "APE"}, {2, Down, "DEN"}, {3, Down, "DAD"}, {4, Across, "PEA"}, {5, Across, "END"}}
	if len(p.Slots) != len(want) {
		t.Fatalf("got %d slots, want %d: %+v", len(p.Slots), len(want), p.Slots)
	}
	for i, w := range want {
		s := p.Slots[i]
		if s.Number != w.n || s.Dir != w.d || s.Answer != w.answer || s.Len != 3 {
			t.Errorf("slot %d = %+v, want %d %v %s", i, s, w.n, w.d, w.answer)
		}
	}
}

func TestNewPuzzleNumberingWithBlocks(t *testing.T) {
	p, err := NewPuzzle([]string{"ADD#ADD", "PEA#PEA", "END#END"})
	if err != nil {
		t.Fatalf("NewPuzzle: %v", err)
	}
	for _, tc := range []struct {
		n    int
		d    Dir
		r, c int
	}{{4, Across, 0, 4}, {7, Across, 1, 0}, {8, Across, 1, 4}, {10, Across, 2, 4}, {6, Down, 0, 6}} {
		s, ok := find(p, tc.n, tc.d)
		if !ok || s.Row != tc.r || s.Col != tc.c {
			t.Errorf("slot %d %v = %+v, %v; want at %d,%d", tc.n, tc.d, s, ok, tc.r, tc.c)
		}
	}
}

func TestNewPuzzleSingleCellRunsAreNotSlots(t *testing.T) {
	p, err := NewPuzzle([]string{"AB#C"})
	if err != nil {
		t.Fatalf("NewPuzzle: %v", err)
	}
	if len(p.Slots) != 1 || p.Slots[0].Answer != "AB" {
		t.Errorf("slots = %+v, want only AB", p.Slots)
	}
}

func TestNewPuzzleRejectsBadInput(t *testing.T) {
	for name, rows := range map[string][]string{
		"no rows":     nil,
		"uneven rows": {"ABC", "AB"},
		"bad letter":  {"AB1"},
		"lower case":  {"abc"},
		"empty row":   {""},
	} {
		if _, err := NewPuzzle(rows); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestPuzzleJSONRoundTrip(t *testing.T) {
	p, _ := NewPuzzle(square3)
	p.Seed = 42
	p.WordListFingerprint = "abc"
	p.Slots[0].Clue = "a clue"
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !strings.Contains(string(data), `"dir":"across"`) || !strings.Contains(string(data), `"schema":1`) {
		t.Errorf("unexpected JSON shape: %s", data)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !reflect.DeepEqual(got, p) {
		t.Errorf("round trip changed the puzzle:\n got %+v\nwant %+v", got, p)
	}
}

func TestDecodeRejectsBadPuzzles(t *testing.T) {
	good, _ := NewPuzzle(square3)
	enc := func(mod func(*Puzzle)) []byte {
		c := *good
		mod(&c)
		b, _ := json.Marshal(&c)
		return b
	}
	for name, data := range map[string][]byte{
		"not json":     []byte("{"),
		"wrong schema": enc(func(p *Puzzle) { p.Schema = 2 }),
		"short cells":  enc(func(p *Puzzle) { p.Cells = "ADD" }),
		"no version":   enc(func(p *Puzzle) { p.Version = "" }),
	} {
		if _, err := Decode(data); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
