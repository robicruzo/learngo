# The learngo Tool

`learngo` is the companion command for this book. It runs the exercises,
serves the book, and checks that every listing still works.

## Installing

From the repository root:

```text
$ go install ./cmd/learngo
```

That puts a `learngo` binary in `$(go env GOPATH)/bin` (usually `~/go/bin`;
make sure it is on your `PATH`). You can also run it without installing:
`go run ./cmd/learngo`.

## Working through the exercises

```text
$ learngo
━━ learngo ━━ exercise 1/20: hello (chapter 0)
   edit: exercises/00_tour/hello/hello.go
   running go test …

    # exercises/00_tour/hello [exercises/00_tour/hello.test]
    00_tour/hello/hello.go:10:9: undefined: fmt
    FAIL	exercises/00_tour/hello [build failed]
    FAIL

✗ Not passing yet. Edit the file and save: the tests re-run automatically.
  commands: [n]ext  [h]int  [r]erun  [l]ist  [p]rogress  [q]uit   (letter + Enter)
```

Watch mode always opens the **first exercise that is not done yet**. Edit
the file in your editor; every time you save, the tests run again. When an
exercise passes, type `n` and Enter to move on.

Each exercise is an ordinary Go package with ordinary tests, so you can
also work on it with plain Go commands:

```text
$ cd exercises
$ go test ./00_tour/hello
```

| Command | What it does |
|---|---|
| `learngo` / `learngo watch` | watch mode |
| `learngo list` | every exercise, with ✓ for done and → for current |
| `learngo hint [name]` | a hint (default: the current exercise) |
| `learngo run [name]` | run one exercise's tests once |
| `learngo progress` | the skill map |
| `learngo solution name` | the reference solution (asks first if you have not solved it) |
| `learngo reset name` | restore an exercise to its original state (uses `git checkout`) |
| `learngo book` | serve this book on `http://127.0.0.1:3737` and open it |

Progress is stored in `.learngo/state.json` in the repository root. It is
just a list of finished exercises; delete it to start over.

## Kinds of exercise

- **Fix it.** The code does not compile, or compiles and fails. Read the
  message, find the cause, fix it. Most chapter 0 exercises are like this.
- **Make it pass.** A stub with a `TODO`; the tests describe what to build.
- **Test the tests.** You write the test and the tool grades it. In
  `tables`, your table must catch several deliberately buggy versions of
  a function (*mutants*).
- **Checkpoints.** Problems with no starter code that mix ideas from
  several chapters, often from a few chapters back. That is the
  spaced-review part. Try them without the hint. They are what move a skill
  from level 3 to level 4 on the skill map.

## For maintainers: verify

`learngo verify` is the check that keeps the book honest. It:

1. runs `gofmt` and `go vet` on the tool, and the tool's own tests;
2. runs **every listing** in a fresh temporary module, exactly as a reader
   would, and compares the transcript with the `output.txt` the book
   prints (paths, timings and memory addresses are normalised);
3. checks that **every exercise fails** as shipped, and **passes** with its
   reference solution applied via `go test -overlay` (with `-race`);
4. checks that every `\{{#include}}` in the book points at a real file, and
   that the embedded HTML book matches a fresh `mdbook build`.

After editing a listing, `learngo verify -update -only listings` rewrites
the recorded outputs. Review the diff, since that output is what readers
will see. After editing the book, `learngo build-book` regenerates the
embedded HTML (it needs `mdbook`).
