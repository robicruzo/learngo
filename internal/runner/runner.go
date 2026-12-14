// Package runner runs exercises, tracks progress and drives watch mode.
package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"learngo/internal/course"
)

// FindRoot walks up from dir until it finds the learngo repository root:
// the directory holding go.mod (module learngo) and exercises/go.mod.
func FindRoot(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && bytes.HasPrefix(mod, []byte("module learngo\n")) {
			if _, err := os.Stat(filepath.Join(dir, "exercises", "go.mod")); err == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not inside the learngo repository (run learngo from the repo, or a folder inside it)")
		}
		dir = parent
	}
}

// State is what we remember between runs: which exercises are done.
type State struct {
	Done []string `json:"done"`
}

func statePath(root string) string { return filepath.Join(root, ".learngo", "state.json") }

// LoadState reads the progress file. A missing file is an empty state.
func LoadState(root string) (State, error) {
	var s State
	data, err := os.ReadFile(statePath(root))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return s, fmt.Errorf("corrupt progress file %s: %w", statePath(root), err)
	}
	return s, nil
}

// Save writes the progress file atomically.
func (s State) Save(root string) error {
	path := statePath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if s.Done == nil {
		s.Done = []string{} // write [] rather than null
	}
	slices.Sort(s.Done)
	s.Done = slices.Compact(s.Done)
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// IsDone reports whether the exercise is recorded as done.
func (s State) IsDone(name string) bool { return slices.Contains(s.Done, name) }

// MarkDone records an exercise as done (or not done).
func (s *State) MarkDone(name string, done bool) {
	if done {
		if !s.IsDone(name) {
			s.Done = append(s.Done, name)
		}
		return
	}
	s.Done = slices.DeleteFunc(s.Done, func(n string) bool { return n == name })
}

// Current returns the index of the first exercise that is not done, or -1
// when everything is done.
func (s State) Current() int {
	for i, e := range course.Exercises {
		if !s.IsDone(e.Name) {
			return i
		}
	}
	return -1
}

// Result is the outcome of running one exercise's tests.
type Result struct {
	Exercise course.Exercise
	Passed   bool
	Output   string
	Elapsed  time.Duration
}

// TestTimeout bounds a single exercise run, so a deadlocked exercise
// cannot hang the runner.
const TestTimeout = 60 * time.Second

// Run runs `go test` for one exercise inside the exercises module.
// Extra arguments (such as -overlay=...) are passed to go test.
func Run(ctx context.Context, root string, e course.Exercise, extra ...string) Result {
	ctx, cancel := context.WithTimeout(ctx, TestTimeout)
	defer cancel()

	args := []string{"test", "-count=1", "-timeout=30s"}
	if e.Race {
		args = append(args, "-race")
	}
	args = append(args, extra...)
	args = append(args, "./"+e.Dir)

	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = filepath.Join(root, "exercises")
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local")
	start := time.Now()
	out, err := cmd.CombinedOutput()
	res := Result{Exercise: e, Passed: err == nil, Output: string(out), Elapsed: time.Since(start)}
	if ctx.Err() != nil {
		res.Passed = false
		res.Output += "\n(learngo: the test run was stopped after " + TestTimeout.String() + ")\n"
	}
	return res
}

// Files lists the .go files of an exercise that the learner should edit
// (everything except tests).
func Files(root string, e course.Exercise) []string {
	matches, _ := filepath.Glob(filepath.Join(root, "exercises", e.Dir, "*.go"))
	var out []string
	for _, m := range matches {
		if !strings.HasSuffix(m, "_test.go") {
			rel, _ := filepath.Rel(root, m)
			out = append(out, rel)
		}
	}
	return out
}
