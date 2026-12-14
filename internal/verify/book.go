package verify

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var reInclude = regexp.MustCompile(`\{\{#include\s+([^}\s]+)\s*\}\}`)

// htmlDir is where the built book lives so that it can be embedded.
func htmlDir(root string) string { return filepath.Join(root, "internal", "bookhtml", "html") }

func bookChecks(root string) []check {
	return []check{
		{"book: every {{#include}} resolves", func(context.Context) (string, error) {
			return "", checkIncludes(root)
		}},
		{"book: embedded HTML is up to date", func(ctx context.Context) (string, error) {
			if _, err := exec.LookPath("mdbook"); err != nil {
				return "mdbook not installed", nil
			}
			tmp, err := os.MkdirTemp("", "learngo-book-")
			if err != nil {
				return "", err
			}
			defer os.RemoveAll(tmp)
			if out, err := command(ctx, root, nil, "mdbook", "build", "book", "--dest-dir", tmp); err != nil {
				return "", fmt.Errorf("mdbook build failed: %v\n%s", err, out)
			}
			if diff := compareTrees(tmp, htmlDir(root)); diff != "" {
				return "", fmt.Errorf("embedded book is stale (%s); run: go run ./cmd/learngo build-book", diff)
			}
			return "", nil
		}},
	}
}

// checkIncludes makes sure every {{#include path}} in the book points at a
// file that exists, so a renamed listing cannot silently vanish.
func checkIncludes(root string) error {
	src := filepath.Join(root, "book", "src")
	var problems []string
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range reInclude.FindAllStringSubmatch(string(data), -1) {
			target := m[1]
			if i := strings.Index(target, ":"); i >= 0 {
				target = target[:i] // drop :anchor or :line ranges
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(path), target)); err != nil {
				rel, _ := filepath.Rel(root, path)
				problems = append(problems, fmt.Sprintf("%s: missing %s", rel, m[1]))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return nil
}

// compareTrees returns "" when both directories hold identical files.
func compareTrees(a, b string) string {
	files := func(dir string) map[string][]byte {
		m := map[string][]byte{}
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(dir, path)
				m[rel], _ = os.ReadFile(path)
			}
			return nil
		})
		return m
	}
	fa, fb := files(a), files(b)
	for name, data := range fa {
		other, ok := fb[name]
		if !ok {
			return "missing " + name
		}
		if !bytes.Equal(data, other) {
			return "changed " + name
		}
	}
	for name := range fb {
		if _, ok := fa[name]; !ok {
			return "extra " + name
		}
	}
	return ""
}

// BuildBook rebuilds the embedded HTML book with mdbook.
func BuildBook(ctx context.Context, root string) error {
	if _, err := exec.LookPath("mdbook"); err != nil {
		return fmt.Errorf("mdbook is needed to rebuild the book (cargo install mdbook --version 0.5.3, or brew install mdbook)")
	}
	if err := checkIncludes(root); err != nil {
		return err
	}
	dest := htmlDir(root)
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	out, err := command(ctx, root, nil, "mdbook", "build", "book", "--dest-dir", dest)
	if err != nil {
		return fmt.Errorf("mdbook build failed: %v\n%s", err, out)
	}
	fmt.Println("Built the book into", dest)
	return nil
}
