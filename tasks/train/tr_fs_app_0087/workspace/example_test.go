package main

import (
	"slices"
	"testing"
)

func TestExamplereadLampCalls(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"L call\nL call\nL take\nL done", []string{"L#1"}},
	}
	for _, check := range table {
		got := readLampCalls(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
