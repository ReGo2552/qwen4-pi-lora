package main

import (
	"slices"
	"testing"
)

func TestExamplereadTourVoices(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"B default plain\nB en hello\nA default open\n? en", []string{"A:open", "B:hello"}},
	}
	for _, check := range table {
		got := readTourVoices(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
