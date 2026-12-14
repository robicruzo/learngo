# 0.6 Structs, Methods and Interfaces

## Structs and methods

Go has no classes. It has **structs** (named collections of fields) and
**methods** (functions attached to a type).

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/12-structs/main.go}}
```

<span class="caption">Listing 0-12: Structs, methods and pointers</span>

```text
{{#include ../../listings/ch00/12-structs/output.txt}}
```

- **Capitalisation is visibility.** `Point`, `X` and `Dist` are exported
  (usable from other packages); a lowercase name is private to its package.
  There is no `public` keyword and no `_private` convention.
- **Structs are values.** `c := a` copies every field. This is very
  different from Python, where assignment shares the object.
- **Pointers share.** `&a` is the address of `a`, and `p := &a` lets you
  change `a` through `p`. There is no pointer arithmetic, so pointers in Go
  are about *sharing* and *mutation*, not memory tricks.
- **Value or pointer receiver?** `Dist` reads the point, so it takes a copy
  (`p Point`). `Move` changes it, so it takes a pointer (`p *Point`). Go
  inserts the `&` for you when you call `a.Move(...)`. The `points`
  exercise is about what happens when you get this wrong.

## Interfaces

An interface is a list of method signatures. Any type with those methods
**automatically** satisfies it: there is no `implements` declaration.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/13-interfaces/main.go}}
```

<span class="caption">Listing 0-13: An interface, satisfied implicitly</span>

```text
{{#include ../../listings/ch00/13-interfaces/output.txt}}
```

`Rect` and `Circle` never mention `Shape`. They have an `Area() float64`
method, so they are shapes. You met one interface already: `Point` has a
`String() string` method, which makes it a `fmt.Stringer`, and that is why
`fmt.Println(a)` printed `(1, 2)`.

> [!IMPORTANT]
> **The model.** Because satisfaction is implicit, interfaces in Go are
> usually **small** (often one method) and **defined by the code that uses
> them**, not by the code that implements them. `io.Reader` has one
> method, and hundreds of types satisfy it without knowing it exists.
> Chapter 6 is all about this.

Exercise: `points`.
