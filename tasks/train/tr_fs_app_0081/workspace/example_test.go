package main

import (
	"slices"
	"testing"
)

func TestExamplereadReedTape(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"2 red\n6 blue\n9 stop", []string{"blue=3", "red=4"}},
	}
	for _, check := range table {
		got := readReedTape(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
