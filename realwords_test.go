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
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// These tests use the ENABLE word list, a public word list of about 173,000
// words. They run only when CROSSWORD_REAL_WORDS=1 is set: the file is
// downloaded once into testdata/cache (not committed), checked against the
// SHA-256 below, and reused. CI never sets the variable.
const (
	enableURL    = "https://raw.githubusercontent.com/dolph/dictionary/master/enable1.txt"
	enableSHA256 = "3f16130220645692ed49c7134e24a18504c2ca55b3c012f7290e3e77c63b1a89"
)

func realWords(t *testing.T) *WordList {
	t.Helper()
	if os.Getenv("CROSSWORD_REAL_WORDS") != "1" {
		t.Skip("set CROSSWORD_REAL_WORDS=1 to download and use the ENABLE word list")
	}
	path := filepath.Join("testdata", "cache", "enable1.txt")
	data, err := os.ReadFile(path)
	if err != nil {
		resp, err := http.Get(enableURL)
		if err != nil {
			t.Fatalf("download: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if data, err = io.ReadAll(resp.Body); err != nil {
			t.Fatalf("download: %v", err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != enableSHA256 {
			t.Fatalf("downloaded list does not match the pinned checksum")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != enableSHA256 {
		t.Fatalf("%s does not match the pinned checksum; delete it", path)
	}
	var es []Entry
	for _, w := range strings.Fields(string(data)) {
		es = append(es, Entry{Word: w})
	}
	l, err := NewWordList(es)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestRealWordsDenseGrids(t *testing.T) {
	words := realWords(t)
	for _, tc := range []struct {
		name string
		o    Options
	}{
		{"5x5 word square", Options{Seed: 1, Rows: 5, Cols: 5}},
		{"9x9", Options{Seed: 2, Rows: 9, Cols: 9, BlockFraction: 0.18, Symmetric: true}},
		{"11x11", Options{Seed: 3, Rows: 11, Cols: 11, BlockFraction: 0.18, Symmetric: true}},
		{"7x11 not square", Options{Seed: 4, Rows: 7, Cols: 11, BlockFraction: 0.2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Generate(context.Background(), words, tc.o)
			if err != nil {
				t.Fatal(err)
			}
			rules := DefaultRules()
			rules.Symmetric = tc.o.Symmetric
			mustValid(t, p, words, rules)
			again, _ := Generate(context.Background(), words, tc.o)
			if !reflect.DeepEqual(p, again) {
				t.Errorf("same seed gave a different puzzle")
			}
		})
	}
}

func TestRealWordsSeedsDiffer(t *testing.T) {
	words := realWords(t)
	a, err := Generate(context.Background(), words, Options{Seed: 1, Rows: 9, Cols: 9, BlockFraction: 0.18, Symmetric: true})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(context.Background(), words, Options{Seed: 2, Rows: 9, Cols: 9, BlockFraction: 0.18, Symmetric: true})
	if err != nil {
		t.Fatal(err)
	}
	if a.Cells == b.Cells {
		t.Errorf("two seeds gave the same grid")
	}
}
