# Before You Begin

## Who this book is for

You already program. Python is home; you can read a Python function and say
how it does what it does. You know R and the tidyverse well enough to think
in pipes, verbs and data frames. You can solve a LeetCode medium on a good day.

What you do not have yet is the *Go way of thinking*. Most Go material either
teaches you what a variable is or assumes you have written Go servers for
years. This book is the space in between. It moves fast over what you
already know, and slows down exactly where your Python and R instincts will
lead you astray.

## What "competent" means here

The whole book is designed backward from this list. By the end you will be
able to:

1. **Solve LeetCode-medium problems in idiomatic Go**, about as fast as you
   do in Python: slices and maps, strings versus runes, `slices`, `maps`,
   `container/heap`, BFS/DFS, and small generic helpers.
2. **Design with types**: structs, value versus pointer receivers, small
   interfaces, embedding, and errors that wrap their causes and can be
   inspected.
3. **Write correct concurrent code**: worker pools, pipelines, `select`,
   `context`, `errgroup`, mutexes. You will be able to say *why* it cannot leak or
   race, and prove it with the race detector, `testing/synctest` and the
   goroutine-leak profile.
4. **Build and test an HTTP JSON service**: routing, middleware, structured
   logging, graceful shutdown, `httptest`.
5. **Test like a Go programmer**: table-driven tests, subtests, examples,
   fuzzing, benchmarks, coverage.
6. **Organise and maintain a module**: layout, dependencies, vendoring,
   `go doc`, and reading the standard library's source with confidence.
7. **Debug and tune**: read panics and goroutine dumps, profile with
   `pprof`, read escape analysis, use the execution tracer.

Each item is a row on the **skill map** that `learngo progress` draws for you:

```text
Exercises  [██░░░░░░░░]  4/20  (20%)

Skill map (0 unaware · 1 heard of it · 2 follow along · 3 with help · 4 independent · 5 can teach)
──────────────────────────────────────────────────────────────────────────────
Core syntax & control flow               [████░░░░░░]  2/5    4/7  
Slices & arrays                          [░░░░░░░░░░]  0/5    0/5  
…
```

Levels are *earned*. Finishing a skill's exercises takes you to 3 ("can do it
with help"). Level 4 ("independently") also needs one of its *checkpoint*
exercises, which are spaced-review problems you write from scratch. Level 5
("can teach it") is something no test can measure, so Appendix E gives you
a self-assessment for it.

## The mental model

Go is a small language, and nearly every design decision follows from two
ideas. Learn them, and Go's "weird" choices start to look inevitable.

<figure>
<img class="diagram" src="img/mental-model.svg" alt="Two boxes. One: plain data, explicit flow, small interfaces. Two: sequential processes that communicate. Underneath: tools are part of the culture.">
<figcaption>Figure 0-1: The two ideas behind Go's design.</figcaption>
</figure>

**① Plain data, explicit control flow, small interfaces.** A Go program is
made of structs, functions and methods. There are no classes and no
inheritance; you build bigger things by putting smaller things inside them.
An interface is a short list of methods, and any type that has those methods
satisfies it without saying so. Errors are ordinary return values, so every
place a program can fail is visible in its source. And every type has a
useful *zero value*, so "empty" rarely needs special handling.

**② Sequential processes that communicate.** A goroutine is a function
running independently. Goroutines are cheap enough to start thousands of
them. Instead of many threads poking at shared variables, Go encourages
goroutines that hand data to each other over channels. As the Go proverb puts
it, *don't communicate by sharing memory; share memory by communicating.* The
discipline that makes this work: every goroutine has an owner, and a known
way to end.

These ideas are not taught in one chapter. They are built up deliberately,
chapter by chapter, and you will see boxes like this one wherever the model
explains a design choice:

> [!IMPORTANT]
> **The model.** In Go, a function that can fail says so in its signature:
> `func Atoi(s string) (int, error)`. Nothing can be thrown past you.

And boxes like this one when we deliberately *fight* the model to see what
breaks:

> [!WARNING]
> **Fighting the model.** Using `panic` and `recover` as if they were
> `raise` and `except`. It works in a toy program and becomes a maintenance
> nightmare in a real one. Chapter 7 shows why.

## Where Go shines, and where it does not

Go was built at Google for large teams writing networked services. It shines
at:

- **Network services and APIs**: the standard library has a production
  HTTP server.
- **Command-line tools and infrastructure**: Docker, Kubernetes, Terraform,
  Hugo and the GitHub CLI are all written in Go.
- **Concurrent data processing**: fan work out across cores without
  callbacks or `async`/`await`.
- **Deployment**: `go build` gives you one static binary. No interpreter, no
  virtualenv, no `requirements.txt` on the server.

People choose it over Python for speed, real parallelism and painless
deployment. They choose it over Rust for simplicity and compile speed, and
over Java for lightness.

It is a poor fit for notebooks and exploratory data science, which is your
home turf. You will not replace dplyr with Go, and this book will not pretend
otherwise. You will, however, find that a Go program chewing through a
million rows across eight cores is a very satisfying thing to have written.

## How the book works

The structure borrows from books that teach well:

- **Small, complete projects come early and recur.** Chapter 2 is a real
  command-line tool. Project chapters sit between the concept chapters and
  grow, ending in two capstones.
- **Errors are teaching moments.** We will often write the wrong program on
  purpose, run it, and read the compiler error or panic together, slowly.
  Go's error messages are short and precise; learning to read them is a skill.
- **Tests come first.** From Chapter 1 on, much of the code grows by making a
  failing test pass.
- **Idioms, and the reasons for them.** It is not enough to know that Go
  has no exceptions; you should be able to say why, and what that buys you.
- **Listings double as reference.** Each one is short, runnable and
  annotated, so you can come back to it later as a quick reference.

### Reading a listing

Every program in this book lives in the repository's `listings/` folder and
is checked by `learngo verify`. A listing looks like this:

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/01-hello/main.go}}
```

<span class="caption">Listing 0-0: The shape of every listing</span>

And its output looks like this, with the command you type after `$`:

```text
{{#include ../../listings/ch00/01-hello/output.txt:5:6}}
```

Listings that are *supposed* to fail, such as a compile error we want to read
or a panic we want to understand, are checked too: the checker makes sure
they still fail with exactly the message the book prints.

### Comparisons with Python and R

Where it helps, you will see the same idea in a language you know. These
snippets are run by the checker too, when Python or R is installed.

> [!NOTE]
> **Python instinct.** Boxes like this flag places where a habit from Python
> or R will mislead you in Go.

## How to use the exercises

Install the companion tool once, from the repository root:

```text
$ go install ./cmd/learngo
```

Then:

| Command | What it does |
|---|---|
| `learngo` | Watch mode: shows the current exercise and re-runs its tests every time you save. |
| `learngo hint` | A hint for the current exercise. |
| `learngo list` | Every exercise and whether it is done. |
| `learngo progress` | Your skill map. |
| `learngo book` | This book, served offline. |

Each chapter ends by telling you which exercises go with it. The rhythm that
works best: read a section, type the listings yourself (do not copy and
paste; your fingers learn things too), then do the exercises before moving
on. [The learngo Tool](appendix-learngo.md) has the details.

## Versions

| | |
|---|---|
| Go | 1.27 (`go 1.27.0` in every `go.mod`), tested with 1.27.4 and later |
| Book tooling | mdBook 0.5 (only needed to *rebuild* the book) |
| Dependencies | the standard library; `golang.org/x/sync` is vendored in Part III |

If `go version` prints something older than `go1.27`, upgrade first.
