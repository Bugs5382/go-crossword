# go-crossword 🧩

> 🧭 Deterministic, dense crossword generator in Go. You bring the word list and the clues; it brings the grid.

Status: the API is complete for the [v1.0.0 milestone](https://github.com/Bugs5382/go-crossword/milestone/1). Nothing is tagged or released yet.

## ✨ What it does

- 🎲 Builds a grid from a **seed**: the same seed, word list, options and generator `Version` give the same grid.
- 🔤 **Dense fills only.** Every across and down run of two or more letters is a real word from your list, so a 3x3 box is a full word square. No sparse skeletons.
- 📐 **Any grid size and shape** you ask for, from a small square with no black squares up to a large grid with symmetric black squares.
- 🎚 A **difficulty setting** made of two plain knobs: how dense the grid is, and how common the words must be. Presets are just named combinations of those knobs.
- 📝 **Your clues, your way.** Pass word and clue pairs, or words only and add clues to the slots later. The package never writes clues.
- ✅ A **validity checker** for any grid, a checker for a filled grid, and a `Version` stamped on every puzzle.

## 📦 Install

```bash
go get github.com/Bugs5382/go-crossword
```

## 📚 Word lists

go-crossword **ships no words and no clues**. You pass in your own list: each entry is a word, with an optional commonness score (lower means more common) and an optional clue. Any list works; these are good starting points and are credited here:

| List | By | Licence |
|---|---|---|
| [SCOWL](https://github.com/en-wl/wordlist) | Kevin Atkinson | MIT-style; keep its copyright and permission notice in copies and documentation |
| [ENABLE](https://github.com/dolph/dictionary) | public word list | public domain, as SCOWL's own Copyright file states |

Check a list's licence yourself before you ship it. The tests commit only a tiny hand-made list. An optional test can download a pinned SCOWL or ENABLE file, checked by checksum, when you set an environment variable.

## 🚀 Use

```go
words, _ := crossword.NewWordList(entries) // your own words, optional commonness and clue
puzzle, err := crossword.Generate(ctx, words, crossword.Options{
	Seed: 42, Rows: 9, Cols: 9, BlockFraction: 0.18, Symmetric: true,
})
problems := crossword.Validate(puzzle, words, crossword.DefaultRules()) // empty when valid
```

A size with `BlockFraction: 0` gives a full word square. Pass `Pattern` to fix the black squares yourself, `MaxCommonness` to keep out rare words, and `Theme` to place chosen words first. The search is limited by a step budget, not a clock, so the same seed gives the same grid within one `Version`.

## 💡 Clues and checking

The generator never writes clues. Set them by slot, take them from the word list, and see what is missing:

```go
puzzle, _ = puzzle.WithClues(map[crossword.SlotKey]string{"1A": "Total", "2D": "Pod seed"})
puzzle = puzzle.WithListClues(words) // fills the slots that have none from Entry.Clue
missing := puzzle.Unclued()          // slots still without a clue

view := puzzle.PublicView()          // shape, numbers, lengths, clues; no letters, no seed
res, err := crossword.Check(puzzle, playerGrid) // Complete, Correct, Wrong and Empty cells
```

Keep the `Puzzle` on the server and send only `PublicView()` to the player. `Check` takes the player's grid row by row, one byte per cell (a letter, or `.` or a space for an empty cell), and ignores black squares.

## 🧭 Usage guide

1. **Build a word list.** `NewWordList` takes entries (`Word`, optional `Commonness`, optional `Clue`), upper-cases them and drops anything that is not A to Z or is shorter than two letters (`Rejected()` lists them).
2. **Pick a size.** Use `PresetByName("small")` and `Preset.Options(seed)`, or fill `Options` yourself.
3. **Generate.** `Generate(ctx, words, opts)` returns a `*Puzzle` or an error. Search is bounded by a step budget, so a hard request returns `ErrNoFill` or `ErrDensityNotMet` instead of running forever; relax the density, use a larger share of the list, or try another seed.
4. **Validate.** `Validate(puzzle, words, DefaultRules())` returns the broken rules, if any. It also works on grids you built yourself with `NewPuzzle`.
5. **Add clues.** `WithClues` by slot key, or `WithListClues`; `Unclued()` shows what is missing.
6. **Serve it.** Store the `Puzzle` with `json.Marshal` and read it back with `Decode`. Send players only `PublicView()`. Compare their grid with `Check`.

### The Version rule

The same seed gives the same grid **only within one `Version`**, with the same word list and options. `Version` changes whenever the solver could produce a different grid, and every puzzle records the `Version` and a word-list fingerprint it was made with. Store puzzles you need to keep as JSON rather than as a seed, and regenerate from a seed only on the `Version` that made it.

Runnable examples are in [example_test.go](example_test.go); `go test` compiles and runs them, and `go doc` shows them.

## 🎚 Difficulty

Difficulty is made of three plain knobs, and none of them names a skill level:

- **Size** (`Rows`, `Cols`).
- **Density**: `Density` is a *target* share of white cells, not a promise. The generator tries the densest shape first and relaxes toward `BlockFraction` (the most black it may use) while the step budget lasts. The puzzle reports `Density` (reached) and `DensityTarget`, so you can see the gap. Set `StrictDensity` to get an error instead of a sparser grid.
- **Word commonness**: `CommonShare: 0.4` keeps only the commonest 40 percent of your list, whatever scale your commonness numbers use. `MaxCommonness` sets a limit in your own numbers.

`Presets()` lists four combinations (`tiny` 5x5 full word square, `small` 9x9, `large` 13x13, `huge` 15x15; `PresetByName` finds one, `Preset.Options(seed)` gives the options). Map your own labels onto them, or build `Options` yourself. `Score(puzzle, words)` reports how dense a grid is and how common its words are.

Measured with `task bench LIST=<file>` on a 172,823-word list in five commonness bands, one laptop core, 6 seeds per row, with the presets as shipped (the generator has no wall-clock limit; the bench stops a run after 60 s):

| Preset | Size | Share | Filled | Median time | Slowest | Density reached (target) |
|---|---|---|---|---|---|---|
| tiny | 5x5 | 0.3 | 6 of 6 | 0.10 s | 0.11 s | 1.00 (1.00) |
| small | 9x9 | 0.4 | 6 of 6 | 0.46 s | 0.78 s | 0.85 (0.85) |
| large | 13x13 | 0.6 | 6 of 6 | 0.98 s | 1.3 s | 0.84 (0.85) |
| huge | 15x15 | 0.8 | 6 of 6 | 1.6 s | 3.3 s | 0.84 (0.85) |

Larger grids need a larger share of the list. In an earlier sweep 13x13 filled 2 of 4 grids at share 0.5 and 15x15 filled 4 of 6 at share 0.6 and none at 0.3 to 0.5 within the budget. Capping word length (`MaxWordLen`) cuts long runs but adds black squares: a 9x9 capped at 7 letters reached density 0.74 instead of 0.85, so `small` has no cap. Your list sets the real numbers, so run the bench on it.

## 🙏 Credits

- [SCOWL](https://github.com/en-wl/wordlist) by Kevin Atkinson, MIT-style licence. Its copyright and permission notice must stay with any copy of the list.
- [ENABLE](https://github.com/dolph/dictionary), a public domain word list.

Neither list is bundled. An optional test (`CROSSWORD_REAL_WORDS=1`) downloads a pinned ENABLE copy only when you ask for it.

## 🛠 Develop

```bash
task build    # go build ./...
task test     # go test ./...
task bench LIST=words.txt  # fill rates and times per preset (not run in CI)
task lint     # gofmt check + golangci-lint + yamllint
task license  # check Apache-2.0 headers (golic)
```

Commits need a `Signed-off-by` line (`git commit -s`).

## ⚖️ License

Apache-2.0, Copyright 2026 Shane. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
