package reverse

import "testing"

func TestReverse(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"go", "og"},
		{"héllo", "olléh"},
		{"Go 🐹!", "!🐹 oG"},
		{"世界", "界世"},
	}
	for _, tt := range tests {
		if got := Reverse(tt.in); got != tt.want {
			t.Errorf("Reverse(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
