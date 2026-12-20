package main

import (
	"slices"
	"testing"
)

func TestExamplereadPressSprings(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"3 7\n7 6 3 7", []string{"1:high", "3:low", "4:high"}},
	}
	for _, check := range table {
		got := readPressSprings(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
