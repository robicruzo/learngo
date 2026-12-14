// Package verify checks that everything the book promises actually runs:
// every listing produces the output printed in the book, every exercise
// fails as shipped and passes with its reference solution, and the
// embedded HTML book is up to date.
package verify

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// A check is one independent verification job.
type check struct {
	name string
	run  func(ctx context.Context) (skipped string, err error)
}

type outcome struct {
	name    string
	skipped string
	err     error
	elapsed time.Duration
}

// Main implements `learngo verify`.
func Main(ctx context.Context, root string, args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	update := fs.Bool("update", false, "rewrite listings' output.txt from actual output")
	only := fs.String("only", "", "run only one group: go, listings, exercises, book")
	jobs := fs.Int("j", runtime.NumCPU(), "number of checks to run in parallel")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var checks []check
	add := func(group string, cs []check, err error) error {
		if *only != "" && *only != group {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", group, err)
		}
		checks = append(checks, cs...)
		return nil
	}
	if err := add("go", goChecks(root), nil); err != nil {
		return err
	}
	ls, err := listingChecks(root, *update)
	if err := add("listings", ls, err); err != nil {
		return err
	}
	es, err := exerciseChecks(root)
	if err := add("exercises", es, err); err != nil {
		return err
	}
	if err := add("book", bookChecks(root), nil); err != nil {
		return err
	}

	results := runAll(ctx, checks, *jobs)

	var failed, skipped int
	for _, r := range results {
		switch {
		case r.err != nil:
			failed++
			fmt.Printf("✗ %s\n%s\n", r.name, indent(r.err.Error()))
		case r.skipped != "":
			skipped++
			fmt.Printf("- %s (skipped: %s)\n", r.name, r.skipped)
		default:
			fmt.Printf("✓ %s  %s\n", r.name, r.elapsed.Round(10*time.Millisecond))
		}
	}
	fmt.Printf("\n%d checks: %d passed, %d failed, %d skipped\n", len(results), len(results)-failed-skipped, failed, skipped)
	if failed > 0 {
		return fmt.Errorf("%d checks failed", failed)
	}
	return nil
}

// runAll runs checks with at most n in flight and returns results in the
// original order. A buffered channel works as a counting semaphore.
func runAll(ctx context.Context, checks []check, n int) []outcome {
	results := make([]outcome, len(checks))
	sem := make(chan struct{}, max(n, 1))
	var wg sync.WaitGroup
	for i, c := range checks {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			start := time.Now()
			skipped, err := c.run(ctx)
			results[i] = outcome{c.name, skipped, err, time.Since(start)}
		})
	}
	wg.Wait()
	return results
}

// goChecks: formatting and vet for the code that is supposed to be clean.
func goChecks(root string) []check {
	return []check{
		{"go: gofmt", func(ctx context.Context) (string, error) {
			out, err := command(ctx, root, nil, "gofmt", "-l", "cmd", "internal", "solutions", "datasets", "listings", "exercises")
			if err != nil {
				return "", fmt.Errorf("%v\n%s", err, out)
			}
			if strings.TrimSpace(out) != "" {
				return "", fmt.Errorf("these files need gofmt -w:\n%s", out)
			}
			return "", nil
		}},
		{"go: vet ./... (tool and dataset generator)", func(ctx context.Context) (string, error) {
			out, err := command(ctx, root, nil, "go", "vet", "./...")
			if err != nil {
				return "", fmt.Errorf("%v\n%s", err, out)
			}
			return "", nil
		}},
		{"go: test ./... (tool's own tests)", func(ctx context.Context) (string, error) {
			out, err := command(ctx, root, nil, "go", "test", "-count=1", "./...")
			if err != nil {
				return "", fmt.Errorf("%v\n%s", err, out)
			}
			return "", nil
		}},
	}
}

// goEnv is the environment for every go command we run: local toolchain
// only, no network, no workspace surprises.
func goEnv(extra ...string) []string {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		for _, k := range []string{"GOFLAGS=", "GOWORK=", "GOTOOLCHAIN=", "GOPROXY=", "GO111MODULE="} {
			if strings.HasPrefix(kv, k) {
				return true
			}
		}
		return false
	})
	return append(append(env, "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off"), extra...)
}

// command runs a program and returns its combined output.
func command(ctx context.Context, dir string, stdin io.Reader, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = goEnv()
	cmd.Stdin = stdin
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	cmd.WaitDelay = 5 * time.Second
	err := cmd.Run()
	return buf.String(), err
}

func indent(s string) string {
	s = strings.TrimRight(s, "\n")
	return "    " + strings.ReplaceAll(s, "\n", "\n    ")
}

// copyFile copies src to dst, creating dst's directory.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}
