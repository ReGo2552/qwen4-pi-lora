package main

import (
	"slices"
	"testing"
)

func TestExamplereadFeedRacks(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"x 1\ny 3", []string{"x@1", "y@4"}},
	}
	for _, check := range table {
		got := readFeedRacks(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
