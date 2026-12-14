package parseage

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestParseAgeValid(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want int
	}{{"0", 0}, {"42", 42}, {"130", 130}} {
		got, err := ParseAge(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("ParseAge(%q) = %d, %v; want %d, nil", tt.in, got, err, tt.want)
		}
	}
}

func TestParseAgeNotANumber(t *testing.T) {
	_, err := ParseAge("abc")
	if err == nil {
		t.Fatal(`ParseAge("abc") returned no error`)
	}
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("error %q should wrap strconv's error (use %%w)", err)
	}
	if !strings.Contains(err.Error(), `"abc"`) {
		t.Errorf("error %q should quote the bad input (use %%q)", err)
	}
}

func TestParseAgeNegative(t *testing.T) {
	_, err := ParseAge("-4")
	if !errors.Is(err, ErrNegativeAge) {
		t.Errorf(`ParseAge("-4") error = %v, want ErrNegativeAge`, err)
	}
}
