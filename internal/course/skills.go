// Package course describes the curriculum: the skills that make up
// "competent in Go" and the exercises that build them.
package course

// A Skill is one row of the skill map. Every exercise trains at least one.
type Skill struct {
	ID    string
	Title string
}

// Skills lists the skill map in the order the book introduces it.
// It mirrors the definition of competence in the book's introduction.
var Skills = []Skill{
	{"syntax", "Core syntax & control flow"},
	{"slices", "Slices & arrays"},
	{"maps", "Maps"},
	{"strings", "Strings, bytes & runes"},
	{"types", "Structs, methods & pointers"},
	{"interfaces", "Interfaces & composition"},
	{"errors", "Errors as values"},
	{"generics", "Generics & iterators"},
	{"testing", "Testing: tables, examples, fuzz, bench"},
	{"goroutines", "Goroutines & sync"},
	{"channels", "Channels & select"},
	{"context", "Context & cancellation"},
	{"http", "HTTP services"},
	{"modules", "Modules, layout & tooling"},
	{"perf", "Debugging & performance"},
	{"problems", "Problem solving (LeetCode-style)"},
}

// Levels are the 0–5 scale used on the skill map.
var Levels = [...]string{
	0: "unaware",
	1: "heard of it",
	2: "can follow along",
	3: "can do with help",
	4: "can do independently",
	5: "can teach it / handles edge cases",
}

// SkillByID returns the skill with the given id.
func SkillByID(id string) (Skill, bool) {
	for _, s := range Skills {
		if s.ID == id {
			return s, true
		}
	}
	return Skill{}, false
}
