package main

import (
	"slices"
	"testing"
)

func TestExamplereadCopperPlates(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"2\n1 3 4 2", []string{"1..3:2", "2..4:2"}},
	}
	for _, check := range table {
		got := readCopperPlates(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
