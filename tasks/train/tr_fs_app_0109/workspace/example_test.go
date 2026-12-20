package main

import (
	"slices"
	"testing"
)

func TestExamplereadPotterSlips(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"5\nred 2\nblue 4\nred 3", []string{"red:1:0"}},
	}
	for _, check := range table {
		got := readPotterSlips(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
