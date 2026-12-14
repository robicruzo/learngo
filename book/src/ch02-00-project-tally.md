# 2. Project: tally, a Data Summariser

Time to build something real. `tally` is a command-line tool that reads a
CSV of sales and prints a summary grouped by store, product or date. It is
the Go equivalent of a `group_by() |> summarise() |> arrange()` pipeline,
packaged as a program you could hand to someone who has never heard of R.

Here is where we are going:

```text
{{#include ../../listings/ch02/07-report/output.txt:1:11}}
```

The data is a month of (invented) sales from four coffee shops. It comes
with the book, in `datasets/coffee.csv`, and like most real data it has a
few broken rows. Handling them well is half the project.

Along the way you will use files, `defer`, the `encoding/csv` reader,
`io.EOF`, `strconv`, structs, maps, sorting with a comparison function,
command-line flags and `text/tabwriter`. You will also read a runtime panic
and two compile errors, the most common ones in beginner Go code.

<figure>
<img class="diagram" src="img/tally-flow.svg" alt="coffee.csv flows into csv.Reader, then parseSale; good rows become a slice of Sale, bad rows go to stderr as messages; sales are summarised in a map, sorted, and printed with tabwriter.">
<figcaption>Figure 2-1: How data flows through tally.</figcaption>
</figure>

Set up the project:

```text
$ mkdir tally && cd tally
$ go mod init tally
$ cp /path/to/learngo/datasets/coffee.csv .
```

## Step 1: read the file

The quickest possible version: open the file, read every record, count
them.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch02/01-read-all/main.go}}
```

<span class="caption">Listing 2-1: Reading the whole CSV at once</span>

New pieces:

- **`os.Args`** holds the command line: `os.Args[0]` is the program and the
  rest are arguments. (We will switch to the `flag` package soon.)
- **`os.Open`** returns `(*os.File, error)`, the error pattern from
  Chapter 0.
- **`defer f.Close()`** schedules `f.Close()` to run when `main` returns,
  however it returns. Put the `defer` right after the successful open, so
  the cleanup sits next to the thing it cleans up. It does the job of
  Python's `with` block.
- **`log.Fatal`** prints a message and exits with status 1. We turn off the
  timestamp and add a prefix, which is the conventional look for a
  command-line tool.

Try it three ways:

```text
{{#include ../../listings/ch02/01-read-all/output.txt}}
```

The first two failures are our own error handling working as intended. The
third is the data talking back: line 390 has the wrong number of fields. By
default, `csv.Reader` insists that every record has as many fields as the
first one, and `ReadAll` gives up at the first problem. For a data tool,
that is the wrong policy. We want to *report* bad rows and keep going.

## Step 2: stream the records

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch02/02-stream/main.go}}
```

<span class="caption">Listing 2-2: Reading one record at a time</span>

```text
{{#include ../../listings/ch02/02-stream/output.txt}}
```

Two changes. `FieldsPerRecord = -1` tells the reader to accept ragged rows;
we will check the field count ourselves, where we can say something useful
about it. And we read in a loop until `Read` returns **`io.EOF`**, the
sentinel error that every reader in Go uses to say "no more data". `io.EOF`
is not a failure, which is why it is checked *before* the general
`err != nil`.

Streaming also means memory use stays flat no matter how big the file is.
That will matter in the million-row capstone.

## Step 3: give the rows a type

A record is a `[]string`. Every later step would have to remember that
column 3 is the quantity and still needs converting. Instead, convert once,
at the edge, into a struct, and let everything downstream work with typed
values.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch02/03-parse/main.go}}
```

<span class="caption">Listing 2-3: Parsing records into a Sale struct</span>

```text
{{#include ../../listings/ch02/03-parse/output.txt}}
```

This is what "errors are values" looks like in a data program:

- `parseSale` returns `(Sale, error)`. Each failure adds the column name to
  the underlying error with `fmt.Errorf("qty: %w", err)`, so the final
  message says what was wrong and where.
- The caller decides the policy: here, report and skip. `r.FieldPos(0)`
  gives the line where the record started, so the message points to the
  exact row.
- Problems go to **stderr** (`fmt.Fprintf(os.Stderr, …)`) and results go to
  stdout, so `tally coffee.csv > report.txt` captures the report without the
  warnings.
- `%+v` prints a struct with its field names, which is handy for debugging.

> [!NOTE]
> **R instinct.** `read.csv` would happily give you a `qty` column of type
> character because of that `"two"`, and `as.integer` would turn it into
> `NA` with a warning you might never see. Go makes you decide what happens
> to every bad value, one `if err != nil` at a time.

## Step 4: total revenue per store

Now group. A map from store to revenue seems obvious:

<span class="filename">File: main.go (end of main)</span>

```go
{{#include ../../listings/ch02/04-nil-map/main.go:77:}}
```

<span class="caption">Listing 2-4: Accumulating into a map. This panics.</span>

```text
{{#include ../../listings/ch02/04-nil-map/output.txt}}
```

This is a **panic**: a run-time error that stops the program. Read it from
the top:

1. **`panic: assignment to entry in nil map`** is what went wrong.
2. **`goroutine 1 [running]:`** is which goroutine panicked. Goroutine 1 is
   always `main`. In Part III you will see dumps with many goroutines.
3. **`main.main()`** followed by **`/home/gopher/tally/main.go:79`** is the
   stack: the function and the exact line. The `+0x…` is an offset into the
   machine code, which you can ignore.
4. **`exit status 2`** is how `go run` reports that the program died.

`var revenue map[string]float64` declares a map but does not create one: its
value is `nil`. A nil map can be *read* (every key gives `0`), but writing to
it panics. Create it with `make`:

<span class="filename">File: main.go (end of main)</span>

```go
{{#include ../../listings/ch02/05-totals/main.go:79:}}
```

<span class="caption">Listing 2-5: make the map; sort the keys</span>

```text
{{#include ../../listings/ch02/05-totals/output.txt}}
```

The keys are sorted before printing because map iteration order is random.
Without the sort, the stores would come out in a different order on every
run, which is fine for a computer and maddening for a person diffing two
reports.

## Step 5: more than one number per group

We also want a count of sales per group, so the map value becomes a struct.
The natural thing to write does not compile:

<span class="filename">File: main.go (end of main)</span>

```go
{{#include ../../listings/ch02/06-map-field/main.go:84:}}
```

<span class="caption">Listing 2-6: Assigning to a field of a map entry</span>

```text
{{#include ../../listings/ch02/06-map-field/output.txt}}
```

A map stores its values *inside* its own memory, and moves them around as
it grows, so Go does not let you take the address of a map value or modify
one in place. The idiom is **copy, modify, write back**:

```go
r := groups[k] // a copy; the zero Row if k is new
r.Sales++
r.Revenue += s.Revenue()
groups[k] = r // store the updated copy
```

The zero value earns its keep again: a new key starts from an empty `Row`
with no special case. (The alternative is a `map[string]*Row` of pointers.
That works too, but it is more machinery than this needs.)

## Step 6: the real program

Time to put it together properly. `main.go` is getting long, and a Go
package can be split across any number of files in the same folder. They
all share one namespace, and the split is purely for humans. Here is the
finished tool in three files.

<span class="filename">File: sales.go</span>

```go
{{#include ../../listings/ch02/07-report/sales.go}}
```

<span class="caption">Listing 2-7a: Reading and validating sales</span>

`readSales` takes an **`io.Reader`**, not a file name. An `io.Reader` is
anything with a `Read` method: a file, a network connection, a gzip stream,
or a string in a test. This is the "small interfaces, defined by the user"
idea from Chapter 0 in action, and Chapter 6 explores it properly. The three
named results document what comes back.

<span class="filename">File: report.go</span>

```go
{{#include ../../listings/ch02/07-report/report.go}}
```

<span class="caption">Listing 2-7b: Grouping, sorting and printing</span>

- **`groupers`** is a map from flag value to *function*. Adding "group by
  month" is one line. Functions are values, so there is no need for a
  `switch` that keeps growing.
- **`slices.SortFunc`** takes a comparison function that returns a
  negative, zero or positive number. `cmp.Compare(b.Revenue, a.Revenue)`
  (note the swapped `b, a`) sorts descending, and **`cmp.Or`** returns its
  first non-zero argument, so it reads as "by revenue, then by name". This
  is how you write a multi-key `arrange(desc(revenue), store)` in Go.
- **`text/tabwriter`** aligns columns: write cells separated by `\t`, then
  `Flush`.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch02/07-report/main.go}}
```

<span class="caption">Listing 2-7c: Flags and the run function</span>

The `flag` package parses `-by store -top 3` style options and generates
`-h` help for free. The backquoted word in a flag's description becomes the
placeholder name in the help text.

The most important design decision is the split between `main` and `run`.
`main` is the only function that touches `os.Args`, `os.Exit` and
`log.Fatal`. `run` takes plain arguments and `io.Writer`s and **returns an
error**. That makes all the real work testable, and it is the shape of
nearly every Go command-line tool.

```text
{{#include ../../listings/ch02/07-report/output.txt}}
```

> [!WARNING]
> **Fighting the model.** It is tempting to call `log.Fatal` wherever
> something goes wrong, deep inside `readSales` or `summarize`. It
> "works", but now those functions can kill the whole program, cannot be
> tested (a test that calls them would exit), and cannot be reused by a
> caller that wants a different policy. Return errors up; decide what to do
> with them at the top.

## Step 7: tests

`run` and friends were designed to be tested, so let's test them.

<span class="filename">File: sales_test.go</span>

```go
{{#include ../../listings/ch02/08-tested/sales_test.go}}
```

<span class="filename">File: report_test.go</span>

```go
{{#include ../../listings/ch02/08-tested/report_test.go}}
```

<span class="caption">Listing 2-8: Tests for tally</span>

- `strings.NewReader` turns a string into an `io.Reader`, so `readSales`
  can be tested without touching the file system. That is the payoff of
  accepting an interface.
- Structs whose fields are all comparable can be compared with `==`, and
  `slices.Equal` compares slices element by element.
- `TestRunTop` runs the whole program against the real data and compares
  the output exactly. Tests that check complete output like this are often
  called *golden* tests.

```text
{{#include ../../listings/ch02/08-tested/output.txt}}
```

## How the other languages do it

For comparison, the same report in Python (standard library only) and in
dplyr. All three agree to the cent, which is itself a useful test.

<span class="filename">File: compare.py</span>

```python
{{#include ../../listings/ch02/09-compare-py/compare.py}}
```

```text
{{#include ../../listings/ch02/09-compare-py/output.txt}}
```

<span class="filename">File: compare.R</span>

```r
{{#include ../../listings/ch02/09-compare-r/compare.R}}
```

```text
{{#include ../../listings/ch02/09-compare-r/output.txt}}
```

The R version is the shortest, and for exploring data it is the right
tool. The Go version is the one you can hand to anyone as a single binary,
that tells you exactly which rows it skipped and why, and that will still
behave the same way in five years.

## Summary

- `os.Open` plus `defer f.Close()` is Go's `with open(...)`.
- Read input as a stream, stop on `io.EOF`, and convert raw records into
  typed structs at the edge of the program.
- Errors carry context (`fmt.Errorf("qty: %w", err)`); the caller chooses
  the policy (skip, report or stop).
- `make` maps before writing to them. Map values cannot be modified in
  place: copy, modify, write back.
- Sort map keys (or rows) before printing. `slices.SortFunc` with
  `cmp.Or(cmp.Compare(...), ...)` gives multi-key ordering.
- Keep `main` thin; put the work in `run(...) error` and test it.

**Exercises:** `parsesale`, `revenue`, `ranking`, and the checkpoint
`topwords`.

**Extend it yourself.** These are not graded, but each one exercises
something from this chapter:

1. Add `-by month`, using the first seven characters of the date.
2. Add an `avg` column: revenue per sale.
3. Add `-csv`, which writes the report as CSV using `encoding/csv`'s
   `Writer` instead of `tabwriter`.
4. Make `-strict` stop at the first bad row with a non-zero exit status.
