package main

import (
	"slices"
	"testing"
)

func TestExamplereadClockText(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"00:10 30\n23:10 -90", []string{"-1@23:40", "1@00:40"}},
	}
	for _, check := range table {
		got := readClockText(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
