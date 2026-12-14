package verify

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"learngo/internal/course"
	"learngo/internal/runner"
)

// exerciseChecks verifies, for every exercise, that
//   - it exists and is registered in course.Exercises (no orphans),
//   - its tests FAIL as shipped (otherwise there is nothing to learn),
//   - its tests PASS once the reference solution is overlaid.
//
// The solution is applied with `go test -overlay`, which swaps file
// contents at build time without touching the learner's files.
func exerciseChecks(root string) ([]check, error) {
	registered := map[string]bool{}
	var checks []check
	for _, e := range course.Exercises {
		registered[e.Dir] = true
		for _, s := range e.Skills {
			if _, ok := course.SkillByID(s); !ok {
				return nil, fmt.Errorf("exercise %s: unknown skill %q", e.Name, s)
			}
		}
		if strings.TrimSpace(e.Hint) == "" {
			return nil, fmt.Errorf("exercise %s has no hint", e.Name)
		}
		checks = append(checks, check{"exercise " + e.Name, func(ctx context.Context) (string, error) {
			return "", checkExercise(ctx, root, e)
		}})
	}

	// Every directory with Go files under exercises/ must be registered.
	base := filepath.Join(root, "exercises")
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		gofiles, _ := filepath.Glob(filepath.Join(path, "*.go"))
		rel, _ := filepath.Rel(base, path)
		if len(gofiles) > 0 && !registered[filepath.ToSlash(rel)] {
			checks = append(checks, check{"exercise dir " + rel, func(context.Context) (string, error) {
				return "", fmt.Errorf("exercises/%s is not listed in internal/course/exercises.go", rel)
			}})
		}
		return nil
	})
	return checks, err
}

func checkExercise(ctx context.Context, root string, e course.Exercise) error {
	dir := filepath.Join(root, "exercises", e.Dir)
	tests, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if len(tests) == 0 {
		return fmt.Errorf("exercises/%s has no tests", e.Dir)
	}

	// 1. As shipped, the tests must fail.
	if res := runner.Run(ctx, root, e); res.Passed {
		return fmt.Errorf("passes as shipped; an exercise must start out failing")
	}

	// 2. With the solution overlaid, they must pass.
	solDir := filepath.Join(root, "solutions", e.Dir)
	sols, _ := filepath.Glob(filepath.Join(solDir, "*.go"))
	if len(sols) == 0 {
		return fmt.Errorf("no solution in solutions/%s", e.Dir)
	}
	overlay := struct{ Replace map[string]string }{Replace: map[string]string{}}
	for _, s := range sols {
		overlay.Replace[filepath.Join(dir, filepath.Base(s))] = s
	}
	f, err := os.CreateTemp("", "learngo-overlay-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := json.NewEncoder(f).Encode(overlay); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if res := runner.Run(ctx, root, e, "-race", "-overlay="+f.Name()); !res.Passed {
		return fmt.Errorf("solution does not pass:\n%s", res.Output)
	}
	return nil
}
