package main

import (
	"slices"
	"testing"
)

func TestExamplereadSorterCutoffs(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"80 +\n80 -\n70 +", []string{"80:1/1/1", "70:2/1/0"}},
	}
	for _, check := range table {
		got := readSorterCutoffs(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
