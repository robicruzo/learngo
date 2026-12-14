# 0.1 Running Go Code

Every Go program lives in a **module**: a folder with a `go.mod` file that
names the module and the Go version it needs. Make one, then write the
program:

<span class="filename">File: main.go</span>

```go
{{#include ../../listings/ch00/01-hello/main.go}}
```

<span class="caption">Listing 0-1: Hello, Gopher</span>

```text
{{#include ../../listings/ch00/01-hello/output.txt}}
```

There is already a lot of Go here:

- `package main` says this folder builds an **executable**. Any other
  package name builds a library that other code imports.
- `import "fmt"` brings in the standard library's formatting package. Every
  name you use from it is qualified: `fmt.Println`, never a bare `Println`.
- `func main()` is where the program starts. It takes no arguments and
  returns nothing; command-line arguments live in `os.Args`, and you set an
  exit code with `os.Exit`.
- No semicolons and no `if __name__ == "__main__"`. The opening brace *must*
  sit on the same line as `func main()`; that is a rule of the grammar, not
  a style choice.

The `go mod init` message suggests `go mod tidy`. You will need that once
your module has dependencies. Right now it has none.

## go run versus go build

`go run .` compiles the package in the current folder and runs it. It feels
like running a script because compilation is fast and cached. `go build`
does the compiling part and leaves you a binary:

```text
{{#include ../../listings/ch00/02-build/output.txt}}
```

<span class="caption">Listing 0-2: Building a binary</span>

<figure>
<img class="diagram" src="img/go-build.svg" alt="go build turns a module into one native executable that runs anywhere without Go installed; go run builds into a temporary directory, runs, and discards the binary.">
<figcaption>Figure 0-2: What go build and go run do.</figcaption>
</figure>

`./hello` is a native executable with the Go runtime linked in. Copy it to
another machine with the same operating system and CPU architecture and it
runs: no Go, no interpreter, no virtual environment. Cross-compiling is one
environment variable away (`GOOS=linux GOARCH=amd64 go build`). This is a
big part of why infrastructure tools are written in Go.

> [!NOTE]
> **Python instinct.** There is no REPL, and no notebook. The Go workflow is
> edit → save → `go run .` (or `go test`), in a loop that takes well under a
> second. Chapter 1 makes that loop the centre of how you work.

## The tools you will use every day

| Command | What it does |
|---|---|
| `go run .` | compile and run the package in this folder |
| `go build` | compile; leave a binary named after the module |
| `go test` | run the tests in this folder (Chapter 1) |
| `gofmt -w .` | format every file; there is exactly one Go style |
| `go vet` | find suspicious code the compiler allows |
| `go doc fmt.Println` | documentation for anything, offline |

`go doc` deserves a special mention because it works offline and is fast.
`go doc strings` lists the `strings` package; `go doc strings.Fields` shows
one function. Use it constantly.
