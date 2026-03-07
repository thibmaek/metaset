package domain

import "testing"

func TestNormalizeYear(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"2022", "2022"},
		{"20220108", "2022"},
		{"2022-01-08", "2022"},
		{"2022/01/08", "2022"},
		{"Released 2022", "2022"},
		{"1995", "1995"},
		{"22", "22"},
		{"abc", ""},
		{" 2022 ", "2022"},
	}
	for _, tt := range tests {
		got := NormalizeYear(tt.in)
		if got != tt.want {
			t.Errorf("NormalizeYear(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
