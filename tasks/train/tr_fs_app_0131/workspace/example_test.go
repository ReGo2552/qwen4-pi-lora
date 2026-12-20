package main

import (
	"slices"
	"testing"
)

func TestExamplereadSlideCues(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"5\n2 8\n4 3", []string{"1..2=8", "3..4=3", "5..5=0"}},
	}
	for _, check := range table {
		got := readSlideCues(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
