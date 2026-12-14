# Thinking in Go

A book and a Rustlings-style exercise set that take you from "I can solve
LeetCode mediums in Python" to competent, idiomatic Go, with an emphasis
on **problem solving**, **concurrency** and **building real projects**.

- **The book**: concept chapters, problem-driven chapters and project
  chapters, built up around Go's core mental model. Every listing is a real
  program that is run by a checker; the output printed under it is the
  output it actually produced.
- **The exercises**: small broken Go packages you fix until their tests
  pass, with a watch-mode runner, hints, and a skill map that tracks your
  progress.

Everything works **offline**. The book is embedded in the companion tool
and served from your own machine.

> Status: Part I (Chapters 0–2) and the first 20 exercises are complete.
> Parts II–IV and the capstones are listed in the table of contents as
> upcoming chapters.

## Requirements

| Tool | Needed for | Install |
|---|---|---|
| **Go 1.27+** | everything | `brew install go`, or https://go.dev/dl |
| git | `learngo reset` | usually already installed |
| mdBook 0.5.3 | *rebuilding* the book only | `brew install mdbook` or `cargo install mdbook --version 0.5.3` |
| Python 3, R + dplyr | optional: checking the comparison snippets | |

Check your Go version:

```bash
go version
```

## Read the book

From the repository root:

```bash
go run ./cmd/learngo book
```

This opens `http://127.0.0.1:3737` in your browser. The book is compiled
into the binary, so nothing is fetched from the network.

To install the tool once and use it anywhere:

```bash
go install ./cmd/learngo
```

```bash
learngo book
```

(`go install` puts `learngo` in `$(go env GOPATH)/bin`, usually `~/go/bin`;
make sure that folder is on your `PATH`.)

## Do the exercises

From anywhere inside the repository:

```bash
learngo
```

Watch mode shows the first unfinished exercise and re-runs its tests every
time you save. Other commands:

| Command | What it does |
|---|---|
| `learngo hint` | hint for the current exercise |
| `learngo list` | all exercises and their status |
| `learngo progress` | your skill map (levels 0–5 per skill) |
| `learngo run NAME` | run one exercise once |
| `learngo solution NAME` | show the reference solution |
| `learngo reset NAME` | restore an exercise to its original state |

The exercises are plain Go packages in `exercises/`, so ordinary
`go test ./00_tour/hello` (run inside `exercises/`) works too. Progress
lives in `.learngo/state.json`; delete it to start over.

## Repository layout

```
book/                 mdBook sources (book.toml, src/*.md, src/img/*.svg)
listings/             every program shown in the book, plus output.txt transcripts
exercises/            the exercises (a separate Go module; they start out broken)
solutions/            reference solutions (overlaid onto exercises by verify)
datasets/             bundled data, and the generator that makes it
cmd/learngo/          the companion tool
internal/course/      the exercise list, hints and skill map
internal/runner/      watch mode, progress tracking
internal/verify/      the checker behind `learngo verify`
internal/bookhtml/    the built HTML book, embedded into learngo
```

## For maintainers

Check everything: listings run and print what the book shows, exercises
fail as shipped and pass with their solutions (with the race detector),
Python/R comparisons agree, includes resolve, and the embedded book is
current:

```bash
go run ./cmd/learngo verify
```

After changing a listing, record its new output (and review the diff):

```bash
go run ./cmd/learngo verify -update -only listings
```

After changing anything under `book/` or a listing, rebuild the embedded
book:

```bash
go run ./cmd/learngo build-book
```

Regenerate the dataset (deterministic):

```bash
go run ./datasets/gen
```

The same `verify` runs in CI (`.github/workflows/verify.yml`).

### Publishing to GitHub Pages (optional)

The built site is plain static HTML in `internal/bookhtml/html`. To publish
it, set `site-url` in `book/book.toml` to `"/<repo-name>/"`, rebuild, and
deploy that folder with the standard Pages action.
