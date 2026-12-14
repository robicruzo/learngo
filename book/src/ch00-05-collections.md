# 0.5 Slices and Maps

Go has two workhorse collections: the **slice** (your `list`, your R
vector) and the **map** (your `dict`, your named list).

## Slices

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/10-slices/main.go}}
```

<span class="caption">Listing 0-10: Slices</span>

```text
{{#include ../../listings/ch00/10-slices/output.txt}}
```

- `[]int{5, 2, 8}` is a slice literal. All elements share one type.
- **`append` returns the slice.** Always write `s = append(s, x)`. Under the
  hood, a slice is a small view onto an array; when the array is full,
  `append` allocates a bigger one and returns a view of *that*. If you
  forget to keep the result, the compiler stops you, which is what the
  `appending` exercise is about.
- Slicing `s[1:3]` is half-open, like Python, and indices start at 0, unlike
  R. There are no negative indices: the last element is `s[len(s)-1]`.
- A slice expression does **not** copy. `t := s[1:3]` shares memory with
  `s`. Chapter 1 hits a bug caused by this, and Chapter 3 explains it fully.
- The `slices` package (`slices.Sort`, `slices.Contains`, `slices.Max`,
  `slices.Index`, …) holds the everyday algorithms.
- A `nil` slice is a perfectly good empty slice: `len` is 0, `range` does
  nothing, and `append` works.

## Maps

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/11-maps/main.go}}
```

<span class="caption">Listing 0-11: Maps, counting and grouping</span>

```text
{{#include ../../listings/ch00/11-maps/output.txt}}
```

Here is the same thing in Python and in dplyr, for comparison:

<span class="filename">File: compare.py</span>

```python
{{#include ../../listings/ch00/11-maps-py/compare.py}}
```

```text
{{#include ../../listings/ch00/11-maps-py/output.txt}}
```

<span class="filename">File: compare.R</span>

```r
{{#include ../../listings/ch00/11-maps-r/compare.R}}
```

```text
{{#include ../../listings/ch00/11-maps-r/output.txt}}
```

Three Go map facts that differ from Python:

1. **A missing key returns the zero value.** `counts[w]++` works on a new
   word because `counts[w]` starts at 0, so there is no `defaultdict` and no
   `KeyError`. Use the *comma ok* form, `v, ok := m[k]`, when you need to
   know whether the key was really there.
2. **Iteration order is random**, on purpose, and changes from run to run.
   Python dicts keep insertion order and R keeps names in order; Go does
   neither. When order matters, sort the keys:
   `slices.Sorted(maps.Keys(m))`.
3. **A `nil` map can be read but not written.** `var m map[string]int`
   declares a nil map, and `m["x"] = 1` panics. Create maps with
   `make(map[string]int)` or a literal `map[string]int{}`.

> [!NOTE]
> **R instinct.** The tidyverse version is one pipeline of verbs. In Go you
> write the loop. Loops are fast here (compiled code, no interpreter), so
> "vectorise everything" is not a Go virtue. Clear loops are.

Exercises: `appending`, `wordcount` and `sortedkeys`.
