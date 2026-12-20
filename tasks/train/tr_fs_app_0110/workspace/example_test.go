package main

import (
	"slices"
	"testing"
)

func TestExamplereadStairCount(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"2 4 4 7 3", []string{"1-2:2", "3-4:3", "5-5:0"}},
	}
	for _, check := range table {
		got := readStairCount(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
