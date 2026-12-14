# 0.8 Instincts That Will Mislead You

You have good instincts from Python and R. Most of them transfer. These do
not, and each one costs beginners real debugging time. Skim the table now
and come back to it when something surprises you.

| Your instinct | What Go actually does | Where you meet it |
|---|---|---|
| Unused variables and imports are harmless | **Compile errors** (Listing 0-15) | everywhere |
| `/` on numbers gives a float | `int / int` is integer division; `-7 / 2` is `-3` (truncates toward zero) | 0.2, `divmod` |
| Mixed arithmetic just works | No implicit conversions: `int * float64` does not compile | 0.2, `conversions` |
| `len(s)` counts characters | It counts **bytes** in the UTF-8 encoding | 0.2, `reverse`, Ch. 4 |
| `list.append(x)` modifies the list | `append` **returns** the slice; you must keep it | 0.5, `appending` |
| Slicing makes a copy | `s[a:b]` **shares** the underlying array | Ch. 1, Ch. 3 |
| Assignment shares objects | Structs and arrays are **copied** on assignment; maps and slices share their contents | 0.6, Ch. 5 |
| Dicts remember insertion order | Map iteration order is **random** | 0.5, `sortedkeys` |
| A missing key raises `KeyError` | A missing key gives the **zero value**; use `v, ok := m[k]` | 0.5 |
| An empty dict is ready to use | A `nil` map **panics** on write; `make` it first | 0.5, Ch. 2 |
| Exceptions handle failures | Errors are **returned values**; `panic` is for bugs | 0.4, Ch. 7 |
| Truthiness: `if items:` | No truthiness; write `if len(items) > 0` | 0.3 |
| Classes, inheritance, `self` | Structs, methods, embedding; the receiver is named explicitly | 0.6, Ch. 5–6 |
| Declare which interfaces you implement | Interfaces are satisfied **implicitly** | 0.6, Ch. 6 |
| `async`/`await` for concurrency | Goroutines block normally; any function can run concurrently | 0.7, Part III |
| Vectorise instead of looping | Loops are compiled and fast; clear loops are idiomatic | throughout |
| `None` means "nothing here" | Use the zero value, or `(value, ok)`, or `(value, error)` | throughout |

The first row deserves a listing of its own, because it surprises everyone:

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/15-unused/main.go}}
```

<span class="caption">Listing 0-15: An unused import and an unused variable</span>

```text
{{#include ../../listings/ch00/15-unused/output.txt}}
```

> [!IMPORTANT]
> **The model.** Why make this an error rather than a warning? Because on
> a large team, warnings are ignored, and an unused variable is very often
> a *bug*: you computed something and forgot to use it. The `shadowing`
> exercise is exactly that bug. Making it an error keeps every Go codebase
> free of dead imports and half-finished thoughts. While experimenting, you
> can silence it with `_ = name`.
