package main

import (
	"slices"
	"testing"
)

func TestExamplereadSieveSheets(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"base a b a a\nmask a a", []string{"b,a"}},
	}
	for _, check := range table {
		got := readSieveSheets(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
