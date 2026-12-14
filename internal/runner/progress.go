package runner

import (
	"fmt"
	"io"
	"strings"

	"learngo/internal/course"
)

// SkillLevel computes a skill's level (0–4) from finished exercises.
//
// Levels are earned, not given:
//   - finishing a share of a skill's regular exercises takes you up to 3
//     ("can do with help": you fixed things with the book open);
//   - level 4 ("independently") additionally needs a checkpoint exercise
//     for that skill: a from-scratch or spaced-review problem;
//   - level 5 ("can teach it") is not something a test can measure; the
//     book's Appendix E gives a self-assessment for it.
//
// It also returns how many of the skill's exercises exist and are done.
func SkillLevel(s State, skill string) (level, done, total int) {
	var regDone, regTotal, cpDone int
	for _, e := range course.Exercises {
		if !contains(e.Skills, skill) {
			continue
		}
		total++
		d := s.IsDone(e.Name)
		if d {
			done++
		}
		if e.Checkpoint {
			if d {
				cpDone++
			}
			continue
		}
		regTotal++
		if d {
			regDone++
		}
	}
	if total == 0 {
		return 0, 0, 0
	}
	switch {
	case regTotal > 0 && regDone == regTotal:
		level = 3
	case regTotal > 0:
		level = 3 * regDone / regTotal
	}
	if done > 0 && level == 0 {
		level = 1
	}
	if cpDone > 0 && (regTotal == 0 || regDone == regTotal) {
		level = 4
	}
	return level, done, total
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// bar draws a ten-cell progress bar.
func bar(frac float64) string {
	n := int(frac*10 + 0.5)
	return strings.Repeat("█", n) + strings.Repeat("░", 10-n)
}

// PrintProgress renders the exercise counter and the skill map.
func PrintProgress(w io.Writer, s State) {
	done := 0
	for _, e := range course.Exercises {
		if s.IsDone(e.Name) {
			done++
		}
	}
	total := len(course.Exercises)
	pct := 100 * done / max(total, 1)
	fmt.Fprintf(w, "Exercises  [%s]  %d/%d  (%d%%)\n\n", bar(float64(done)/float64(max(total, 1))), done, total, pct)

	fmt.Fprintln(w, "Skill map (0 unaware · 1 heard of it · 2 follow along · 3 with help · 4 independent · 5 can teach)")
	fmt.Fprintln(w, strings.Repeat("─", 78))
	for _, sk := range course.Skills {
		level, d, t := SkillLevel(s, sk.ID)
		if t == 0 {
			fmt.Fprintf(w, "%-40s [%s]  -/5   (no exercises yet)\n", sk.Title, bar(0))
			continue
		}
		note := ""
		switch {
		case level == 4:
			note = "★ independent"
		case level == 3 && d < t:
			note = "← checkpoint pending"
		}
		fmt.Fprintf(w, "%-40s [%s]  %d/5   %2d/%-2d %s\n", sk.Title, bar(float64(level)/5), level, d, t, note)
	}
	fmt.Fprintln(w, strings.Repeat("─", 78))
}
