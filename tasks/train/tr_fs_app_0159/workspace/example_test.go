package main

import (
	"slices"
	"testing"
)

func TestExamplereadFloorStops(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"0\n4 4 2", []string{"4", "distance:6"}},
	}
	for _, check := range table {
		got := readFloorStops(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
