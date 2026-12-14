package verify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// A listing is a directory under listings/ holding exactly the files a
// reader would have in their own project folder, plus two files of ours:
//
//	listing.json  how to run it (see Listing)
//	output.txt    the transcript the book prints, checked byte for byte
//
// Each run happens in a fresh temporary directory with its own go.mod,
// so paths, module names and error messages match what the reader sees.
type Listing struct {
	// Module is the module path written to go.mod. Default "example".
	Module string `json:"module"`
	// NoMod skips writing go.mod (for listings that run `go mod init`).
	NoMod bool `json:"nomod"`
	// Data files to copy into the project, relative to the listing dir.
	Data []string `json:"data"`
	// Commands to run, in order. Default: ["go run ."]. A command written
	// with a leading "! " must fail (exit non-zero); the "!" is not shown.
	Commands []string `json:"commands"`
	// Stdin is fed to the last command.
	Stdin string `json:"stdin"`
	// Fail means the last command must exit non-zero (a compile error,
	// a failing test, a panic). All earlier commands must succeed.
	Fail bool `json:"fail"`
	// Contains switches from an exact transcript to required substrings,
	// for output that legitimately varies between runs (race reports,
	// timings). output.txt then holds one sample run, for the book.
	Contains []string `json:"contains"`
}

const listingFile = "listing.json"

func listingChecks(root string, update bool) ([]check, error) {
	base := filepath.Join(root, "listings")
	var checks []check
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		var hasCode, hasMeta bool
		for _, e := range entries {
			switch {
			case e.Name() == listingFile:
				hasMeta = true
			case strings.HasSuffix(e.Name(), ".go"), strings.HasSuffix(e.Name(), ".py"), strings.HasSuffix(e.Name(), ".R"):
				hasCode = true
			}
		}
		rel, _ := filepath.Rel(base, path)
		switch {
		case hasMeta:
			checks = append(checks, check{"listing " + rel, func(ctx context.Context) (string, error) {
				return runListing(ctx, path, update)
			}})
		case hasCode && path != base:
			checks = append(checks, check{"listing " + rel, func(context.Context) (string, error) {
				return "", fmt.Errorf("has code but no %s, so nothing checks it", listingFile)
			}})
		}
		return nil
	})
	return checks, err
}

func runListing(ctx context.Context, dir string, update bool) (string, error) {
	var l Listing
	data, err := os.ReadFile(filepath.Join(dir, listingFile))
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(data, &l); err != nil {
		return "", fmt.Errorf("%s: %w", listingFile, err)
	}
	if l.Module == "" {
		l.Module = "example"
	}
	if len(l.Commands) == 0 {
		l.Commands = []string{"go run ."}
	}

	// Skip listings whose interpreter is not installed (Python/R comparisons).
	for _, c := range l.Commands {
		tool := strings.Fields(strings.TrimPrefix(c, "! "))[0]
		if tool == "python3" || tool == "Rscript" {
			if _, err := exec.LookPath(tool); err != nil {
				return tool + " not installed", nil
			}
		}
	}

	work, err := os.MkdirTemp("", "learngo-listing-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	project := filepath.Join(work, l.Module)
	if err := os.MkdirAll(project, 0o755); err != nil {
		return "", err
	}

	// Copy the reader's files (everything but our metadata).
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if rel == listingFile || rel == "output.txt" {
			return nil
		}
		return copyFile(path, filepath.Join(project, rel))
	})
	if err != nil {
		return "", err
	}
	for _, d := range l.Data {
		if err := copyFile(filepath.Join(dir, d), filepath.Join(project, filepath.Base(d))); err != nil {
			return "", fmt.Errorf("data file: %w", err)
		}
	}
	if !l.NoMod {
		gomod := fmt.Sprintf("module %s\n\ngo 1.27.0\n", l.Module)
		if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte(gomod), 0o644); err != nil {
			return "", err
		}
	}

	var transcript strings.Builder
	for i, c := range l.Commands {
		last := i == len(l.Commands)-1
		mustFail := last && l.Fail
		if rest, ok := strings.CutPrefix(c, "! "); ok {
			c, mustFail = rest, true
		}
		args, err := splitCommand(c)
		if err != nil {
			return "", err
		}
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		if strings.HasPrefix(args[0], "./") {
			cmd.Path = filepath.Join(project, args[0])
		}
		cmd.Dir = project
		cmd.Env = goEnv()
		if last && l.Stdin != "" {
			cmd.Stdin = strings.NewReader(l.Stdin)
		}
		out, runErr := cmd.CombinedOutput()
		fmt.Fprintf(&transcript, "$ %s\n%s", c, out)
		var exitErr *exec.ExitError
		switch {
		case runErr != nil && !errors.As(runErr, &exitErr):
			return "", fmt.Errorf("%s: %w", c, runErr)
		case runErr != nil && !mustFail:
			return "", fmt.Errorf("%q failed unexpectedly:\n%s", c, out)
		case runErr == nil && mustFail:
			return "", fmt.Errorf("%q was expected to fail but succeeded:\n%s", c, out)
		}
	}

	got := normalize(transcript.String(), work, l.Module, l.Fail || len(l.Contains) > 0)
	goldenPath := filepath.Join(dir, "output.txt")
	var missing []string
	for _, want := range l.Contains {
		if !strings.Contains(got, want) {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("output lacks %q:\n%s", missing, got)
	}
	if update {
		if _, err := os.Stat(goldenPath); err == nil && len(l.Contains) > 0 {
			return "", nil // keep the curated sample run
		}
		return "", os.WriteFile(goldenPath, []byte(got), 0o644)
	}
	if len(l.Contains) > 0 {
		return "", nil
	}
	want, err := os.ReadFile(goldenPath)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("no output.txt yet; run: learngo verify -update -only listings\n--- actual output ---\n%s", got)
	}
	if err != nil {
		return "", err
	}
	if string(want) != got {
		return "", fmt.Errorf("output differs from output.txt:\n%s", diffLines(string(want), got))
	}
	return "", nil
}

var (
	reTestTime   = regexp.MustCompile(`(\t|\()\d+\.\d+s(\)|\n|$)`)
	reCached     = regexp.MustCompile(`\t\(cached\)`)
	reHex        = regexp.MustCompile(`0x[0-9a-f]+`)
	reGoroutines = regexp.MustCompile(`[Gg]oroutine \d+`)
)

// normalize removes what legitimately differs between machines and runs:
// temp-dir paths, GOROOT, test timings, and (for failing runs) addresses.
func normalize(s, work, module string, failing bool) string {
	home := "/home/gopher"
	for _, p := range []string{"/private" + work, work} {
		s = strings.ReplaceAll(s, p, home)
	}
	if resolved, err := filepath.EvalSymlinks(work); err == nil {
		s = strings.ReplaceAll(s, resolved, home)
	}
	s = strings.ReplaceAll(s, runtime.GOROOT(), "/usr/local/go")
	s = reCached.ReplaceAllString(s, "\t0.00s")
	s = reTestTime.ReplaceAllString(s, "${1}0.00s${2}")
	if failing {
		s = reHex.ReplaceAllString(s, "0x…")
		// Goroutine 1 is always main; other numbers vary between runs.
		s = reGoroutines.ReplaceAllStringFunc(s, func(g string) string {
			if strings.HasSuffix(g, " 1") {
				return g
			}
			return g[:len("goroutine")] + " N" // keeps "goroutine" or "Goroutine"
		})
	}
	return s
}

// splitCommand splits a command line on spaces, honouring double quotes.
func splitCommand(s string) ([]string, error) {
	var args []string
	var cur strings.Builder
	inQuote, started := false, false
	for _, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
			started = true
		case r == ' ' && !inQuote:
			if started {
				args = append(args, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteRune(r)
			started = true
		}
	}
	if inQuote {
		return nil, fmt.Errorf("unbalanced quote in %q", s)
	}
	if started {
		args = append(args, cur.String())
	}
	if len(args) == 0 {
		return nil, errors.New("empty command")
	}
	return args, nil
}

// diffLines shows where two texts first diverge, with a little context.
func diffLines(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	i := 0
	for i < len(w) && i < len(g) && w[i] == g[i] {
		i++
	}
	var b strings.Builder
	fmt.Fprintf(&b, "first difference at line %d\n", i+1)
	for j := max(0, i-2); j < min(len(w), i+4); j++ {
		fmt.Fprintf(&b, "  want: %s\n", w[j])
	}
	for j := max(0, i-2); j < min(len(g), i+4); j++ {
		fmt.Fprintf(&b, "  got:  %s\n", g[j])
	}
	b.WriteString("(if the new output is right: learngo verify -update -only listings)")
	return b.String()
}
