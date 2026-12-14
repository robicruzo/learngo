# 1. The Test-First Loop

Go programmers test constantly, and the tooling makes it effortless: tests
are ordinary Go code, `go test` needs no configuration, and the whole cycle
of edit, save and test takes well under a second. This chapter builds a
small statistics package **test first**. You write a test for behaviour
that does not exist yet, watch it fail, make it pass, and tidy up. Along
the way you will meet the shape of every Go test, table-driven tests, a real
bug caught by a test, examples that double as documentation, and the
`go vet` safety net.

Start a new module. This one is a **library**, so the package is not
`main`:

```text
$ mkdir stats && cd stats
$ go mod init stats
```

## Red: a test for code that does not exist

We want `Mean`. Before writing it, write down what it should do, in a file
whose name ends in `_test.go`:

<span class="filename">File: stats_test.go</span>

```go
{{#include ../../listings/ch01/01-first-test/stats_test.go}}
```

<span class="caption">Listing 1-1: The first test</span>

Every Go test has the same shape:

- It lives in a `_test.go` file, which `go build` ignores and `go test`
  compiles.
- It is a function named `TestXxx` that takes a `*testing.T`.
- It checks something and calls `t.Errorf` (or `t.Fatalf`) when the check
  fails. There is no `assert`. A test is plain Go: an `if` and a message.

Run it:

```text
{{#include ../../listings/ch01/01-first-test/output.txt}}
```

The build failed, and that is the first useful piece of information: `Mean`
does not exist. `[stats.test]` tells you the failure happened while
building the *test* binary for package `stats`.

## Make it compile, then watch it fail properly

Add the smallest thing that compiles:

<span class="filename">File: stats.go</span>

```go
{{#include ../../listings/ch01/02-stub/stats.go}}
```

<span class="caption">Listing 1-2: A stub that compiles</span>

```text
{{#include ../../listings/ch01/02-stub/output.txt}}
```

Now the test runs and fails *for the right reason*. Look at how much the
message tells you: which test, which file and line, what was called, what
came back and what was expected. The `got …, want …` phrasing is a strong Go
convention. Write your failure messages so that someone reading only the
message knows what went wrong.

> [!TIP]
> Why bother with the stub? Because a test you have never seen fail is a
> test you do not know works. If it passed against `return 0`, it would be
> checking nothing.

## Green

<span class="filename">File: stats.go</span>

```go
{{#include ../../listings/ch01/03-pass/stats.go}}
```

<span class="caption">Listing 1-3: Mean, for real</span>

```text
{{#include ../../listings/ch01/03-pass/output.txt}}
```

`go test` is quiet when everything passes; `-v` lists each test. That is
the whole loop:

<figure>
<img class="diagram" src="img/red-green.svg" alt="A cycle of three boxes: red (write a failing test), green (simplest code that passes), refactor (tidy up while tests stay green), and back to red.">
<figcaption>Figure 1-1: The test-first loop.</figcaption>
</figure>

## Table-driven tests

One example is not much of a test. The idiomatic way to check many cases is
a **table**: a slice of anonymous structs, one per case, and a loop.

<span class="filename">File: stats_test.go</span>

```go
{{#include ../../listings/ch01/04-table/stats_test.go}}
```

<span class="caption">Listing 1-4: A table-driven test with subtests</span>

`t.Run(name, func(t *testing.T) {...})` makes each row a **subtest** with
its own name, so a failure tells you exactly which row broke, and
`go test -run 'TestMean/empty'` reruns just that one.

```text
{{#include ../../listings/ch01/04-table/output.txt}}
```

The new row found a real question: what is the mean of nothing? Our code
computes `0 / 0.0`, which is `NaN`. (Notice also that `NaN != NaN`, so even
`want: math.NaN()` could never pass.) Python's `statistics.mean([])` raises
an exception, and R's `mean(c())` returns `NaN` without a word. Go's answer
is to put the possibility of failure **in the signature**.

## Errors in the API

<span class="filename">File: stats.go</span>

```go
{{#include ../../listings/ch01/05-errors/stats.go}}
```

<span class="caption">Listing 1-5: Mean reports empty input as an error</span>

`ErrEmpty` is a **sentinel error**: a package-level value that callers can
check for. The tests change to match:

<span class="filename">File: stats_test.go</span>

```go
{{#include ../../listings/ch01/05-errors/stats_test.go}}
```

```text
{{#include ../../listings/ch01/05-errors/output.txt}}
```

Two details worth copying:

- **`t.Fatalf` versus `t.Errorf`.** `Errorf` records a failure and keeps
  going, which is right when later checks are still meaningful. `Fatalf`
  stops this test (or subtest) immediately, which is right when continuing
  makes no sense, like comparing `got` after the call returned an error.
- **`errors.Is(err, ErrEmpty)`** rather than `err == ErrEmpty`. Today they
  are the same, but `errors.Is` keeps working if `Mean` later wraps the
  error with more context.

> [!IMPORTANT]
> **The model.** The test did more than catch a bug: it forced a design
> decision into the open. "Errors are values" means failure is part of a
> function's *type*. Every caller of `Mean` now sees, right in the
> signature, that it can fail.

## A real bug: Median and the shared slice

Now `Median`. The obvious implementation sorts the data and takes the
middle:

<span class="filename">File: stats.go</span>

```go
{{#include ../../listings/ch01/06-median-bug/stats.go}}
```

<span class="caption">Listing 1-6: Median, first attempt</span>

The tests check the answers, and one more thing: that `Median` leaves its
input alone.

<span class="filename">File: median_test.go</span>

```go
{{#include ../../listings/ch01/06-median-bug/median_test.go}}
```

```text
{{#include ../../listings/ch01/06-median-bug/output.txt}}
```

Every median was right, and the caller's data was still scrambled. Passing
a slice to a function copies the slice *header* (a pointer, a length and a
capacity) but not the elements. Both headers point at the same array, so
`slices.Sort` sorted the caller's data in place.

<figure>
<img class="diagram" src="img/slice-share.svg" alt="Left: the caller's slice header and Median's slice header both point at one array, which is sorted in place. Right: after slices.Clone, Median's header points at its own copy.">
<figcaption>Figure 1-2: Why sorting the argument changed the caller's data.</figcaption>
</figure>

The fix is one line: sort a copy.

<span class="filename">File: stats.go (Median only)</span>

```go
{{#include ../../listings/ch01/07-median-fixed/stats.go:median}}
```

<span class="caption">Listing 1-7: Median sorts a clone</span>

```text
{{#include ../../listings/ch01/07-median-fixed/output.txt}}
```

> [!NOTE]
> **Python instinct.** Python's `sorted(xs)` returns a new list and
> `xs.sort()` sorts in place, so the name tells you which is which.
> Go's `slices.Sort(xs)` is the in-place one; `slices.Sorted(...)` returns
> a new slice. In R everything is copy-on-modify, so this bug cannot
> happen there, and that is exactly why it is easy to miss when you come
> from R.

## Examples: documentation that cannot go stale

An **example** is a function named `ExampleXxx` in a test file, ending with
an `// Output:` comment. `go test` runs it and checks the output, and
`go doc` and pkg.go.dev display it as documentation.

<span class="filename">File: example_test.go</span>

```go
{{#include ../../listings/ch01/08-example/example_test.go}}
```

<span class="caption">Listing 1-8: An example for Median</span>

```text
{{#include ../../listings/ch01/08-example/output.txt}}
```

Notice `package stats_test` and `import "stats"`. Test files may declare
the package with a `_test` suffix, which makes them an **external test
package**: they can only use the exported API, exactly like a real user.
That is the right home for examples. Tests that need to poke at unexported
details stay in `package stats`.

The doc comments we have been writing also pay off: `go doc` prints them.
The convention is a full sentence that starts with the name being
documented ("Median returns …").

## The tools have opinions too

`go test` runs a subset of `go vet`, Go's checker for code that compiles
but is almost certainly wrong. Suppose a tired programmer writes `%d` for a
float in a test message:

```text
{{#include ../../listings/ch01/09-vet/output.txt}}
```

The test never ran: vet found a `Printf`-style call whose format does not
match its arguments, and failed the build. Run `go vet` yourself for the
full set of checks.

## The whole loop

Here is the check that every Go project's CI runs in some form, and that
you should run before you call anything done:

```text
{{#include ../../listings/ch01/10-final/output.txt}}
```

<span class="caption">Listing 1-9: Format, vet, test with coverage</span>

`gofmt -l .` lists files whose formatting is off (none). `go vet` is quiet
because it is happy. `-cover` reports how much of the package the tests
executed. The missing 7% is `Median`'s empty-input branch. Can you add the
test that covers it?

> [!WARNING]
> **Fighting the model.** Coming from `pytest` or `testthat`, you may reach
> for an assertion library (`assert.Equal(t, want, got)`). They exist, and
> plenty of Go projects use them. But the Go FAQ explains why the standard
> library has none: assertion helpers tend to stop at the first failure and
> produce generic messages, while a plain `if` plus `t.Errorf` makes you
> write a message that says what went wrong *in this domain*. Learn the
> plain style first; it is what you will read in the standard library and
> most open-source Go.

## Summary

- Tests live in `_test.go` files: `func TestXxx(t *testing.T)`, an `if`,
  and a `got/want` message. No assertion library is needed.
- See it fail first. A compile error, then a real failure, then green.
- Table-driven tests with `t.Run` subtests are the default shape.
- Put failure in the signature: return `(T, error)`, and check sentinel
  errors with `errors.Is`.
- Slices share their backing array with the caller. Clone before you
  mutate data you were handed.
- Examples are tests that also document. `go doc` reads your doc comments.
- The daily loop: `gofmt -l .`, `go vet`, `go test -cover`.

**Exercises:** `mean`, `percentile`, `examples`, and the checkpoint
`tables`, where *your* test gets graded.
