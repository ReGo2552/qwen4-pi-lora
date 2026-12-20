package main

import (
	"slices"
	"testing"
)

func TestExamplereadLobbyCoats(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"in A\nin B\nout A\nout B\nin C\nin D", []string{"A:1", "B:2", "C:2", "D:1"}},
	}
	for _, check := range table {
		got := readLobbyCoats(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
