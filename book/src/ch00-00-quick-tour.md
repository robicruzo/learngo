# 0. Quick Tour

This chapter is a fast tour of the language. You already know what loops,
functions and dictionaries are, so instead of explaining concepts it shows
you Go's *version* of each one and points out where it differs from Python
and R. Expect to read it in an evening and come back to it as a reference.

By the end of the chapter you will have:

- created, run and built a Go program, and know what `go run` and
  `go build` actually do;
- met Go's types, its single loop keyword, multiple return values and
  errors-as-values;
- used slices, maps, structs, methods and an interface;
- started a few goroutines, the feature that most of Part III builds on;
- a list of the Python and R instincts most likely to trip you up;
- taken a short placement check that tells you which later chapters you
  can skim.

Every program here is a complete listing you can type and run. Create a
scratch folder for this chapter and work in it:

```text
$ mkdir -p ~/go-tour && cd ~/go-tour
```

> [!TIP]
> If you use VS Code, install the official **Go** extension. It installs
> `gopls`, the Go language server, which gives you completion,
> go-to-definition and inline errors. GoLand, Zed, Neovim and Helix all
> speak to `gopls` as well. Make sure your editor runs `gofmt` on save;
> nobody formats Go code by hand.

The exercises for this chapter are `hello` through `points`, in the order the sections introduce them. Run `learngo`
from the repository root whenever you reach the end of a section.
