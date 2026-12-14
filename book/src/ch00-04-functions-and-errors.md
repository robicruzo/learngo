# 0.4 Functions and Errors

## Functions

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/08-functions/main.go}}
```

<span class="caption">Listing 0-8: Functions, multiple results and closures</span>

```text
{{#include ../../listings/ch00/08-functions/output.txt}}
```

- Types come *after* names: `a, b int`. Read `func add(a, b int) int` as
  "add takes a and b, both ints, and returns an int".
- **Multiple results** replace tuples. `q, r := divmod(17, 5)`. The blank
  identifier `_` discards a result you do not need, and Go *makes* you
  discard explicitly. You cannot ignore a result by accident.
- **No default arguments, no keyword arguments, no overloading.** When a
  function grows many optional settings, Go code uses an options struct
  (Chapter 5).
- **Functions are values**, and closures capture variables by reference:
  `inc` updates the `counter` that lives in `main`.

> [!NOTE]
> **Python instinct.** `divmod(-7, 2)` in Python is `(-4, 1)`. In Go,
> `-7 / 2` is `-3` and `-7 % 2` is `-1`: integer division truncates toward
> zero. The `divmod` exercise has you write Python's behaviour in Go.

## Errors are values

This is the first big piece of the mental model. A Go function that can
fail returns an `error` as its **last** result, and the caller checks it
right away:

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/09-errors/main.go}}
```

<span class="caption">Listing 0-9: Returning, wrapping and checking errors</span>

```text
{{#include ../../listings/ch00/09-errors/output.txt}}
```

The pattern `if err != nil { return ..., err }` will appear hundreds of
times in your Go life. Some people find it verbose at first. Here is what
it buys you:

- **Every failure point is visible.** Read any Go function top to bottom and
  you can see every place it can fail and what happens when it does. No
  exception can come flying out of a call three levels down.
- **Errors carry context as they travel up.** `fmt.Errorf("parse percent
  %q: %w", s, err)` adds what *this* function was doing and wraps the
  original with `%w`. The final message reads like a sentence:
  `parse percent "abc": strconv.Atoi: parsing "abc": invalid syntax`.
- **Callers can still inspect the cause.** `errors.Is(err,
  strconv.ErrSyntax)` looks through the wrapping.

> [!IMPORTANT]
> **The model.** An `error` is just a value of an interface type with one
> method, `Error() string`. There is nothing magic about it. You can store
> it, compare it, wrap it, return it, put it in a slice. Chapter 7 builds
> custom error types on top of this.

Go does have `panic`, but it is for bugs: an index out of range, a nil map
write, "this cannot happen". It is not for "the file was missing". You will
see panics in Chapter 2, and learn to read them.

Exercises: `divmod` and `parseage`.
