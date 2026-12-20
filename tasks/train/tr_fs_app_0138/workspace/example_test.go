package main

import (
	"slices"
	"testing"
)

func TestExamplereadPassort(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"a b\nb a\na b\nx y", []string{"a/b=1"}},
	}
	for _, check := range table {
		got := readPassort(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
