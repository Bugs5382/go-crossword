# go-crossword 🧩

> 🧭 Deterministic, dense crossword generator in Go. You bring the word list and the clues; it brings the grid.

Status: under construction. The API lands through the [v0.1.0 milestone](https://github.com/Bugs5382/go-crossword/milestone/1). Nothing is tagged yet.

## ✨ What it does

- 🎲 Builds a grid from a **seed**: the same seed, word list, options and generator `Version` give the same grid.
- 🔤 **Dense fills only.** Every across and down run of two or more letters is a real word from your list, so a 3x3 box is a full word square. No sparse skeletons.
- 📐 **Any grid size and shape** you ask for, from a small square with no black squares up to a large grid with symmetric black squares.
- 🎚 A **difficulty setting** made of two plain knobs: how dense the grid is, and how common the words must be. Presets are just named combinations of those knobs.
- 📝 **Your clues, your way.** Pass word and clue pairs, or words only and add clues to the slots later. The package never writes clues.
- ✅ A **validity checker** for any grid, a checker for a filled grid, and a `Version` stamped on every puzzle.

It is Go only: no Node.js, no JavaScript wrapper, no WebAssembly.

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

## 🛠 Develop

```bash
task build    # go build ./...
task test     # go test ./...
task lint     # gofmt check + golangci-lint + yamllint
task license  # check Apache-2.0 headers (golic)
```

Commits need a `Signed-off-by` line (`git commit -s`).

## ⚖️ License

Apache-2.0, Copyright 2026 Shane. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
