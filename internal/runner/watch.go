package runner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"learngo/internal/course"
)

// Watch mode is a small event loop — the same shape you will write yourself
// in Part III of the book. Three event sources feed one select statement:
//
//	file changes ─┐
//	stdin lines  ─┼─► select ─► run tests / print hint / move on
//	ctx.Done()   ─┘
//
// Each source is a goroutine that owns its channel and closes (or stops
// sending) when ctx is cancelled.

// Watch runs the current exercise, re-runs it on every save, and moves on
// when the learner asks.
func Watch(ctx context.Context, root string, in io.Reader, out io.Writer) error {
	state, err := LoadState(root)
	if err != nil {
		return err
	}
	idx := state.Current()
	if idx < 0 {
		printAllDone(out, state)
		return nil
	}

	lines := readLines(ctx, in)
	var changes <-chan struct{}
	var stopWatching context.CancelFunc = func() {}
	defer func() { stopWatching() }()

	// show runs the exercise at idx and redraws the screen.
	show := func() Result {
		e := course.Exercises[idx]
		clearScreen(out)
		fmt.Fprintf(out, "━━ learngo ━━ exercise %d/%d: %s (chapter %d)\n", idx+1, len(course.Exercises), e.Name, e.Chapter)
		for _, f := range Files(root, e) {
			fmt.Fprintf(out, "   edit: %s\n", f)
		}
		fmt.Fprintln(out, "   running go test …")
		res := Run(ctx, root, e)
		if ctx.Err() != nil {
			return res
		}
		fmt.Fprintln(out)
		fmt.Fprint(out, indent(res.Output))
		fmt.Fprintln(out)
		state.MarkDone(e.Name, res.Passed)
		if err := state.Save(root); err != nil {
			fmt.Fprintln(out, "warning: could not save progress:", err)
		}
		if res.Passed {
			fmt.Fprintf(out, "✓ %s passes! (%s)\n", e.Name, res.Elapsed.Round(10*time.Millisecond))
			fmt.Fprintln(out, "  Tidy up if you like (gofmt runs on save in most editors), then type n + Enter for the next exercise.")
		} else {
			fmt.Fprintln(out, "✗ Not passing yet. Edit the file and save: the tests re-run automatically.")
		}
		fmt.Fprintln(out, "  commands: [n]ext  [h]int  [r]erun  [l]ist  [p]rogress  [q]uit   (letter + Enter)")
		return res
	}

	watchCurrent := func() {
		stopWatching()
		var wctx context.Context
		wctx, stopWatching = context.WithCancel(ctx)
		changes = pollDir(wctx, filepath.Join(root, "exercises", course.Exercises[idx].Dir), 300*time.Millisecond)
	}

	watchCurrent()
	last := show()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-changes:
			last = show()
		case line, ok := <-lines:
			if !ok {
				lines = nil // stdin closed: keep watching files only
				continue
			}
			switch strings.TrimSpace(strings.ToLower(line)) {
			case "q", "quit", "exit":
				return nil
			case "h", "hint":
				fmt.Fprintf(out, "\nHint for %s:\n%s\n\n", course.Exercises[idx].Name, indent(course.Exercises[idx].Hint))
			case "r", "rerun", "":
				last = show()
			case "l", "list":
				fmt.Fprintln(out)
				PrintList(out, state, idx)
			case "p", "progress":
				fmt.Fprintln(out)
				PrintProgress(out, state)
			case "n", "next":
				if !last.Passed {
					fmt.Fprintln(out, "This exercise is not passing yet; finish it first (or type h for a hint).")
					continue
				}
				next := nextUndone(state, idx)
				if next < 0 {
					printAllDone(out, state)
					return nil
				}
				idx = next
				watchCurrent()
				last = show()
			default:
				fmt.Fprintf(out, "Unknown command %q. Try n, h, r, l, p or q.\n", line)
			}
		}
	}
}

// nextUndone finds the next exercise after idx that is not done, wrapping
// around to the start so skipped-over exercises are not forgotten.
func nextUndone(s State, idx int) int {
	n := len(course.Exercises)
	for step := 1; step <= n; step++ {
		i := (idx + step) % n
		if !s.IsDone(course.Exercises[i].Name) {
			return i
		}
	}
	return -1
}

// readLines delivers stdin line by line. The channel is closed at EOF.
func readLines(ctx context.Context, in io.Reader) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		sc := bufio.NewScanner(in)
		for sc.Scan() {
			select {
			case ch <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

// pollDir sends on the returned channel whenever a .go file in dir changes.
// Polling is used (instead of OS file events) to stay standard-library only;
// a few hundred milliseconds is plenty for "I just pressed save".
func pollDir(ctx context.Context, dir string, every time.Duration) <-chan struct{} {
	ch := make(chan struct{}, 1)
	go func() {
		prev := snapshot(dir)
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				cur := snapshot(dir)
				if cur != prev {
					prev = cur
					select {
					case ch <- struct{}{}: // signal
					default: // a signal is already pending; coalesce
					}
				}
			}
		}
	}()
	return ch
}

// snapshot summarises the .go files in dir as a comparable string.
func snapshot(dir string) string {
	var b strings.Builder
	matches, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, m := range matches {
		if fi, err := os.Stat(m); err == nil {
			fmt.Fprintf(&b, "%s|%d|%d;", m, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return b.String()
}

func indent(s string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return ""
	}
	return "    " + strings.ReplaceAll(s, "\n", "\n    ") + "\n"
}

func clearScreen(out io.Writer) {
	if f, ok := out.(*os.File); ok {
		if fi, err := f.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprint(out, "\033[H\033[2J")
		}
	}
}

// PrintList prints every exercise with its status. cur marks the current one.
func PrintList(out io.Writer, s State, cur int) {
	chapter := -1
	for i, e := range course.Exercises {
		if e.Chapter != chapter {
			chapter = e.Chapter
			fmt.Fprintf(out, "Chapter %d\n", chapter)
		}
		mark := "  "
		if s.IsDone(e.Name) {
			mark = "✓ "
		}
		pointer := "  "
		if i == cur {
			pointer = "→ "
		}
		cp := ""
		if e.Checkpoint {
			cp = "  (checkpoint)"
		}
		fmt.Fprintf(out, "  %s%s%-14s exercises/%s%s\n", pointer, mark, e.Name, e.Dir, cp)
	}
}

func printAllDone(out io.Writer, s State) {
	fmt.Fprintln(out, "🎉 Every exercise currently in the course passes. Here is your skill map:")
	fmt.Fprintln(out)
	PrintProgress(out, s)
}
