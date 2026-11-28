# go-crossword 🧩

> 🧭 Deterministic, dense crossword generator in Go. You bring the word list; it brings the grid.

Status: under construction. The API lands through the [v0.1.0 milestone](https://github.com/Bugs5382/go-crossword/milestone/1). Nothing is tagged yet.

## ✨ What it does

- 🎲 Builds a grid from a **seed**: the same seed, word list and generator `Version` give the same grid.
- 🔤 **Dense fills only.** Every across and down run of two or more letters is a real word from your list, so a 3x3 box is a full word square. No sparse skeletons.
- 📐 Four sizes: **Mini 5x5** (a full word square, no black squares), **Easy 9x9**, **Medium 13x13**, **Expert 15x15**.
- 🎚 **Difficulty** comes from the grid size and how rare the words are, using the ranks you give each word.
- 📝 A **clue-slot model**: the generator lists the slots and answers; you supply the clues.
- ✅ A **validity checker** for any grid, and a check for a player's filled grid.

It is Go only: no Node.js, no JavaScript wrapper, no WebAssembly.

## 📦 Install

```bash
go get github.com/Bugs5382/go-crossword
```

## 📚 Word lists

go-crossword **ships no words**. You pass in a list of words with a rank each (0 is the commonest). Any list works; these are good starting points and are credited here:

| List | By | Licence |
|---|---|---|
| [SCOWL](https://github.com/en-wl/wordlist) | Kevin Atkinson | MIT-style; keep its copyright and permission notice in copies and documentation |
| [ENABLE](https://github.com/dolph/dictionary) | public word list | public domain, as SCOWL's own Copyright file states |

Check a list's licence yourself before you ship it. The tests commit only a tiny hand-made list. An optional test can download a pinned SCOWL or ENABLE file, checked by checksum, when you set an environment variable.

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
