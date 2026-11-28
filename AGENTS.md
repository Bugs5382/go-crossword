# AGENTS.md - go-crossword

Guide for AI agents working in this repository. Pair with `CLAUDE.md` (the working agreement and
hook-enforced rules). Keep this file current when the build, layout, or public API changes.

## What this is

Deterministic dense crossword generator in Go. The caller supplies the word list (with an optional commonness score) and the clues; the package carries neither.

A Go library only: no Node.js, no JavaScript or WebAssembly wrapper, no npm, no node_modules, no Node tooling or CI steps. Rules to keep when changing it: every across and down run of two or more letters must be a word from the caller's list; output is deterministic from the seed, the word list and the `Version` constant (bumped when the solver changes); search is limited by a node budget, never by a clock; no word lists or clues are committed unless their licence clearly allows it.

## Using go-crossword

Consumers call `Generate` with a seed, options (size, shape, density, commonness limits) and their word list, then read the `Puzzle`. Clues come from the caller. Clues are set with `WithClues` (by slot key such as `12A`) or `WithListClues`; `PublicView` is the answer-free form for clients and `Check` is the server-side comparison.

## Layout

The main package sits at the module root. Solver internals go under `internal/` once they exist.

- `doc.go` - package documentation
- `.github/workflows/` - CI (Go lint and test, security, golic, DCO, PR checks)

## Build, test, lint

- Build: `task build` (`go build ./...`)
- Test: `task test` (`go test ./...`); no service or fixture is needed
- Lint: `task lint` (gofmt, golangci-lint, yamllint)
- License headers: `task license` (check) and `task license:fix` (golic writes the Apache-2.0 header; needs `$(go env GOPATH)/bin` on PATH)

## Logging

Follow the logging rules in `CLAUDE.md`. In short:

- Log generously: entry and exit of significant operations, decisions and branches, retries, state
  changes, external calls (target, duration, outcome), and every error with its context.
- Levels: `trace` for step-by-step detail, `debug` for flow, `info` for lifecycle, `warn` and
  `error` for problems. The environment filters the volume, so err on the side of too much.
- Environments: local dev `trace` with `LOG_FORMAT=console` (never JSON), dev cluster `debug`,
  qa/staging `info`, production `error`. Every cluster environment logs JSON. Set levels through
  `LOG_LEVEL` and `LOG_FORMAT`, never in code; local settings live in the run target or
  `.env.example`.
- Never log secrets, tokens, or personal data, not even at `trace`. Log an opaque or keyed ID.

## Conventions and gotchas

- See `CLAUDE.md` for the branch/commit/PR rules; they are enforced by the git hooks in
  `.claude/hooks` (run `bash .claude/hooks/install.sh` once per clone).
- Open every PR as a draft. CI skips drafts, so run the full checks locally, push once they pass,
  and mark the PR ready when the work is finished; see CLAUDE.md "CI and Actions minutes".
- Go only. Do not add package.json, npm, WASM or any Node tooling.
- Stay generic: no product names, product word lists, clues or level names in code, tests, examples or docs. Callers map their own names onto the options.
- Commits carry a DCO sign-off (`git commit -s`); CI checks it.
- No attribution trailers and no AI references anywhere.
