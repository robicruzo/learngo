# 0.2 Values, Types and Strings

Go is statically typed: every variable has one type, fixed at compile time.
Most of the time you do not write the type down, because `:=` infers it.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/03-values/main.go}}
```

<span class="caption">Listing 0-3: Variables, constants and zero values</span>

```text
{{#include ../../listings/ch00/03-values/output.txt}}
```

The core types you will use constantly:

| Go | Python / R | Notes |
|---|---|---|
| `int` | `int` / integer | 64 bits on every machine you will use; **overflows silently** |
| `float64` | `float` / double | the default float; `float32` exists for memory-tight code |
| `string` | `str` / character | immutable bytes, usually UTF-8; see below |
| `bool` | `bool` / logical | `true`, `false`; no truthiness, so `if n` does not compile |
| `byte`, `rune` | — | aliases for `uint8` and `int32`: a byte, and a Unicode code point |

Two ideas from the mental model show up already:

- **Zero values.** A declared variable is never "undefined". `var count int`
  is `0`, a string is `""`, a bool is `false`. In Python you would write
  `count = 0`; in Go, the zero value *is* the sensible starting point, and
  well-designed types make their zero value useful too.
- **Explicitness.** Go has no truthiness, no implicit conversions, and
  unused variables are compile errors. All of these make you say what you
  mean.

## Go will not convert numbers for you

Here is a program a Python programmer writes without thinking:

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/04-mismatch/main.go}}
```

<span class="caption">Listing 0-4: Mixing int and float64. This does not compile.</span>

```text
{{#include ../../listings/ch00/04-mismatch/output.txt}}
```

Read the error slowly, because they are all shaped like this:
`./main.go:11:10` is the file, line and column; then comes what is wrong
(`invalid operation`), where (`count * price`), and why (`mismatched types
int and float64`).

Notice what the compiler did *not* complain about: line 10, `total / count`.
Both are `int`, so that is integer division, and `average` is `2`, not
`2.5`. Python 3 changed `/` to always return a float precisely because this
trips people up. In Go, the types decide.

The fix is an explicit conversion, written `T(x)`:

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/05-convert/main.go}}
```

<span class="caption">Listing 0-5: Explicit conversions</span>

```text
{{#include ../../listings/ch00/05-convert/output.txt}}
```

> [!NOTE]
> **Constants are exact.** An early draft of this listing wrote
> `int(2.99)` directly, and the compiler refused: `cannot convert 2.99
> (untyped float constant) to type int`. Constants in Go are exact values
> computed at compile time, and the compiler will not silently drop the
> fraction from one. A *variable* holding 2.99 can be converted, and that
> truncates toward zero.

## Strings are bytes

A Go `string` is an immutable sequence of **bytes**, conventionally UTF-8.
This is the single biggest difference from Python's `str` (a sequence of code
points) and R's character vectors.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/06-strings/main.go}}
```

<span class="caption">Listing 0-6: Strings, bytes and runes</span>

```text
{{#include ../../listings/ch00/06-strings/output.txt}}
```

What to take away:

- `len(s)` is a byte count. `"héllo, 世界"` has 9 characters but 14 bytes,
  because `é` takes 2 bytes and each Chinese character takes 3.
- `s[i]` is a byte, and `s[1]` is half of the `é`. Index strings by byte
  only when you know the text is ASCII.
- `for i, r := range s` decodes UTF-8 for you: `r` is a `rune`, and `i`
  jumps by the width of each character (0, 1, 3 in the listing).
- `[]rune(s)` converts to code points when you need random access by
  character. The `reverse` exercise needs exactly this.
- Python's string methods live in the `strings` package as functions:
  `strings.ToUpper(s)`, not `s.upper()`.

Chapter 4 goes deeper, including when to use `[]byte` instead of `string`.
