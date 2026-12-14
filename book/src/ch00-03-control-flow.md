# 0.3 Control Flow

Go has one loop keyword, `for`, and it covers every loop you need. `if` and
`switch` have a few small tricks that make code tighter than the Python
equivalent.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/07-control/main.go}}
```

<span class="caption">Listing 0-7: for, if and switch</span>

```text
{{#include ../../listings/ch00/07-control/output.txt}}
```

Points worth slowing down for:

- **`for range 3`** ranges over an integer, like Python's `range(3)`. The
  three-part `for i := 0; i < n; i++` loop still exists and is common in
  algorithm code where you need to control the index.
- **`for cond { }`** is a while loop, and `for { }` loops forever (leave it
  with `break` or `return`).
- **`if x := f(); x > 0 {`** runs a short statement before the condition.
  The variable exists only inside the `if`/`else`. You will see this most
  with errors: `if err := save(); err != nil { ... }`.
- **`switch` cases do not fall through.** No `break` needed. A case can list
  several values. A tagless `switch` is the idiomatic way to write a long
  `if`/`else if` chain.
- **No parentheses** around conditions, and the braces are always required,
  even for one-line bodies.

> [!NOTE]
> **Python instinct.** There is no `while`, no `do`, no list
> comprehension, and no ternary `a if c else b`. You write the loop or the
> `if`. That is a deliberate trade: Go code is longer than Python but
> reads the same way no matter who wrote it.

Exercises: `collatz` and `grades`.
