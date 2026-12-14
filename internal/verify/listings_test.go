package verify

import (
	"slices"
	"testing"
)

func TestSplitCommand(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"go run .", []string{"go", "run", "."}},
		{`go run . -by "store name"`, []string{"go", "run", ".", "-by", "store name"}},
		{"  go   test  ", []string{"go", "test"}},
		{`echo ""`, []string{"echo", ""}},
	}
	for _, c := range cases {
		got, err := splitCommand(c.in)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("splitCommand(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	if _, err := splitCommand(`go "run`); err == nil {
		t.Error("unbalanced quote: want error")
	}
}

func TestNormalize(t *testing.T) {
	in := "--- FAIL: TestMean (0.13s)\nFAIL\tstats\t0.412s\nok  \tstats\t(cached)\n/tmp/w/stats/main.go:5 +0x1d\ngoroutine 7 [running]:\n"
	want := "--- FAIL: TestMean (0.00s)\nFAIL\tstats\t0.00s\nok  \tstats\t0.00s\n/home/gopher/stats/main.go:5 +0x…\ngoroutine N [running]:\n"
	if got := normalize(in, "/tmp/w", "stats", true); got != want {
		t.Errorf("normalize:\n got %q\nwant %q", got, want)
	}
}
