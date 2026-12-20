package main

import (
	"slices"
	"testing"
)

func TestExamplereadTableFlights(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"tea mint\nX mint", []string{"X:tea"}},
	}
	for _, check := range table {
		got := readTableFlights(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
