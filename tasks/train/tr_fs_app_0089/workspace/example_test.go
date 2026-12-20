package main

import (
	"slices"
	"testing"
)

func TestExamplereadIndexRings(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"3\n000 001 011 010 111 011", []string{"0:start", "1:+", "2:+", "3:+", "5:skip", "2:-"}},
	}
	for _, check := range table {
		got := readIndexRings(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
