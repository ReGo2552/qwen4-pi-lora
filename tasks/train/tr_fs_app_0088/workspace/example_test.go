package main

import (
	"slices"
	"testing"
)

func TestExamplereadQuiltSeam(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"10 2\n8 1\n5 3", []string{"10", "14", "17"}},
	}
	for _, check := range table {
		got := readQuiltSeam(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
