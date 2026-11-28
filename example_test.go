package crossword_test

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
	"fmt"

	crossword "github.com/Bugs5382/go-crossword"
)

func ExampleValidate() {
	words, _ := crossword.NewWordList([]crossword.Entry{
		{Word: "add"}, {Word: "pea"}, {Word: "end"},
		{Word: "ape"}, {Word: "den"}, {Word: "dad"},
	})
	// A 3x3 word square: three across words and three down words.
	p, _ := crossword.NewPuzzle([]string{"ADD", "PEA", "END"})
	fmt.Println(len(crossword.Validate(p, words, crossword.DefaultRules())))

	// Change one letter and two runs stop being words.
	bad, _ := crossword.NewPuzzle([]string{"ADD", "PEA", "ENT"})
	for _, problem := range crossword.Validate(bad, words, crossword.DefaultRules()) {
		fmt.Println(problem.Message)
	}
	// Output:
	// 0
	// "ENT" is not in the word list
	// "DAT" is not in the word list
}

func ExampleGenerate() {
	var entries []crossword.Entry
	for _, w := range []string{"add", "pea", "end", "ape", "den", "dad"} {
		entries = append(entries, crossword.Entry{Word: w})
	}
	words, _ := crossword.NewWordList(entries)

	// A 3x3 grid with no black squares has to be a word square.
	p, err := crossword.Generate(context.Background(), words, crossword.Options{Seed: 7, Rows: 3, Cols: 3})
	if err != nil {
		fmt.Println(err)
		return
	}
	for r := 0; r < p.Rows; r++ {
		fmt.Println(p.Cells[r*p.Cols : (r+1)*p.Cols])
	}
	fmt.Println(len(crossword.Validate(p, words, crossword.DefaultRules())), "problems")
	// Output:
	// APE
	// DEN
	// DAD
	// 0 problems
}

func ExampleCheck() {
	p, _ := crossword.NewPuzzle([]string{"ADD", "PEA", "END"})
	p, _ = p.WithClues(map[crossword.SlotKey]string{"1A": "Total", "1D": "Pod seed"})
	fmt.Println(len(p.Unclued()), "slots still need a clue")

	view := p.PublicView() // what a player is sent: no letters
	fmt.Println(view.Cells, view.Slots[0].Clue)

	res, _ := crossword.Check(p, "ADDPEAENT")
	fmt.Println(res.Complete, res.Correct, res.Wrong)
	// Output:
	// 4 slots still need a clue
	// ......... Total
	// true false [{2 2}]
}
