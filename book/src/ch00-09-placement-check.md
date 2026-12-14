# 0.9 Placement Check

Nine short programs. For each one, **predict the output before you open
the answer**. Write your prediction down; "I sort of knew" does not count.
Your results tell you which later chapters you can skim and which to read
slowly.

These are not questions about Chapter 0. Some cover material from much
later in the book. Getting them wrong now is expected; the point is to find
out where you stand.

## 1. Appending to a sub-slice

```go
{{#include ../../listings/ch00/placement/q1-append/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q1-append/output.txt}}
```

`b` shares `a`'s backing array, and has room to grow (capacity 3), so
`append` writes `99` into `a[2]`. **Chapter 3.**
</details>

## 2. Bytes and characters

```go
{{#include ../../listings/ch00/placement/q2-bytes/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q2-bytes/output.txt}}
```

`ï` is two bytes in UTF-8, so the string is 6 bytes long, and `s[2]` is the
first byte of `ï`, not the character. **Chapter 4.**
</details>

## 3. A method that does nothing?

```go
{{#include ../../listings/ch00/placement/q3-receiver/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q3-receiver/output.txt}}
```

`Inc` has a value receiver, so it increments a copy. **Chapter 5.**
</details>

## 4. Is the error nil?

```go
{{#include ../../listings/ch00/placement/q4-nil-interface/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q4-nil-interface/output.txt}}
```

An interface value holds a *type* and a *value*. This one holds type
`*NotFound` and a nil pointer, and an interface is only `nil` when both are
empty. This is one of Go's most famous gotchas. **Chapters 6 and 7.**
</details>

## 5. Wrapped errors

```go
{{#include ../../listings/ch00/placement/q5-wrap/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q5-wrap/output.txt}}
```

`%w` wraps: `errors.Is` looks inside, while `==` compares the outer value
only. **Chapter 7.**
</details>

## 6. A generic function

```go
{{#include ../../listings/ch00/placement/q6-generic/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q6-generic/output.txt}}
```

`T` is inferred separately for each call: `int`, then `float64` (because
`1.5` forces it). **Chapter 8.**
</details>

## 7. Sending on a channel

```go
{{#include ../../listings/ch00/placement/q7-deadlock/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q7-deadlock/output.txt}}
```

An unbuffered send waits for a receiver, and the only goroutine that could
receive is the one that is stuck sending. The runtime notices that *every*
goroutine is blocked and stops the program. **Chapter 11.**
</details>

## 8. Draining a closed channel

```go
{{#include ../../listings/ch00/placement/q8-closed/main.go}}
```

<details><summary>Answer</summary>

```text
{{#include ../../listings/ch00/placement/q8-closed/output.txt}}
```

Buffered values survive `close`; `range` drains them and stops. Receiving
from a closed, empty channel never blocks: it returns the zero value and
`ok == false`. **Chapter 11.**
</details>

## 9. Is this program correct?

```go
{{#include ../../listings/ch00/placement/q9-race/main.go}}
```

<details><summary>Answer</summary>

No. A thousand goroutines do `n++` on the same variable at the same time,
which is a **data race**: the result might be 1000, or not, and it can
change from run to run. The race detector proves it (one sample run, with
the repeated reports cut):

```text
{{#include ../../listings/ch00/placement/q9-race/output.txt}}
```

**Chapters 10 and 15.**
</details>

## What your score means

| You got right | Suggestion |
|---|---|
| 1–3 | Read Part II carefully, in order. This is the normal starting point. |
| 4–6 | Skim Chapters 3 and 5; read Chapters 6–8 properly. |
| 7–9 | Skim Part II's concept chapters, but do their exercises and the Chapter 9 project. Your weak spots are probably in Part III. |

Whatever your score, do Chapters 1 and 2 next. They set up the way of
working, test first, that the rest of the book assumes.
