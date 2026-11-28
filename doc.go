// Package crossword builds dense, seeded crossword grids from a word list the
// caller supplies.
//
// Every across and down run of two or more letters in a generated grid is a
// word from that list. The package carries no words and no clues of its own:
// the caller passes in any word list, with an optional commonness score and an
// optional clue per word, and may add clues to the slots later.
//
// Build a WordList from your own Entry values, make a Puzzle from rows of
// letters with NewPuzzle, and check it with Validate and DefaultRules. A
// Puzzle has a versioned JSON form (Decode reads it back). Generating grids,
// difficulty presets and clue handling are still to come; see the v0.1.0
// milestone. Version names the generator; a seed gives the same grid only
// within one Version.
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
