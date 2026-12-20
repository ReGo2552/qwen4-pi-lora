package main

import (
	"slices"
	"testing"
)

func TestExamplereadMotionSlates(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"3 6 11 18", []string{"0:3,6,11,18", "1:3,5,7", "2:2,2", "next:27"}},
	}
	for _, check := range table {
		got := readMotionSlates(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
