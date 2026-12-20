package main

import (
	"slices"
	"testing"
)

func TestExamplereadJobCarbon(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"sale A 3\nvoid A\nsale A 8", []string{"total:0"}},
	}
	for _, check := range table {
		got := readJobCarbon(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
