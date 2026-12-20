package main

import (
	"slices"
	"testing"
)

func TestExamplereadRuleFit(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"1 2\n2 4\n3 5", []string{"slope:3/2", "offset:2/3"}},
	}
	for _, check := range table {
		got := readRuleFit(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
