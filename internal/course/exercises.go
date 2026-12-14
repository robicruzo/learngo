package course

// An Exercise is a small Go package under exercises/ whose tests fail until
// the learner fixes it.
type Exercise struct {
	Name    string   // unique, short; used on the command line
	Dir     string   // path relative to the exercises module root
	Chapter int      // the book chapter it belongs to
	Skills  []string // skill ids from Skills
	// Checkpoint exercises are spaced-review or "from scratch" problems.
	// A skill can only reach level 4 on the map once one is solved.
	Checkpoint bool
	Race       bool // run the tests with -race
	Hint       string
}

// Exercises is the ordered course. Order matters: `learngo watch` always
// works on the first exercise that is not done yet.
var Exercises = []Exercise{
	// ── Chapter 0: quick tour ────────────────────────────────────────────
	{Name: "hello", Dir: "00_tour/hello", Chapter: 0, Skills: []string{"syntax"},
		Hint: `Read the compiler error: "undefined: fmt". In Go every package you use
must be imported at the top of the file, and every import must be used.
Add an import declaration for "fmt" under the package clause.`},
	{Name: "shadowing", Dir: "00_tour/shadowing", Chapter: 0, Skills: []string{"syntax"},
		Hint: `":=" always declares a NEW variable in the current block. Inside the
loop body, "total := ..." creates a second total that hides the outer one,
and the compiler notices that the inner one is never used. To update the
existing variable, assign with "=" (or "+=").`},
	{Name: "conversions", Dir: "00_tour/conversions", Chapter: 0, Skills: []string{"syntax"},
		Hint: `Go never converts between numeric types for you. Convert both operands
BEFORE dividing: float64(sum) / float64(len(nums)). Converting the result
of an int division is too late: 3/2 is already 1. And remember the empty
slice: dividing by zero would give NaN, but the test wants 0.`},
	{Name: "reverse", Dir: "00_tour/reverse", Chapter: 0, Skills: []string{"strings"},
		Hint: `A Go string is a sequence of BYTES, and indexing s[i] gives a byte.
"é" is two bytes and "🐹" is four, so reversing bytes scrambles them.
Convert to []rune (Unicode code points), reverse that, then convert back
with string(runes).`},

	{Name: "collatz", Dir: "00_tour/collatz", Chapter: 0, Skills: []string{"syntax"},
		Hint: `Go has one loop keyword. "for cond { ... }" is a while loop.
Loop while n != 1: halve n if it is even (n%2 == 0), otherwise set it to
3*n + 1, and count each step.`},
	{Name: "grades", Dir: "00_tour/grades", Chapter: 0, Skills: []string{"syntax"},
		Hint: `A tagless switch checks its cases from top to bottom and runs the FIRST
one that is true. No fallthrough, no break needed. Since 95 >= 60 is
true, the "D" case wins. Put the strictest condition first.`},
	{Name: "divmod", Dir: "00_tour/divmod", Chapter: 0, Skills: []string{"syntax", "problems"},
		Hint: `Go's / truncates toward zero and % takes the sign of the dividend:
-7/2 == -3 and -7%2 == -1. Python floors: divmod(-7, 2) == (-4, 1).
Start from Go's q, r := a/b, a%b. If r != 0 and r has a different sign
from b, step q down by one and add b to r.`},
	{Name: "parseage", Dir: "00_tour/parseage", Chapter: 0, Skills: []string{"errors"},
		Hint: `"n, _ := strconv.Atoi(s)" throws the error away. Check it:
if err != nil { return 0, fmt.Errorf("parse age %q: %w", s, err) }.
%w wraps the original error so callers can still find strconv.ErrSyntax
with errors.Is. Then reject negative ages with ErrNegativeAge.`},
	{Name: "appending", Dir: "00_tour/appending", Chapter: 0, Skills: []string{"slices"},
		Hint: `append does not modify its argument in place the way list.append does in
Python. It RETURNS the (possibly new) slice, and you must keep it:
out = append(out, n). The compiler refuses to let you throw that result
away.`},
	{Name: "wordcount", Dir: "00_tour/wordcount", Chapter: 0, Skills: []string{"maps", "strings"},
		Hint: `"var counts map[string]int" declares a nil map: you can read from it,
but writing panics with "assignment to entry in nil map". Create it with
make(map[string]int) or a literal map[string]int{}. Use strings.Fields to
split on whitespace and strings.ToLower to normalise case.`},
	{Name: "sortedkeys", Dir: "00_tour/sortedkeys", Chapter: 0, Skills: []string{"maps", "slices"},
		Hint: `Map iteration order in Go is deliberately randomised, so never rely on it.
Collect the keys, then sort them: slices.Sorted(maps.Keys(m)) does both
in one line (import "maps" and "slices").`},
	{Name: "points", Dir: "00_tour/points", Chapter: 0, Skills: []string{"types"},
		Hint: `A method with a value receiver (p Point) gets a COPY of the point, so
changes vanish when it returns. Use a pointer receiver, (p *Point), for
methods that modify the receiver. Go takes the address for you when you
call p.Move(...) on an addressable variable.`},

	// ── Chapter 1: the test-first loop ──────────────────────────────────
	{Name: "mean", Dir: "01_testing/mean", Chapter: 1, Skills: []string{"testing", "errors"},
		Hint: `Return the sentinel error when there is nothing to average:
if len(xs) == 0 { return 0, ErrEmpty }. Callers (and the test) check it
with errors.Is(err, ErrEmpty), so return ErrEmpty itself or wrap it with %w.`},
	{Name: "percentile", Dir: "01_testing/percentile", Chapter: 1, Skills: []string{"testing", "slices"},
		Hint: `slices.Sort sorts the slice you pass IN PLACE, and a slice shares its
backing array with the caller's slice. Sorting the argument rearranges the
caller's data. Sort a copy instead: s := slices.Clone(xs).`},
	{Name: "examples", Dir: "01_testing/examples", Chapter: 1, Skills: []string{"testing"},
		Hint: `Example functions are tests: go test runs them and compares what they
print with the "// Output:" comment. The code is right and the comment is
wrong. Run the test, read the "got:" section, and fix the comment. (Do not
delete the comment: an example without one is compiled but never run.)`},
	{Name: "tables", Dir: "01_testing/tables", Chapter: 1, Skills: []string{"testing"}, Checkpoint: true,
		Hint: `This time Clamp is correct and YOUR TEST is what gets graded. Add rows to
clampCases until every buggy "mutant" Clamp in check_test.go fails at least
one row. Think in boundaries: below lo, above hi, inside the range, exactly
lo, exactly hi, and a range where lo == hi.`},

	// ── Chapter 2: project tally ────────────────────────────────────────
	{Name: "parsesale", Dir: "02_tally/parsesale", Chapter: 2, Skills: []string{"errors", "strings"},
		Hint: `Check the field count before indexing: fields[5] on a 4-field row panics.
Then parse each number with strconv.Atoi / strconv.ParseFloat and return
an error that names the column, e.g. fmt.Errorf("qty: %w", err). Negative
quantities are invalid too.`},
	{Name: "revenue", Dir: "02_tally/revenue", Chapter: 2, Skills: []string{"maps", "syntax"},
		Hint: `int * float64 does not compile in Go: there is no implicit numeric
widening. Convert explicitly: float64(s.Qty) * s.UnitPrice. And the totals
map must be made before you write to it.`},
	{Name: "ranking", Dir: "02_tally/ranking", Chapter: 2, Skills: []string{"slices", "maps"},
		Hint: `Sort with slices.SortFunc and a comparison function that returns
negative/zero/positive. Biggest total first: cmp.Compare(b.Total, a.Total).
Break ties by name so the output is deterministic:
cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.Key, b.Key)).`},
	{Name: "topwords", Dir: "02_tally/topwords", Chapter: 2, Checkpoint: true,
		Skills: []string{"syntax", "slices", "maps", "strings", "errors", "problems"},
		Hint: `Review problem: everything from chapters 0–2 in one function.
1. Reject n <= 0 with an error.
2. Split into words with strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }).
3. Lowercase and count in a map.
4. Copy the keys into a slice and sort it by count (descending), then word (ascending).
5. Return at most n words: words[:min(n, len(words))].`},
}

// ExerciseByName finds an exercise by its name.
func ExerciseByName(name string) (Exercise, int, bool) {
	for i, e := range Exercises {
		if e.Name == name {
			return e, i, true
		}
	}
	return Exercise{}, -1, false
}
