// Package crossword builds dense, seeded crossword grids from a word list the
// caller supplies.
//
// Every across and down run of two or more letters in a generated grid is a
// word from that list. The package carries no words and no clues of its own:
// the caller passes in any word list, with an optional commonness score and an
// optional clue per word, and may add clues to the slots later.
//
// Build a WordList from your own Entry values, then call Generate with
// Options to get a Puzzle: a grid whose every run of two or more letters is a
// word from the list. The size and shape, the share of black squares, the
// longest and shortest word, how common the words must be, and theme words to
// place first are all options. Validate checks any grid, including one built
// by hand with NewPuzzle, against a set of Rules. A Puzzle has a versioned JSON
// form; Decode reads it back.
//
// The search counts steps rather than time, so a seed gives the same grid on
// every run, within one Version. Difficulty is size, a Density target and a
// CommonShare of the word list; Presets names four combinations and Score
// measures a finished grid.
//
// Clues come from the caller: WithClues sets them by slot ("12A", "3D"),
// WithListClues takes them from the word list, and Unclued lists the slots
// that still have none. PublicView gives a client the grid shape, numbers,
// lengths and clues with no letter in it, and Check compares a player's grid
// with the answers on the server.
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
