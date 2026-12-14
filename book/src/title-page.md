# Thinking in Go

*From "I can solve LeetCode mediums in Python" to "I can build, test and ship
concurrent Go programs, and I know why they look the way they do."*

This book has two halves that work together:

- **The book you are reading.** Every chapter is driven by a concrete problem.
  New features arrive because the problem needs them. Every code listing is a
  real program that is compiled and run by a checker before the book is built,
  and the output you see under it is what it actually printed.
- **The exercises** in the `exercises/` folder: small broken Go packages that
  you fix until their tests pass. The `learngo` tool runs them, gives hints,
  and tracks your progress on a skill map.

```text
$ learngo book        # this book, offline, in your browser
$ learngo             # start (or continue) the exercises
```

The book targets **Go 1.27**. It uses only the standard library, apart from one
vendored package later on, so nothing in it needs the network.

Start with [Before You Begin](introduction.md).
