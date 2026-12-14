package runner

import (
	"testing"

	"learngo/internal/course"
)

func TestSkillLevel(t *testing.T) {
	var all State
	for _, e := range course.Exercises {
		all.MarkDone(e.Name, true)
	}
	if lvl, done, total := SkillLevel(all, "testing"); lvl != 4 || done != total {
		t.Errorf("everything done: level %d (%d/%d), want 4", lvl, done, total)
	}
	if lvl, _, _ := SkillLevel(State{}, "testing"); lvl != 0 {
		t.Errorf("nothing done: level %d, want 0", lvl)
	}

	// All regular exercises but no checkpoint: capped at 3.
	var noCheckpoints State
	for _, e := range course.Exercises {
		if !e.Checkpoint {
			noCheckpoints.MarkDone(e.Name, true)
		}
	}
	if lvl, _, _ := SkillLevel(noCheckpoints, "testing"); lvl != 3 {
		t.Errorf("no checkpoint: level %d, want 3", lvl)
	}
}

func TestStateMarkDone(t *testing.T) {
	var s State
	s.MarkDone("a", true)
	s.MarkDone("a", true)
	if len(s.Done) != 1 {
		t.Fatalf("duplicate entries: %v", s.Done)
	}
	s.MarkDone("a", false)
	if s.IsDone("a") {
		t.Fatal("still done after unmarking")
	}
}

func TestNextUndoneWraps(t *testing.T) {
	var s State
	for _, e := range course.Exercises[1:] {
		s.MarkDone(e.Name, true)
	}
	if got := nextUndone(s, len(course.Exercises)-1); got != 0 {
		t.Errorf("nextUndone wrapped to %d, want 0", got)
	}
}
