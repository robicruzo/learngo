# 0.7 A Taste of Concurrency

Part III is about concurrency, but you should see it now, because it is the
second half of the mental model and the reason many people pick Go.

A **goroutine** is a function running independently of the code that
started it. Starting one costs a few kilobytes of memory, so a program can
easily run thousands. The Go runtime schedules goroutines across all your
CPU cores.

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/14-goroutines/main.go}}
```

<span class="caption">Listing 0-14: Five slow jobs at once</span>

```text
{{#include ../../listings/ch00/14-goroutines/output.txt}}
```

Five jobs of 100 ms each finished in about 100 ms, not 500. A few things
to notice:

- `wg.Go(f)` (new in Go 1.25) starts `f` in a goroutine and registers it
  with the `WaitGroup`; `wg.Wait()` blocks until all of them return.
- Each goroutine writes to **its own** element of `results`. That is what
  makes this program correct. If they all appended to one shared slice at
  once, you would have a *data race*, and Chapter 10 shows you exactly
  what that looks like and how `go run -race` catches it.
- The loop variable `i` is a fresh variable on each iteration (since Go
  1.22), so each closure sees its own `i`.

> [!NOTE]
> **Python instinct.** This is not `asyncio`. There is no `async`, no
> `await`, and no split between "async" and normal functions: any function
> can be run as a goroutine, and blocking calls (sleeping, reading a file,
> waiting on the network) simply block that one goroutine while others
> keep running. And unlike Python threads, goroutines run in parallel on
> every core. There is no global interpreter lock.

That is all for now. The second half of the model, *communicating* between
goroutines over channels and making sure every goroutine ends, waits for
Part III.
