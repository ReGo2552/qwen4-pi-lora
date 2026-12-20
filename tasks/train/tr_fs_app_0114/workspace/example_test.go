package main

import (
	"slices"
	"testing"
)

func TestExamplereadDyeRun(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"red 1\nblue 1\nblue 2", []string{"red:1", "blue:2"}},
	}
	for _, check := range table {
		got := readDyeRun(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
