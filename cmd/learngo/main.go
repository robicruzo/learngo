// Command learngo is the companion tool for the book "Thinking in Go".
//
//	learngo               watch mode: work through the exercises in order
//	learngo book          read the book offline in your browser
//	learngo list          list exercises and their status
//	learngo hint [name]   show a hint (default: current exercise)
//	learngo run [name]    run one exercise's tests once
//	learngo progress      show your skill map
//	learngo solution name show the reference solution (after you solve it)
//	learngo reset name    restore an exercise to its original state (uses git)
//
// Maintainer commands:
//
//	learngo verify        check listings, exercises, solutions and the book
//	learngo build-book    rebuild the embedded HTML book (needs mdbook)
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"learngo/internal/bookhtml"
	"learngo/internal/course"
	"learngo/internal/runner"
	"learngo/internal/verify"
)

const usage = `learngo — companion tool for "Thinking in Go"

usage:
  learngo                 watch mode: fix exercises one at a time (same as: learngo watch)
  learngo book [-addr a]  serve the book offline and open it in your browser
  learngo list            list all exercises and their status
  learngo hint [name]     show a hint for an exercise (default: the current one)
  learngo run [name]      run an exercise's tests once (default: the current one)
  learngo progress        show your skill map
  learngo solution name   print the reference solution for a finished exercise
  learngo reset name      restore an exercise to its original state (git checkout)

maintainers:
  learngo verify [-update] [-only listings|exercises|book|scripts]
  learngo build-book
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "learngo:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cmd := "watch"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	if cmd == "help" || cmd == "-h" || cmd == "--help" {
		fmt.Print(usage)
		return nil
	}
	if cmd == "book" {
		return serveBook(ctx, args) // works from anywhere: the book is embedded
	}

	root, err := runner.FindRoot(".")
	if err != nil {
		return err
	}

	switch cmd {
	case "watch":
		return runner.Watch(ctx, root, os.Stdin, os.Stdout)
	case "list":
		s, err := runner.LoadState(root)
		if err != nil {
			return err
		}
		runner.PrintList(os.Stdout, s, s.Current())
		return nil
	case "progress":
		s, err := runner.LoadState(root)
		if err != nil {
			return err
		}
		runner.PrintProgress(os.Stdout, s)
		return nil
	case "hint":
		e, err := pick(root, args)
		if err != nil {
			return err
		}
		fmt.Printf("Hint for %s:\n\n%s\n", e.Name, e.Hint)
		return nil
	case "run":
		e, err := pick(root, args)
		if err != nil {
			return err
		}
		res := runner.Run(ctx, root, e)
		fmt.Print(res.Output)
		s, err := runner.LoadState(root)
		if err != nil {
			return err
		}
		s.MarkDone(e.Name, res.Passed)
		if err := s.Save(root); err != nil {
			return err
		}
		if !res.Passed {
			return fmt.Errorf("%s is not passing yet (try: learngo hint %s)", e.Name, e.Name)
		}
		fmt.Printf("✓ %s passes!\n", e.Name)
		return nil
	case "solution":
		return showSolution(root, args)
	case "reset":
		return reset(root, args)
	case "verify":
		return verify.Main(ctx, root, args)
	case "build-book":
		return verify.BuildBook(ctx, root)
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", cmd)
	}
}

// pick returns the named exercise, or the current one when no name is given.
func pick(root string, args []string) (course.Exercise, error) {
	if len(args) > 0 {
		e, _, ok := course.ExerciseByName(args[0])
		if !ok {
			return e, fmt.Errorf("no exercise named %q (see: learngo list)", args[0])
		}
		return e, nil
	}
	s, err := runner.LoadState(root)
	if err != nil {
		return course.Exercise{}, err
	}
	i := s.Current()
	if i < 0 {
		return course.Exercise{}, errors.New("all exercises are done; name one explicitly")
	}
	return course.Exercises[i], nil
}

func showSolution(root string, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: learngo solution <name>")
	}
	e, _, ok := course.ExerciseByName(args[0])
	if !ok {
		return fmt.Errorf("no exercise named %q", args[0])
	}
	s, err := runner.LoadState(root)
	if err != nil {
		return err
	}
	if !s.IsDone(e.Name) && !confirm(fmt.Sprintf("%s is not solved yet. Peek at the solution anyway?", e.Name)) {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(root, "solutions", e.Dir, "*.go"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, f)
		fmt.Printf("── %s ──\n%s\n", rel, data)
	}
	return nil
}

func reset(root string, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: learngo reset <name>")
	}
	e, _, ok := course.ExerciseByName(args[0])
	if !ok {
		return fmt.Errorf("no exercise named %q", args[0])
	}
	dir := filepath.Join("exercises", e.Dir)
	if !confirm(fmt.Sprintf("Discard your changes in %s and restore the original?", dir)) {
		return nil
	}
	cmd := exec.Command("git", "checkout", "--", dir)
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git checkout failed: %w", err)
	}
	s, err := runner.LoadState(root)
	if err != nil {
		return err
	}
	s.MarkDone(e.Name, false)
	fmt.Println("Restored", dir)
	return s.Save(root)
}

func confirm(question string) bool {
	fmt.Printf("%s [y/N] ", question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.EqualFold(strings.TrimSpace(line), "y")
}

// serveBook serves the embedded book over HTTP on the loopback interface.
func serveBook(ctx context.Context, args []string) error {
	fset := flag.NewFlagSet("book", flag.ContinueOnError)
	addr := fset.String("addr", "127.0.0.1:3737", "address to listen on")
	noOpen := fset.Bool("no-open", false, "do not open a browser")
	if err := fset.Parse(args); err != nil {
		return err
	}
	book := bookhtml.FS()
	if _, err := fs.Stat(book, "index.html"); err != nil {
		return errors.New("the embedded book is empty; run: go run ./cmd/learngo build-book")
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		// The default port is taken (maybe another learngo book): pick any free port.
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	url := "http://" + ln.Addr().String() + "/"
	srv := &http.Server{Handler: http.FileServerFS(book), ReadHeaderTimeout: 5 * time.Second}

	fmt.Printf("Thinking in Go is at %s  (Ctrl-C to stop)\n", url)
	if !*noOpen {
		openBrowser(url)
	}

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start() // best effort: the URL is printed anyway
}
