package main

import (
	"slices"
	"testing"
)

func TestExamplereadCrateJoints(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"1 1 1\n1 1 1", []string{"1:0", "2:0"}},
	}
	for _, check := range table {
		got := readCrateJoints(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
