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
	"reflect"
	"testing"
)

func TestNewWordListNormalises(t *testing.T) {
	l, err := NewWordList([]Entry{
		{Word: "cat", Commonness: 2},
		{Word: " Dog ", Commonness: 1},
		{Word: "cat", Commonness: 0, Clue: "a pet"},
		{Word: "a-b"},
		{Word: "x"},
		{Word: ""},
	})
	if err != nil {
		t.Fatalf("NewWordList: %v", err)
	}
	if l.Len() != 2 {
		t.Fatalf("Len = %d, want 2", l.Len())
	}
	cat, ok := l.Lookup("CAT")
	if !ok || cat.Commonness != 0 || cat.Clue != "a pet" {
		t.Errorf("Lookup(CAT) = %+v, %v; want the lowest commonness and the first clue", cat, ok)
	}
	if !l.Contains("DOG") || l.Contains("dog") || l.Contains("BIRD") {
		t.Errorf("Contains must match normalised upper-case words only")
	}
	want := []string{"a-b", "x", ""}
	if got := l.Rejected(); !reflect.DeepEqual(got, want) {
		t.Errorf("Rejected = %q, want %q", got, want)
	}
}

func TestNewWordListEmpty(t *testing.T) {
	_, err := NewWordList([]Entry{{Word: "1"}, {Word: ""}})
	if !errors.Is(err, ErrEmptyWordList) {
		t.Fatalf("err = %v, want ErrEmptyWordList", err)
	}
}

func TestFingerprint(t *testing.T) {
	a, _ := NewWordList([]Entry{{Word: "cat", Commonness: 1}, {Word: "dog", Commonness: 2}})
	b, _ := NewWordList([]Entry{{Word: "DOG", Commonness: 2}, {Word: "cat", Commonness: 1, Clue: "ignored"}})
	c, _ := NewWordList([]Entry{{Word: "cat", Commonness: 1}, {Word: "dog", Commonness: 3}})
	if a.Fingerprint() != b.Fingerprint() {
		t.Errorf("fingerprint must ignore order and clues")
	}
	if a.Fingerprint() == c.Fingerprint() {
		t.Errorf("fingerprint must change with commonness")
	}
	if len(a.Fingerprint()) != 64 {
		t.Errorf("fingerprint should be 64 hex characters, got %q", a.Fingerprint())
	}
}
