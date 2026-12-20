package main

import (
	"slices"
	"testing"
)

func TestExamplereadWorkshopStops(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"8\n4 2 6", []string{"4:2", "4:1", "2:4"}},
	}
	for _, check := range table {
		got := readWorkshopStops(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
