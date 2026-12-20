package main

import (
	"slices"
	"testing"
)

func TestExamplereadCanalLots(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"0 3 2 -8 0 1 -1", []string{"5", "1"}},
	}
	for _, check := range table {
		got := readCanalLots(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
